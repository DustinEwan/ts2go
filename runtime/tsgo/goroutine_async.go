package tsgo

// Goroutine-async primitives for the ProfileStatic lowering path.
//
// The legacy profile (see promise_async.go) lowers async bodies to boxed
// continuation-passing closures: every suspension point spills its locals into
// an environment and the body resumes through the microtask queue. This file
// backs the alternative shape, where the async BODY runs on a real Go
// goroutine with native Go locals, while the PROMISE stays a boxed Value so
// that .then / Promise.resolve / Promise.all / PromiseReject keep working
// unchanged.
//
// Two rules make the shape work:
//
//  1. A body goroutine never drains the microtask queue. `await` blocks the
//     goroutine on a channel receive (AwaitG) after registering a reaction;
//     the reaction is a microtask that sends the settled value into the
//     channel, unblocking the body.
//  2. Only the program boundary (AsyncMainG) drains. It runs the microtask
//     queue while body goroutines are in flight and terminates once every
//     goroutine has finished AND the queue is empty.
//
// Go's async preemption means a body goroutine can be runnable-but-not-yet-
// running, so termination never keys off "no goroutine is currently inside
// runtime code"; it keys off the pending counter, which is only decremented by
// a goroutine that has actually exited.

import (
	"fmt"
	"sync"
	"time"
)

// gAsyncStallLimit bounds how long the program boundary waits for progress
// when the microtask queue is empty and body goroutines are still in flight.
// Every await in a well-formed program is eventually satisfied by the queue,
// so reaching this limit means the program has a genuine await cycle (or it
// awaits something only a wall-clock timer can settle). Rather than hang
// forever the program reports the stall and exits non-zero.
const gAsyncStallLimit = 10 * time.Second

// gAwaitSettle is one delivery from a reaction back to a blocked body
// goroutine.
type gAwaitSettle struct {
	value  Value
	failed bool
	reason Value
}

// AwaitG blocks the calling goroutine until `value` settles and returns its
// fulfillment value. A rejection is re-thrown as a JavaScript value, so a body
// running under AsyncBodyG/AwaitG turns it into a rejection of its own promise
// exactly like a `throw`.
//
// AwaitG must only be called from a body goroutine started by AsyncBodyG or
// AsyncMainG: the reaction it registers is a microtask, and only the program
// boundary drains the queue.
func AwaitG(value Value) Value {
	ch := make(chan gAwaitSettle, 1)
	// The channel is buffered and reactions are once-only per the spec; the
	// non-blocking send is a belt-and-braces guard against a double delivery.
	send := func(v Value, failed bool, reason Value) {
		select {
		case ch <- gAwaitSettle{value: v, failed: failed, reason: reason}:
		default:
		}
	}
	resolveFn := Native(func(args ...Value) Value {
		send(Arg(args, 0), false, Undefined)
		return Undefined
	})
	rejectFn := Native(func(args ...Value) Value {
		send(Arg(args, 0), true, Arg(args, 0))
		return Undefined
	})

	// Fast numeric chains collapse into a boxed promise so one waiter path
	// serves every input shape (this mirrors Await's normalization step).
	p := promiseFromFast(value)
	switch {
	case promiseDataOf(p) != nil:
		PromiseThen(p, resolveFn, rejectFn)
	case thenableObjectLike(p):
		// A non-native thenable is assimilated through the standard resolve
		// procedure, which queues its own microtask.
		ThenableAssimilate(p,
			func(v Value) Value { send(v, false, Undefined); return Undefined },
			func(reason Value) Value { send(reason, true, reason); return Undefined })
	default:
		// Awaiting a plain value needs no suspension at all.
		return p
	}

	settled := <-ch
	if settled.failed {
		Throw(settled.reason)
	}
	return settled.value
}

// gAsyncState is the program-boundary coordinator: the pending-goroutine
// counter plus the condition the drainer sleeps on.
type gAsyncState struct {
	mu      sync.Mutex
	cond    *sync.Cond
	pending int
	// armed guards against stacking stall timers; stopped suppresses further
	// progress once the program has terminated or stalled.
	armed    bool
	stopped  bool
	timer    *time.Timer
	stallMsg string
	thrown   Value
}

var goroutineAsyncStateInstance *gAsyncState

func goroutineAsync() *gAsyncState {
	if goroutineAsyncStateInstance == nil {
		goroutineAsyncStateInstance = &gAsyncState{}
		goroutineAsyncStateInstance.cond = sync.NewCond(&goroutineAsyncStateInstance.mu)
	}
	return goroutineAsyncStateInstance
}

// notifyGAsync is called whenever a microtask enters the queue so a boundary
// waiting on an empty queue wakes up. It is a no-op outside a goroutine-async
// program, which keeps the legacy profile on exactly its old code path.
func notifyGAsync() {
	st := goroutineAsyncStateInstance
	if st == nil {
		return
	}
	st.mu.Lock()
	st.cond.Broadcast()
	st.mu.Unlock()
}

// gAsyncSpawn registers one body goroutine and returns the release function
// the goroutine must defer. pending is decremented only when the goroutine has
// actually exited, which is what lets the boundary wait out a goroutine that
// has been preempted rather than running.
func gAsyncSpawn() func() {
	st := goroutineAsync()
	st.mu.Lock()
	st.pending++
	st.mu.Unlock()
	return func() {
		st.mu.Lock()
		st.pending--
		st.cond.Broadcast()
		st.mu.Unlock()
	}
}

// AsyncBodyG runs an async function body on its own goroutine and returns the
// boxed promise the body settles. A body that returns fulfills the promise with
// that value; a body that throws (including an awaited rejection, which
// AwaitG re-throws) rejects with the thrown value. No Go panic escapes.
func AsyncBodyG(body func() Value) Value {
	result, data := newPromise()
	// Register the body BEFORE handing it to the runtime: the boundary must
	// never observe pending==0 while a body it is about to run is uncounted.
	release := gAsyncSpawn()
	go func() {
		defer release()
		defer func() {
			if r := recover(); r != nil {
				settlePromise(data, promiseRejected, gAsyncThrown(r))
			}
		}()
		settlePromise(data, promiseFulfilled, body())
	}()
	return result
}

// gAsyncThrown maps a recovered panic into the JavaScript rejection reason.
// Values raised by Throw keep their identity; an unexpected Go panic becomes a
// runtime error value so a Go bug never surfaces as a raw Go message.
func gAsyncThrown(r any) Value {
	if v, ok := RecoverThrown(r); ok {
		return v
	}
	return Error(fmt.Sprintf("%v", r))
}

// AsyncMainG is the program boundary for the goroutine-async profile: the
// analogue of AsyncMain. It runs the program body on a goroutine and drains the
// microtask queue until every body goroutine has finished and the queue is
// empty. It returns the process exit code, like Main and AsyncMain.
func AsyncMainG(body func() Value) (code int) {
	st := goroutineAsync()
	st.mu.Lock()
	st.stopped = false
	st.stallMsg = ""
	st.thrown = Undefined
	st.mu.Unlock()

	release := gAsyncSpawn()
	go func() {
		defer release()
		defer func() {
			if r := recover(); r != nil {
				st.mu.Lock()
				st.thrown = gAsyncThrown(r)
				st.stopped = true
				st.cond.Broadcast()
				st.mu.Unlock()
			}
		}()
		body()
	}()

	return st.run()
}

// run is the drainer loop. See the file header for the termination contract.
func (st *gAsyncState) run() (code int) {
	for {
		st.mu.Lock()
		if st.stopped {
			reason := st.thrown
			message := st.stallMsg
			st.mu.Unlock()
			if reason.IsUndefined() {
				// A genuine await cycle: report and fail rather than hang.
				PrintError(TypeError("ts2go: async body made no progress: " + message))
				return 1
			}
			PrintError(reason)
			return 1
		}
		if microtaskQueue.Len() > 0 {
			st.mu.Unlock()
			if r := drainMicrotasks(); r != 0 {
				return r
			}
			continue
		}
		if st.pending == 0 {
			st.mu.Unlock()
			return 0
		}
		st.armLocked()
		st.cond.Wait()
		st.mu.Unlock()
	}
}

// armLocked starts (once) the stall deadline for the current wait. The caller
// holds st.mu.
func (st *gAsyncState) armLocked() {
	if st.armed {
		return
	}
	st.armed = true
	st.timer = time.AfterFunc(gAsyncStallLimit, func() {
		st.mu.Lock()
		if !st.stopped && st.pending > 0 && microtaskQueue.Len() == 0 {
			st.stallMsg = "no progress: microtask queue empty with " +
				fmt.Sprint(st.pending) + " async body goroutine(s) still running"
			st.stopped = true
		}
		st.cond.Broadcast()
		st.mu.Unlock()
	})
}

// drainMicrotasks runs one FIFO batch of the queue. It never holds a lock the
// body goroutines need, so a task may freely enqueue more microtasks.
func drainMicrotasks() (code int) {
	defer func() {
		if r := recover(); r != nil {
			if v, ok := RecoverThrown(r); ok {
				PrintError(v)
				code = 1
				return
			}
			panic(r)
		}
	}()
	_ = RunMicrotasks()
	return 0
}

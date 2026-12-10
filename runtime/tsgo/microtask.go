package tsgo

import (
	"github.com/DustinEwan/ts2go/runtime/prim"
)

// Microtasks are queued in FIFO order through prim.MicrotaskQueue, which
// owns the drain protocol (a nested drain is a no-op; tasks enqueued during
// a drain run in the same drain). The queue is single-threaded under the
// legacy lowering profile; the goroutine-async profile (goroutine_async.go)
// enqueues from body goroutines, and prim.MicrotaskQueue serializes that.
var microtaskQueue prim.MicrotaskQueue

// lastMicrotaskResult carries the completion value of the task currently
// being drained. The runtime is single-threaded, so one slot is enough.
var lastMicrotaskResult Value

// queueMicrotaskTask enqueues run as a microtask.
func queueMicrotaskTask(run func() Value) {
	microtaskQueue.Enqueue(func() { lastMicrotaskResult = run() })
	// A goroutine-async program boundary may be asleep on an empty queue
	// waiting for exactly this; nudge it. A no-op under the legacy profile.
	notifyGAsync()
}

// QueueMicrotask appends fn to the microtask queue and returns undefined,
// matching JavaScript's void-returning global. Nil callbacks are ignored.
func QueueMicrotask(fn func() Value) Value {
	if fn == nil {
		return Undefined
	}
	queueMicrotaskTask(fn)
	return Undefined
}

// batchChainTask runs all first callbacks of a Promise.all chain batch in one
// microtask, then all second callbacks in a following microtask.
type batchChainTask struct {
	chains  []fastChain
	values  []float64
	reasons []Value
	failed  []bool
	state   *promiseAllState
	batch   *chainBatch
	second  bool
}

func queueBatchChain(task *batchChainTask) {
	queueMicrotaskTask(func() Value { return executeBatchChain(task) })
}

func executeBatchChain(task *batchChainTask) Value {
	fail := func(index int) func(Value) {
		return func(reason Value) {
			if len(task.failed) > 0 {
				task.failed[index] = true
				task.reasons[index] = reason
			}
			settlePromiseAll(task.state, index, promiseRejected, reason)
		}
	}
	if task.second {
		for i, chain := range task.chains {
			if len(task.failed) > 0 && task.failed[i] {
				continue
			}
			value, failed, reason := runFastCallback(chain.cb2, task.values[i], chain.safe)
			if failed {
				fail(i)(reason)
				continue
			}
			batchAllResult(task, i, value)
		}
		task.settleChains()
		return Undefined
	}
	for i, chain := range task.chains {
		value, failed, reason := runFastCallback(chain.cb1, chain.input, chain.safe)
		if failed {
			fail(i)(reason)
			continue
		}
		task.values[i] = value
	}
	task.second = true
	queueBatchChain(task)
	return Undefined
}

func batchFailureSlots(chains []fastChain) ([]bool, []Value) {
	for _, chain := range chains {
		if !chain.safe {
			return make([]bool, len(chains)), make([]Value, len(chains))
		}
	}
	return nil, nil
}

func (task *batchChainTask) settleChains() {
	if task.batch == nil {
		return
	}
	for i := range task.chains {
		fc := &task.batch.chains[i]
		if fc.waiter == nil && len(fc.waiters) == 0 {
			continue
		}
		v := Value{kind: KindFastChain, batch: task.batch, num: float64(i)}
		if task.failed[i] {
			settleFast(v, promiseRejected, 0, task.reasons[i])
		} else {
			settleFast(v, promiseFulfilled, task.values[i], Undefined)
		}
	}
}

func batchAllResult(task *batchChainTask, index int, value float64) {
	state := task.state
	if state.settled {
		return
	}
	state.results[index] = Number(value)
	state.remaining--
	if state.remaining == 0 {
		state.settled = true
		settlePromise(state.data, promiseFulfilled, NewArray(state.results...))
	}
}

// RunMicrotasks drains the queue (tasks enqueued during the drain included)
// and returns the last task's completion value. A throwing microtask is
// reported and does not prevent later tasks from running. A nested drain is
// a no-op; the outer drain continues after the current task returns.
func RunMicrotasks() Value {
	last := Undefined
	microtaskQueue.Drain(func(fn func()) {
		func() {
			defer func() {
				if r := recover(); r != nil {
					if v, ok := RecoverThrown(r); ok {
						PrintError(v)
						return
					}
					panic(r)
				}
			}()
			fn()
			last = lastMicrotaskResult
		}()
	})
	// Reactions attached by any task in this drain have now had their chance
	// to mark a rejection handled. Report only once the queue is empty.
	reportUnhandledRejections()
	return last
}

// ResetMicrotasks discards all pending microtasks. It is intended for tests
// and program boundaries.
func ResetMicrotasks() {
	microtaskQueue.Reset()
	resetUnhandledRejections()
}

// runMicrotasksAtBoundary drains everything queued before Main returns. A
// throwing microtask is reported and does not prevent later tasks from running.
func runMicrotasksAtBoundary() {
	for microtaskQueue.Len() > 0 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					if v, ok := RecoverThrown(r); ok {
						PrintError(v)
						return
					}
					panic(r)
				}
			}()
			_ = RunMicrotasks()
		}()
	}
}

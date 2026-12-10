package tsgo

// Tests for the goroutine-async primitives that back the ProfileStatic
// lowering path (goroutine_async.go). These exercise the runtime contract
// directly, without compiling any TypeScript.

import (
	"strconv"
	"testing"
)

// gAsyncReset returns the package to a clean boundary between tests.
func gAsyncReset(t *testing.T) {
	t.Helper()
	ResetMicrotasks()
	goroutineAsyncStateInstance = nil
}

func gReact(onFulfilled func(Value) Value, onRejected func(Value) Value) (Value, Value) {
	f := Native(func(args ...Value) Value {
		if onFulfilled != nil {
			onFulfilled(Arg(args, 0))
		}
		return Undefined
	})
	r := Native(func(args ...Value) Value {
		if onRejected != nil {
			onRejected(Arg(args, 0))
		}
		return Undefined
	})
	return f, r
}

// TestAwaitGBlocksUntilSettled checks that a caller suspends on an unresolved
// promise and resumes only when the boundary drains the reaction.
func TestAwaitGBlocksUntilSettled(t *testing.T) {
	gAsyncReset(t)
	p, data := newPromise()
	var order []string
	var got Value
	resumed := make(chan struct{})
	go func() {
		got = AwaitG(p)
		close(resumed)
	}()
	order = append(order, "awaiting")

	QueueMicrotask(func() Value {
		settlePromise(data, promiseFulfilled, Number(7))
		return Undefined
	})
	// Only the boundary drains; nothing above may settle on its own. The body
	// waits for the awaiter, so the boundary cannot terminate early.
	AsyncMainG(func() Value {
		<-resumed
		order = append(order, "body")
		return Undefined
	})

	if want := []string{"awaiting", "body"}; !equalStrings(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	if got.Kind() != KindNumber || got.ToNumber() != 7 {
		t.Fatalf("awaited value = %#v", got)
	}
}

// TestAsyncBodyGSettlesBoxedPromise checks the native-locals body shape: the
// returned promise is still a boxed Value, so ordinary .then works on it.
func TestAsyncBodyGSettlesBoxedPromise(t *testing.T) {
	gAsyncReset(t)
	body := func() Value {
		first := AwaitG(PromiseResolve(Number(2)))
		second := AwaitG(PromiseResolve(Number(3)))
		return Number(first.ToNumber() + second.ToNumber())
	}
	promise := AsyncBodyG(body)

	var seen Value
	called := false
	onF, onR := gReact(func(v Value) Value { seen = v; called = true; return Undefined }, nil)
	PromiseThen(promise, onF, onR)
	if called {
		t.Fatal("reaction ran before the boundary drained")
	}

	AsyncMainG(func() Value { return Undefined })

	if !called {
		t.Fatal("reaction never ran")
	}
	if seen.ToNumber() != 5 {
		t.Fatalf("then saw %v", seen)
	}
}

// TestAsyncBodyGRejectsOnThrow checks that a throw inside the body rejects the
// boxed promise rather than escaping as a Go panic.
func TestAsyncBodyGRejectsOnThrow(t *testing.T) {
	gAsyncReset(t)
	promise := AsyncBodyG(func() Value {
		Throw(Number(42))
		return Undefined
	})
	var reason Value
	rejected := false
	onF, onR := gReact(nil, func(v Value) Value { reason = v; rejected = true; return Undefined })
	PromiseThen(promise, onF, onR)

	AsyncMainG(func() Value { return Undefined })

	if !rejected {
		t.Fatal("rejection never ran")
	}
	if reason.ToNumber() != 42 {
		t.Fatalf("reason = %v", reason)
	}
}

// TestAwaitGRejectedPropagates checks that awaiting a rejected promise rejects
// the enclosing async body with the same reason.
func TestAwaitGRejectedPropagates(t *testing.T) {
	gAsyncReset(t)
	reason := Error("boom")
	promise := AsyncBodyG(func() Value {
		AwaitG(PromiseReject(reason))
		return Undefined
	})
	var seen Value
	onF, onR := gReact(nil, func(v Value) Value { seen = v; return Undefined })
	PromiseThen(promise, onF, onR)

	AsyncMainG(func() Value { return Undefined })

	if !StrictEqual(seen, reason) {
		t.Fatalf("propagated reason = %v", seen)
	}
}

// TestAwaitGOnPlainValue checks that awaiting a non-promise does not suspend.
func TestAwaitGOnPlainValue(t *testing.T) {
	gAsyncReset(t)
	// A non-promise is returned without suspension: this call returns without
	// anyone draining the queue.
	if v := AwaitG(Number(3)); v.ToNumber() != 3 {
		t.Fatalf("value = %v", v)
	}
}

// TestAsyncBodyGInterleaving checks that correctly-structured (awaited) code
// produces the right logical result. The body goroutine and the drainer take
// turns freely, so only the logical order is asserted, not wall-clock timing.
func TestAsyncBodyGInterleaving(t *testing.T) {
	gAsyncReset(t)
	var order []string
	step := func(label string, n float64) Value {
		return AsyncBodyG(func() Value {
			order = append(order, label+":start")
			v := AwaitG(PromiseResolve(Number(n)))
			order = append(order, label+":"+strconv.Itoa(int(v.ToNumber())))
			return Number(v.ToNumber())
		})
	}

	AsyncBodyG(func() Value {
		order = append(order, "main:start")
		v := AwaitG(step("first", 1))
		order = append(order, "main:first:"+strconv.Itoa(int(v.ToNumber())))
		w := AwaitG(step("second", 2))
		order = append(order, "main:second:"+strconv.Itoa(int(w.ToNumber())))
		return Undefined
	})

	AsyncMainG(func() Value { return Undefined })

	want := []string{
		"main:start",
		"first:start",
		"first:1",
		"main:first:1",
		"second:start",
		"second:2",
		"main:second:2",
	}
	if !equalStrings(order, want) {
		t.Fatalf("order = %v\nwant      %v", order, want)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

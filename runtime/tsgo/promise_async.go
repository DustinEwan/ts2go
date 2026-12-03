package tsgo

// Async support is a small capability layered on the deterministic promise
// queue. Generated code never blocks: an async body runs synchronously until
// Await queues a reaction, and each resume is an ordinary FIFO microtask.

// asyncDeferred creates a promise plus once-only resolve/reject callbacks.
// Resolution follows the promise resolution procedure: runtime promises are
// adopted (including their extra assimilation tick), while arbitrary thenables
// are rejected with a stable error instead of being silently treated as values.
func asyncDeferred() (Value, *promiseData, func(Value), func(Value)) {
	promise, data := newPromise()
	var settling bool
	resolve := func(v Value) {
		if settling || data.state != promisePending {
			return
		}
		settling = true
		if err, ok := unsupportedThenable(v); ok {
			settlePromise(data, promiseRejected, err)
			return
		}
		adoptPromiseResult(v,
			func(value Value) { settlePromise(data, promiseFulfilled, value) },
			func(reason Value) { settlePromise(data, promiseRejected, reason) })
	}
	reject := func(reason Value) {
		if settling || data.state != promisePending {
			return
		}
		settling = true
		settlePromise(data, promiseRejected, reason)
	}
	return promise, data, resolve, reject
}

func unsupportedThenable(v Value) (Value, bool) {
	if promiseDataOf(v) != nil {
		return Undefined, false
	}
	switch v.kind {
	case KindObject, KindArray, KindFunction:
		then, ok := getMember(v, "then")
		if ok && callable(then) {
			return TypeError("thenables are unsupported; use a promise from this runtime"), true
		}
	}
	return Undefined, false
}

// AsyncStart runs start synchronously and returns the promise it resolves.
// Thrown JavaScript values inside the initial body become rejections, never
// escaped Go panics.
func AsyncStart(start func(resolve, reject func(Value)) Value) Value {
	promise, _, resolve, reject := asyncDeferred()
	TryCatch(func() { _ = start(resolve, reject) }, reject)
	return promise
}

// Await suspends an async body and schedules resume as a promise reaction.
// The value is resolved with Promise.resolve semantics; a rejection routes to
// the async body's reject callback instead of rejecting the derived promise.
func Await(value Value, resume func(Value) Value, reject func(Value)) Value {
	if err, ok := unsupportedThenable(value); ok {
		reject(err)
		return Undefined
	}
	promise := PromiseResolve(value)
	PromiseThen(promise,
		Func(func(this Value, args ...Value) Value {
			TryCatch(func() { _ = resume(Arg(args, 0)) }, reject)
			return Undefined
		}),
		Func(func(this Value, args ...Value) Value {
			reject(Arg(args, 0))
			return Undefined
		}))
	return Undefined
}

// AsyncMain is the program boundary for top-level await. It starts the
// synthetic module body, drains every queued microtask and returns 1 when the
// module promise rejects or an exception escapes.
func AsyncMain(start func(resolve, reject func(Value)) Value) (code int) {
	_, data, resolve, reject := asyncDeferred()
	// The root promise is observed by this boundary, not by user code, so it
	// must not be reported again as an unhandled rejection.
	data.handled = true
	TryCatch(func() { _ = start(resolve, reject) }, func(reason Value) {
		reject(reason)
		code = 1
	})
	for len(microtaskQueue) > 0 {
		func() {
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
		}()
	}
	switch data.state {
	case promiseRejected:
		PrintError(data.value)
		return 1
	case promisePending:
		PrintError(TypeError("program await did not settle"))
		return 1
	}
	return code
}

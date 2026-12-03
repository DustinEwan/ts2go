package tsgo

// Promise support is built directly on the deterministic microtask queue.
// Promises are ordinary tsgo Objects whose settlement state lives in private
// object storage, so it never appears in enumeration, Get, or JSON.

type promiseState uint8

const (
	promisePending promiseState = iota
	promiseFulfilled
	promiseRejected
)

// promiseReaction is one queued .then observer and the promise it settles.
type promiseReaction struct {
	onFulfilled Value
	onRejected  Value
	resolve     func(Value)
	reject      func(Value)
}

type promiseData struct {
	state     promiseState
	value     Value
	reactions []promiseReaction
	handled   bool
	reported  bool
}

// The NUL prefix keeps the state key out of reach of ordinary string keys.
const promiseStateKey = "\x00tsgo.Promise"

// pendingRejections holds rejected promises awaiting the end-of-drain check.
var pendingRejections []*promiseData

// PromiseResolve implements Promise.resolve(v). A promise of this runtime is
// returned unchanged; any other value produces an already-fulfilled promise.
func PromiseResolve(v Value) Value {
	if promiseDataOf(v) != nil {
		return v
	}
	promise, data := newPromise()
	settlePromise(data, promiseFulfilled, v)
	return promise
}

// PromiseReject implements Promise.reject(reason).
func PromiseReject(reason Value) Value {
	promise, data := newPromise()
	settlePromise(data, promiseRejected, reason)
	return promise
}

// PromiseResolveFunc and PromiseRejectFunc adapt the Promise constructors to
// the func(...Value) Value shape used by Native and emitted code.
func PromiseResolveFunc(args ...Value) Value { return PromiseResolve(Arg(args, 0)) }

func PromiseRejectFunc(args ...Value) Value { return PromiseReject(Arg(args, 0)) }

// PromiseThen implements Promise.prototype.then. Both callbacks are optional;
// when a rejection callback is absent the rejection propagates to the promise
// returned by this call. Callbacks always run as FIFO microtasks.
func PromiseThen(promise, onFulfilled, onRejected Value) Value {
	data := promiseDataOf(promise)
	if data == nil {
		Throw(TypeError("then called on a non-promise value"))
	}

	result, resultData := newPromise()
	reaction := promiseReaction{
		onFulfilled: callableOrUndefined(onFulfilled),
		onRejected:  callableOrUndefined(onRejected),
		resolve:     func(v Value) { settlePromise(resultData, promiseFulfilled, v) },
		reject:      func(v Value) { settlePromise(resultData, promiseRejected, v) },
	}
	if data.state == promisePending {
		data.reactions = append(data.reactions, reaction)
	} else {
		queuePromiseReaction(data.state, reaction, data.value)
	}

	// Observing a rejection transfers responsibility for reporting it to the
	// returned promise, even when only a fulfillment callback was supplied.
	data.handled = true
	return result
}

func newPromise() (Value, *promiseData) {
	promise := NewObject()
	data := &promiseData{}
	object := promise.Object()
	object.setHidden(promiseStateKey, data)
	object.setHidden("then", Func(func(this Value, args ...Value) Value {
		return PromiseThen(this, Arg(args, 0), Arg(args, 1))
	}))
	return promise, data
}

func promiseDataOf(v Value) *promiseData {
	if v.kind != KindObject || v.object == nil {
		return nil
	}
	raw, _ := v.object.hiddenValue(promiseStateKey)
	data, _ := raw.(*promiseData)
	return data
}

func callableOrUndefined(v Value) Value {
	if v.kind == KindFunction && v.function != nil && v.function.call != nil {
		return v
	}
	return Undefined
}

func settlePromise(data *promiseData, state promiseState, value Value) {
	if data == nil || data.state != promisePending {
		return
	}
	data.state = state
	data.value = value
	if state == promiseRejected {
		pendingRejections = append(pendingRejections, data)
	}
	reactions := data.reactions
	data.reactions = nil
	for _, reaction := range reactions {
		queuePromiseReaction(state, reaction, value)
	}
}

func queuePromiseReaction(state promiseState, reaction promiseReaction, value Value) {
	QueueMicrotask(func() Value {
		callback := reaction.onRejected
		if state == promiseFulfilled {
			callback = reaction.onFulfilled
		}
		if !callable(callback) {
			if state == promiseFulfilled {
				reaction.resolve(value)
			} else {
				reaction.reject(value)
			}
			return Undefined
		}

		var result Value
		failed := false
		TryCatch(func() {
			result = CallValueOn(callback, Undefined, value)
		}, func(reason Value) {
			failed = true
			reaction.reject(reason)
		})
		if !failed {
			adoptPromiseResult(result, reaction.resolve, reaction.reject)
		}
		return Undefined
	})
}

func callable(v Value) bool {
	return v.kind == KindFunction && v.function != nil && v.function.call != nil
}

// adoptPromiseResult makes the derived promise wait when a callback returns a
// promise. Settled promises still take one microtask tick, like JavaScript's
// thenable assimilation job, to preserve Node's interleaving order.
func adoptPromiseResult(result Value, resolve, reject func(Value)) {
	data := promiseDataOf(result)
	if data == nil {
		resolve(result)
		return
	}
	data.handled = true
	switch data.state {
	case promiseFulfilled:
		QueueMicrotask(func() Value { resolve(data.value); return Undefined })
	case promiseRejected:
		QueueMicrotask(func() Value { reject(data.value); return Undefined })
	default:
		data.reactions = append(data.reactions, promiseReaction{resolve: resolve, reject: reject})
	}
}

// reportUnhandledRejections is called by RunMicrotasks after the queue drains.
// Reporting once is enough: a promise that gains a handler in a later drain
// must not be reported again.
func reportUnhandledRejections() {
	remaining := pendingRejections[:0]
	for _, data := range pendingRejections {
		if data.handled || data.reported {
			continue
		}
		data.reported = true
		PrintError(data.value)
	}
	pendingRejections = remaining
}

func resetUnhandledRejections() {
	pendingRejections = nil
}

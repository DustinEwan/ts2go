package tsgo

import "math"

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
// Entries stay here until ResetMicrotasks so a handler attached in a later
// task can still flip handled, and so a reported rejection is never printed
// twice. reportUnhandledRejections is only called after the queue is empty.
var pendingRejections []*promiseData

// PromiseResolve implements Promise.resolve(v). A promise of this runtime is
// returned unchanged. Other values use the shared thenable resolution
// procedure, so callable thenables settle in a later FIFO microtask while
// plain values produce an already-fulfilled promise.
func PromiseResolve(v Value) Value {
	if promiseDataOf(v) != nil {
		return v
	}
	promise, data := newPromise()
	settleResolve, settleReject := promiseSettlers(data)
	assimilateWithSelf(v, promise, settleResolve, settleReject)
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
// returned by this call. Callbacks always run as FIFO microtasks, and callback
// results are assimilated through the same authority as Promise.resolve.
func PromiseThen(promise, onFulfilled, onRejected Value) Value {
	data := promiseDataOf(promise)
	if data == nil {
		Throw(TypeError("then called on a non-promise value"))
	}

	result, resultData := newPromise()
	resolve, reject := promiseResolvers(result, resultData)
	reaction := promiseReaction{
		onFulfilled: callableOrUndefined(onFulfilled),
		onRejected:  callableOrUndefined(onRejected),
		resolve:     func(v Value) { _ = resolve(v) },
		reject:      func(v Value) { _ = reject(v) },
	}
	if data.state == promisePending {
		data.reactions = append(data.reactions, reaction)
	} else {
		queuePromiseReaction(data.state, reaction, data.value)
	}

	// The reaction is attached synchronously even though it runs later, so it
	// handles this rejection now. A fulfillment-only callback still transfers
	// responsibility to the returned promise.
	data.handled = true
	return result
}

// PromiseCatch implements Promise.prototype.catch.
func PromiseCatch(promise, onRejected Value) Value {
	return PromiseThen(promise, Undefined, onRejected)
}

// PromiseFinally implements Promise.prototype.finally. The cleanup callback
// runs for both fulfillment and rejection, waits for any thenable it returns,
// and preserves the original fulfillment value or rejection reason.
func PromiseFinally(promise, onFinally Value) Value {
	if !callable(onFinally) {
		return PromiseThen(promise, Undefined, Undefined)
	}
	handler := func(rejectAfter bool) Value {
		return Native(func(args ...Value) Value {
			original := Arg(args, 0)
			result, resultData := newPromise()
			settleResolve, settleReject := promiseSettlers(resultData)
			var callbackResult Value
			failed := false
			TryCatch(func() {
				callbackResult = CallValueOn(onFinally, Undefined)
			}, func(reason Value) {
				failed = true
				_ = settleReject(reason)
			})
			if failed {
				return result
			}
			assimilateThenable(callbackResult, &thenableContext{
				resolve: func(Value) Value {
					if rejectAfter {
						return settleReject(original)
					}
					return settleResolve(original)
				},
				reject: settleReject,
				origin: callbackResult,
			})
			return result
		})
	}
	return PromiseThen(promise, handler(false), handler(true))
}

// PromiseAll implements Promise.all for arrays and array-like values. For
// convenience, multiple arguments are also treated as the list of values.
func PromiseAll(values ...Value) Value {
	items := promiseIterable(values)
	result, data := newPromise()
	resolve, reject := promiseResolvers(result, data)
	if len(items) == 0 {
		_ = resolve(NewArray())
		return result
	}

	results := make([]Value, len(items))
	remaining := len(items)
	for i, item := range items {
		index := i
		PromiseThen(PromiseResolve(item),
			Func(func(this Value, args ...Value) Value {
				results[index] = Arg(args, 0)
				remaining--
				if remaining == 0 {
					_ = resolve(NewArray(results...))
				}
				return Undefined
			}),
			Func(func(this Value, args ...Value) Value {
				_ = reject(Arg(args, 0))
				return Undefined
			}))
	}
	return result
}

// PromiseRace implements Promise.race for arrays and array-like values. As
// with PromiseAll, multiple arguments are treated as the list of values.
func PromiseRace(values ...Value) Value {
	items := promiseIterable(values)
	result, data := newPromise()
	resolve, reject := promiseResolvers(result, data)
	for _, item := range items {
		PromiseThen(PromiseResolve(item),
			Func(func(this Value, args ...Value) Value {
				_ = resolve(Arg(args, 0))
				return Undefined
			}),
			Func(func(this Value, args ...Value) Value {
				_ = reject(Arg(args, 0))
				return Undefined
			}))
	}
	return result
}

// PromiseAllFunc and PromiseRaceFunc adapt the combinators to the
// func(...Value) Value shape used by Native and emitted code.
func PromiseAllFunc(args ...Value) Value { return PromiseAll(args...) }

func PromiseRaceFunc(args ...Value) Value { return PromiseRace(args...) }

// promiseIterable unwraps the single array or array-like argument used by the
// Promise combinators. Other call shapes are already a list of values.
func promiseIterable(values []Value) []Value {
	if len(values) != 1 {
		return values
	}
	v := values[0]
	if v.kind != KindArray && v.kind != KindObject {
		return values
	}
	length := Get(v, String("length")).ToNumber()
	if math.IsNaN(length) || length < 0 || length > 1<<20 || math.Trunc(length) != length {
		return values
	}
	items := make([]Value, int(length))
	for i := range items {
		items[i] = Get(v, Number(float64(i)))
	}
	return items
}

func newPromise() (Value, *promiseData) {
	promise := NewObject()
	data := &promiseData{}
	object := promise.Object()
	object.setHidden(promiseStateKey, data)
	object.setHidden("then", Func(func(this Value, args ...Value) Value {
		return PromiseThen(this, Arg(args, 0), Arg(args, 1))
	}))
	object.setHidden("catch", Func(func(this Value, args ...Value) Value {
		return PromiseCatch(this, Arg(args, 0))
	}))
	object.setHidden("finally", Func(func(this Value, args ...Value) Value {
		return PromiseFinally(this, Arg(args, 0))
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

// promiseSettlers settle a promise directly. They are the terminal callbacks
// of the thenable resolution procedure, not the publicly visible resolve
// function, which must re-enter assimilation for its argument.
func promiseSettlers(data *promiseData) (func(Value) Value, func(Value) Value) {
	return func(v Value) Value {
			settlePromise(data, promiseFulfilled, v)
			return Undefined
		}, func(v Value) Value {
			settlePromise(data, promiseRejected, v)
			return Undefined
		}
}

// promiseResolvers returns the resolve/reject functions stored on promise
// reactions. resolve uses the same assimilation authority as Promise.resolve,
// including the self-resolution guard for the promise being settled.
func promiseResolvers(promise Value, data *promiseData) (func(Value) Value, func(Value) Value) {
	settleResolve, settleReject := promiseSettlers(data)
	resolve := func(v Value) Value {
		assimilateWithSelf(v, promise, settleResolve, settleReject)
		return Undefined
	}
	return resolve, settleReject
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
			reaction.resolve(result)
		}
		return Undefined
	})
}

func callable(v Value) bool {
	return v.kind == KindFunction && v.function != nil && v.function.call != nil
}

// adoptPromiseResult makes the derived promise wait when a callback returns a
// promise or thenable. Settled promises still take one microtask tick, like
// JavaScript's thenable assimilation job, to preserve Node's interleaving
// order. Keep this helper for async adoption paths outside this file.
func adoptPromiseResult(result Value, resolve, reject func(Value)) {
	assimilateThenable(result, &thenableContext{
		resolve: func(v Value) Value { resolve(v); return Undefined },
		reject:  func(v Value) Value { reject(v); return Undefined },
		origin:  result,
	})
}

// reportUnhandledRejections runs only after RunMicrotasks has fully drained
// the FIFO queue. A rejection handled by a reaction attached in any task of
// that drain is skipped; reported rejections are never printed again.
func reportUnhandledRejections() {
	for _, data := range pendingRejections {
		if data.handled || data.reported {
			continue
		}
		data.reported = true
		PrintError(data.value)
	}
}

func resetUnhandledRejections() {
	pendingRejections = nil
}

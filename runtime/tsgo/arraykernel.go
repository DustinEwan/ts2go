package tsgo

import (
	"math"
	"sort"
)

// Array kernels are the static-array lowering targets introduced by the
// native-lowering refactor (P4). When a call site's receiver has a static
// array shape, the emitter calls the matching kernel directly instead of
// emitting a dynamic tsgo.CallMethod dispatch through arrayMethod.
//
// Each kernel mirrors the dynamic ABI's semantics exactly — including its
// fail-closed behaviors (comparator TypeError, empty-reduce TypeError) — so
// the dynamic ABI's semantics are preserved.
//
// Fallback-branch classification (C3): the emitter only emits a kernel call at
// sites where the shape pass proved the receiver family, so the
// non-array-receiver branch is unreachable under static lowering and fails
// closed via kernelInvariant (a compiler invariant violation) instead of
// silently retrying the dynamic CallMethod ABI. The callback branches are
// genuine gaps (the receiver shape proof says nothing about the callback's
// runtime kind) and raise the dynamic dispatch's exact TypeError payloads in
// kernel; the reduce/reduceRight callback check is owned by the shared
// arrayReduce helper, which both paths reach.

// --- index access ---

// ArrayAt lowers Array.prototype.at.
func ArrayAt(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayAt", "array", v)
	}
	i := signedIndex(Arg(args, 0), v.array.length)
	if i < 0 || i >= v.array.length {
		return Undefined
	}
	return v.array.Get(i)
}

// --- slicing ---

// ArraySlice lowers Array.prototype.slice.
func ArraySlice(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArraySlice", "array", v)
	}
	return arraySlice(v.array, Arg(args, 0), Arg(args, 1))
}

// --- search ---

// ArrayIndexOf lowers Array.prototype.indexOf.
func ArrayIndexOf(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayIndexOf", "array", v)
	}
	needle := Arg(args, 0)
	return Number(float64(arrayIndexOf(v.array, needle, fromIndex(Arg(args, 1), v.array.length))))
}

// ArrayLastIndexOf lowers Array.prototype.lastIndexOf.
func ArrayLastIndexOf(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayLastIndexOf", "array", v)
	}
	needle := Arg(args, 0)
	return Number(float64(arrayLastIndexOf(v.array, needle, lastFromIndex(Arg(args, 1), v.array.length))))
}

// ArrayIncludes lowers Array.prototype.includes (SameValueZero).
func ArrayIncludes(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayIncludes", "array", v)
	}
	needle := Arg(args, 0)
	return Bool(arrayIncludes(v.array, needle, fromIndex(Arg(args, 1), v.array.length)))
}

// --- iteration (callback-taking) ---

// callbackArg validates an array receiver and extracts (callback, thisArg).
// It returns ok=false for a non-array receiver (an invariant violation at a
// static site) or a non-function callback (a genuine gap: the receiver shape
// proof says nothing about the callback's runtime kind); callers distinguish
// the two and fail accordingly.
func callbackArg(v Value, name string, args []Value) (*Array, Value, Value, bool) {
	if v.kind != KindArray {
		return nil, Undefined, Undefined, false
	}
	cb := Arg(args, 0)
	if cb.kind != KindFunction {
		return nil, Undefined, Undefined, false
	}
	return v.array, cb, Arg(args, 1), true
}

// callbackGap raises the dynamic dispatch's exact TypeError payload for a
// non-function callback on a statically-proven array receiver (C3: genuine
// gap, implemented in kernel).
func callbackGap(name string) {
	Throw(TypeError(name + " callback is not a function"))
}

// ArrayForEach lowers Array.prototype.forEach.
func ArrayForEach(v Value, args ...Value) Value {
	a, callback, thisArg, ok := callbackArg(v, "forEach", args)
	if !ok {
		if v.kind != KindArray {
			kernelInvariant("ArrayForEach", "array", v)
		}
		callbackGap("forEach")
	}
	self := v
	n := a.length // JS methods snapshot the length before invoking callbacks.
	for i := 0; i < n; i++ {
		if a.Has(i) {
			CallValueOn(callback, thisArg, a.Get(i), Number(float64(i)), self)
		}
	}
	return Undefined
}

// ArrayMap lowers Array.prototype.map.
func ArrayMap(v Value, args ...Value) Value {
	a, callback, thisArg, ok := callbackArg(v, "map", args)
	if !ok {
		if v.kind != KindArray {
			kernelInvariant("ArrayMap", "array", v)
		}
		callbackGap("map")
	}
	self := v
	n := a.length
	out := newArray()
	out.length = n
	for i := 0; i < n; i++ {
		if a.Has(i) {
			out.Set(i, CallValueOn(callback, thisArg, a.Get(i), Number(float64(i)), self))
		}
	}
	return ArrayValue(out)
}

// ArrayFilter lowers Array.prototype.filter.
func ArrayFilter(v Value, args ...Value) Value {
	a, callback, thisArg, ok := callbackArg(v, "filter", args)
	if !ok {
		if v.kind != KindArray {
			kernelInvariant("ArrayFilter", "array", v)
		}
		callbackGap("filter")
	}
	self := v
	n := a.length
	out := newArray()
	for i := 0; i < n; i++ {
		if a.Has(i) {
			val := a.Get(i)
			if Truthy(CallValueOn(callback, thisArg, val, Number(float64(i)), self)) {
				out.Push(val)
			}
		}
	}
	return ArrayValue(out)
}

// ArrayReduce lowers Array.prototype.reduce. The callback-kind check is owned
// by the shared arrayReduce helper (both the kernel and the dynamic dispatch
// reach it), so a non-function callback raises the exact dynamic TypeError
// without a CallMethod retry; only a non-array receiver — unreachable at a
// static site — fails closed (C3 classification).
func ArrayReduce(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayReduce", "array", v)
	}
	return arrayReduce(v.array, false, args, v)
}

// ArrayReduceRight lowers Array.prototype.reduceRight.
func ArrayReduceRight(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayReduceRight", "array", v)
	}
	return arrayReduce(v.array, true, args, v)
}

// --- sorting ---

// ArraySort lowers Array.prototype.sort.
func ArraySort(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArraySort", "array", v)
	}
	items, ok := sortTarget(v, args) // comparator errors raise in the fast path.
	if !ok {
		kernelInvariant("ArraySort", "array", v)
	}
	sort.SliceStable(items, func(i, j int) bool {
		compare := Arg(args, 0)
		x, y := items[i], items[j]
		if compare.kind == KindFunction {
			c := CallValueOn(compare, Undefined, x, y).ToNumber()
			return !math.IsNaN(c) && c < 0
		}
		return compareUnits(x.ToStringValue().UTF16(), y.ToStringValue().UTF16()) < 0
	})
	for i, item := range items {
		v.array.Set(i, item)
	}
	return v
}

// sortTarget returns the elements to sort. Non-function comparators raise the
// dynamic dispatch's TypeError (a genuine gap on any receiver). ok=false only
// for a non-array receiver, which is unreachable at a static site.
func sortTarget(v Value, args []Value) ([]Value, bool) {
	if v.kind != KindArray {
		return nil, false
	}
	compare := Arg(args, 0)
	if !compare.IsUndefined() && compare.kind != KindFunction {
		Throw(TypeError("sort comparator is not a function"))
	}
	n := v.array.length
	items := make([]Value, 0, n)
	for i := 0; i < n; i++ {
		if v.array.Has(i) {
			if val := v.array.Get(i); !val.IsUndefined() {
				items = append(items, val)
			}
		}
	}
	return items, true
}

// --- element mutation ---

// ArrayFill lowers Array.prototype.fill.
func ArrayFill(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayFill", "array", v)
	}
	n := v.array.length
	start := relativeIndex(Arg(args, 1), n)
	end := n
	if !Arg(args, 2).IsUndefined() {
		end = relativeIndex(Arg(args, 2), n)
	}
	value := Arg(args, 0)
	for i := start; i < end && i < n; i++ {
		v.array.Set(i, value)
	}
	return v
}

// ArrayCopyWithin lowers Array.prototype.copyWithin.
func ArrayCopyWithin(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayCopyWithin", "array", v)
	}
	return arrayCopyWithin(v.array, args)
}

// ArraySplice lowers Array.prototype.splice.
func ArraySplice(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArraySplice", "array", v)
	}
	return arraySplice(v.array, args)
}

// --- flattening ---

// ArrayFlat lowers Array.prototype.flat.
func ArrayFlat(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayFlat", "array", v)
	}
	depth := toIntegerOrInfinity(Arg(args, 0))
	if Arg(args, 0).IsUndefined() {
		depth = 1
	}
	if depth < 0 {
		depth = 0
	}
	return arrayFlat(v.array, depth)
}

// ArrayFlatMap lowers Array.prototype.flatMap.
func ArrayFlatMap(v Value, args ...Value) Value {
	if v.kind != KindArray {
		kernelInvariant("ArrayFlatMap", "array", v)
	}
	callback := Arg(args, 0)
	if callback.kind != KindFunction {
		Throw(TypeError("flatMap callback is not a function"))
	}
	thisArg := Arg(args, 1)
	n := v.array.length
	mapped := newArray()
	mapped.length = n
	for i := 0; i < n; i++ {
		if v.array.Has(i) {
			mapped.Set(i, CallValueOn(callback, thisArg, v.array.Get(i), Number(float64(i)), v))
		}
	}
	return arrayFlat(mapped, 1)
}

// --- tail helpers ---

// ArrayFindLast lowers Array.prototype.findLast.
func ArrayFindLast(v Value, args ...Value) Value {
	a, callback, thisArg, ok := callbackArg(v, "findLast", args)
	if !ok {
		if v.kind != KindArray {
			kernelInvariant("ArrayFindLast", "array", v)
		}
		callbackGap("findLast")
	}
	self := v
	n := a.length
	for i := n - 1; i >= 0; i-- {
		val := a.Get(i)
		if Truthy(CallValueOn(callback, thisArg, val, Number(float64(i)), self)) {
			return val
		}
	}
	return Undefined
}

// ArrayFindLastIndex lowers Array.prototype.findLastIndex.
func ArrayFindLastIndex(v Value, args ...Value) Value {
	a, callback, thisArg, ok := callbackArg(v, "findLastIndex", args)
	if !ok {
		if v.kind != KindArray {
			kernelInvariant("ArrayFindLastIndex", "array", v)
		}
		callbackGap("findLastIndex")
	}
	self := v
	n := a.length
	for i := n - 1; i >= 0; i-- {
		if Truthy(CallValueOn(callback, thisArg, a.Get(i), Number(float64(i)), self)) {
			return Number(float64(i))
		}
	}
	return Number(-1)
}

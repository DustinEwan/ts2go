package tsgo

import (
	"fmt"
	"math"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

// String kernels are the static-string lowering targets introduced by the
// native-lowering refactor (P3). For a method call whose receiver has a static
// string shape, the emitter calls the matching kernel directly instead of
// emitting a dynamic tsgo.CallMethod dispatch.
//
// Each kernel takes the fast path for a KindString receiver — either through a
// runtime/prim kernel or through direct UTF-16 manipulation that mirrors the
// dynamic stringMethod dispatch exactly.
//
// Fallback-branch classification (C3): the emitter only emits a kernel call at
// sites where the shape pass proved the receiver family, so the
// non-string-receiver branch is unreachable under static lowering and fails
// closed via kernelInvariant (a compiler invariant violation) instead of
// silently retrying the dynamic CallMethod ABI. The repeat/padEnd error paths
// are genuine gaps (legitimate runtime inputs on a statically-proven string)
// and are implemented in-kernel with the dynamic dispatch's exact RangeError
// payloads.

// kernelInvariant reports a violated static-lowering invariant: the emitter
// only emits a kernel call at sites where the shape pass proved the receiver
// family, so reaching a non-matching-kind branch means the compiler emitted a
// kernel call for the wrong receiver kind. Fail closed with a panic rather
// than silently retrying the dynamic CallMethod ABI, which would mask the
// invariant violation and could diverge from the static semantics.
func kernelInvariant(kernel, expected string, v Value) {
	panic(fmt.Sprintf("tsgo: %s invariant violated: static call site reached with a %d-kind receiver, expected %s", kernel, int(v.kind), expected))
}

// --- character access ---

// StringAt lowers String.prototype.at.
func StringAt(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringAt", "string", v)
	}
	i := signedIndex(Arg(args, 0), len(v.units))
	if i >= 0 && i < len(v.units) {
		return StringFromUTF16([]uint16{v.units[i]})
	}
	return Undefined
}

// StringCharAt lowers String.prototype.charAt.
func StringCharAt(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringCharAt", "string", v)
	}
	i := intFromValue(Arg(args, 0))
	if i >= 0 && i < len(v.units) {
		return StringFromUTF16([]uint16{v.units[i]})
	}
	return String("")
}

// StringCodePointAt lowers String.prototype.codePointAt.
func StringCodePointAt(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringCodePointAt", "string", v)
	}
	i := intFromValue(Arg(args, 0))
	if i < 0 || i >= len(v.units) {
		return Undefined
	}
	return Number(float64(prim.JSString(v.units).CodePointAt(i)))
}

// --- slicing ---

// StringSlice lowers String.prototype.slice.
func StringSlice(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringSlice", "string", v)
	}
	start := relativeIndex(Arg(args, 0), len(v.units))
	end := len(v.units)
	if !Arg(args, 1).IsUndefined() {
		end = relativeIndex(Arg(args, 1), len(v.units))
	}
	return StringFromUTF16(sliceUnits(v.units, start, end))
}

// StringSubstring lowers String.prototype.substring.
func StringSubstring(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringSubstring", "string", v)
	}
	start := clampIndex(toIntegerOrInfinity(Arg(args, 0)), len(v.units))
	end := len(v.units)
	if !Arg(args, 1).IsUndefined() {
		end = clampIndex(toIntegerOrInfinity(Arg(args, 1)), len(v.units))
	}
	if start > end {
		start, end = end, start
	}
	return StringFromUTF16(sliceUnits(v.units, start, end))
}

// StringSubstr lowers String.prototype.substr.
func StringSubstr(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringSubstr", "string", v)
	}
	units := v.units
	startFloat := toIntegerOrInfinity(Arg(args, 0))
	if startFloat < 0 {
		startFloat += float64(len(units))
	}
	start := clampIndex(startFloat, len(units))
	count := toIntegerOrInfinity(Arg(args, 1))
	if Arg(args, 1).IsUndefined() || math.IsInf(count, 1) || count > float64(len(units)) {
		count = float64(len(units))
	}
	if count <= 0 {
		return String("")
	}
	return StringFromUTF16(sliceUnits(units, start, minInt(len(units), start+int(count))))
}

// --- search (runtime/prim kernels; oracle-verified semantics) ---

// StringIndexOf lowers String.prototype.indexOf.
func StringIndexOf(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringIndexOf", "string", v)
	}
	needle := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	return Number(float64(prim.JSString(v.units).IndexOf(needle, fromIndex(Arg(args, 1), len(v.units)))))
}

// StringLastIndexOf lowers String.prototype.lastIndexOf with the oracle-verified
// negative-from semantics (negative from is treated as 0, not length+from).
func StringLastIndexOf(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringLastIndexOf", "string", v)
	}
	needle := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	from := len(v.units)
	if !Arg(args, 1).IsUndefined() {
		from = int(toIntegerOrInfinity(Arg(args, 1)))
	}
	return Number(float64(prim.JSString(v.units).LastIndexOf(needle, from)))
}

// StringIncludes lowers String.prototype.includes.
func StringIncludes(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringIncludes", "string", v)
	}
	needle := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	return Bool(prim.JSString(v.units).Includes(needle, fromIndex(Arg(args, 1), len(v.units))))
}

// StringStartsWith lowers String.prototype.startsWith.
func StringStartsWith(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringStartsWith", "string", v)
	}
	needle := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	return Bool(prim.JSString(v.units).StartsWith(needle, int(toIntegerOrInfinity(Arg(args, 1)))))
}

// StringEndsWith lowers String.prototype.endsWith.
func StringEndsWith(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringEndsWith", "string", v)
	}
	needle := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	end := len(v.units)
	if !Arg(args, 1).IsUndefined() {
		end = int(toIntegerOrInfinity(Arg(args, 1)))
	}
	return Bool(prim.JSString(v.units).EndsWith(needle, end))
}

// --- case (runtime/prim full-case-mapping kernels) ---

// StringToUpper lowers String.prototype.toUpperCase (full case mapping).
func StringToUpper(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringToUpper", "string", v)
	}
	return StringFromUTF16(prim.JSString(v.units).ToUpper())
}

// StringToLower lowers String.prototype.toLowerCase (full case mapping).
func StringToLower(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringToLower", "string", v)
	}
	return StringFromUTF16(prim.JSString(v.units).ToLower())
}

// --- trim (runtime/prim unit-based JS-whitespace kernels) ---

// StringTrim lowers String.prototype.trim.
func StringTrim(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringTrim", "string", v)
	}
	return StringFromUTF16(prim.JSString(v.units).Trim())
}

// StringTrimStart lowers String.prototype.trimStart.
func StringTrimStart(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringTrimStart", "string", v)
	}
	return StringFromUTF16(prim.JSString(v.units).TrimStart())
}

// StringTrimEnd lowers String.prototype.trimEnd.
func StringTrimEnd(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringTrimEnd", "string", v)
	}
	return StringFromUTF16(prim.JSString(v.units).TrimEnd())
}

// --- construction ---

// StringRepeat lowers String.prototype.repeat. The error path (negative /
// infinite count, or overflow) is a genuine gap on a statically-proven string
// receiver and raises the dynamic dispatch's exact RangeError payloads in
// kernel rather than retrying CallMethod (C3 classification).
func StringRepeat(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringRepeat", "string", v)
	}
	count := toIntegerOrInfinity(Arg(args, 0))
	if out, ok := prim.JSString(v.units).Repeat(count); ok {
		return StringFromUTF16(out)
	}
	if count < 0 || math.IsInf(count, 1) {
		Throw(RangeError("Invalid count value"))
	}
	Throw(RangeError("Invalid string length"))
	return Undefined
}

// StringConcat lowers String.prototype.concat.
func StringConcat(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringConcat", "string", v)
	}
	out := append([]uint16(nil), v.units...)
	for _, a := range args {
		out = append(out, a.ToStringValue().UTF16()...)
	}
	return StringFromUTF16(out)
}

// StringPadEnd lowers String.prototype.padEnd. The overflow error path
// (target >= max string length) is a genuine gap on a statically-proven string
// receiver and raises the dynamic dispatch's exact RangeError payload in
// kernel (C3 classification).
func StringPadEnd(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringPadEnd", "string", v)
	}
	target := toLength(Arg(args, 0))
	pad := Arg(args, 1)
	if pad.IsUndefined() {
		pad = String(" ")
	} else {
		pad = pad.ToStringValue()
	}
	if out, ok := prim.JSString(v.units).PadEnd(target, prim.JSString(pad.UTF16())); ok {
		return StringFromUTF16(out)
	}
	Throw(RangeError("Invalid string length"))
	return Undefined
}

// StringSplit lowers String.prototype.split (string separators; limit<=0 and
// limit==0 follow the dynamic dispatch: 0 yields an empty array).
func StringSplit(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringSplit", "string", v)
	}
	sepArg := Arg(args, 0)
	limit := -1
	if !Arg(args, 1).IsUndefined() {
		limit = int(Arg(args, 1).ToUint32())
	}
	if limit == 0 {
		return NewArray()
	}
	var sepPtr *prim.JSString
	if !sepArg.IsUndefined() {
		s := prim.JSString(sepArg.ToStringValue().UTF16())
		sepPtr = &s
	}
	parts := prim.JSString(v.units).Split(sepPtr, limit)
	vals := make([]Value, len(parts))
	for i, p := range parts {
		vals[i] = StringFromUTF16(p)
	}
	return NewArray(vals...)
}

// StringLocaleCompare lowers String.prototype.localeCompare (code-point
// ordering; locale-sensitive collation is out of scope).
func StringLocaleCompare(v Value, args ...Value) Value {
	if v.kind != KindString {
		kernelInvariant("StringLocaleCompare", "string", v)
	}
	other := prim.JSString(Arg(args, 0).ToStringValue().UTF16())
	return Number(float64(prim.Compare(prim.JSString(v.units), other)))
}

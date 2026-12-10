// Package prim holds the JavaScript-semantics primitives of the ts2go
// runtime: pure functions and containers over JS value representations
// (UTF-16 code unit strings, IEEE-754 numbers, ordered collections,
// microtasks, and the throw model).
//
// The package deliberately does NOT depend on runtime/tsgo: it is the
// semantic authority that tsgo's Value ABI and the compiler's static
// lowerings both build on. See docs/d1-string-decision.md for the string
// representation decision (UTF-16 code units, Option A).
package prim

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// JSString is the runtime string representation: UTF-16 code units. Lone
// surrogates survive as-is (WTF-16), matching JavaScript string semantics.
type JSString []uint16

// Units returns the code units of s.
func (s JSString) Units() []uint16 { return []uint16(s) }

// Len returns the length of s in UTF-16 code units (String.length).
func (s JSString) Len() int { return len(s) }

// FromGo converts a UTF-8 Go string to JSString. WTF-8 encoded surrogates
// are recognized so lone surrogates survive the conversion; other invalid
// UTF-8 bytes become U+FFFD.
func FromGo(s string) JSString {
	units := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if surrogate, size, ok := wtf8SurrogateAt(s, i); ok {
			units = append(units, surrogate)
			i += size
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			units = append(units, uint16(unicode.ReplacementChar))
			i++
			continue
		}
		if r < 0x10000 {
			units = append(units, uint16(r))
		} else {
			r -= 0x10000
			units = append(units, 0xd800+uint16(r>>10), 0xdc00+uint16(r&0x3ff))
		}
		i += size
	}
	return JSString(units)
}

// ToGo converts JSString to a UTF-8 Go string, replacing unpaired surrogates
// with U+FFFD.
func (s JSString) ToGo() string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		u := s[i]
		if !utf16.IsSurrogate(rune(u)) {
			b.WriteRune(rune(u))
			continue
		}
		if i+1 < len(s) && IsSurrogatePair(u, s[i+1]) {
			b.WriteRune(utf16.DecodeRune(rune(u), rune(s[i+1])))
			i++
			continue
		}
		b.WriteRune(unicode.ReplacementChar)
	}
	return b.String()
}

// wtf8SurrogateAt decodes a three-byte UTF-8 encoding of a surrogate code
// point (which is not valid Unicode scalar value UTF-8).
func wtf8SurrogateAt(s string, i int) (uint16, int, bool) {
	if i+3 > len(s) || s[i] != 0xed {
		return 0, 0, false
	}
	b1, b2 := s[i+1], s[i+2]
	if b1 < 0xa0 || b1 > 0xbf || b2 < 0x80 || b2 > 0xbf {
		return 0, 0, false
	}
	u := uint16(0xd000) | (uint16(b1&0x3f) << 6) | uint16(b2&0x3f)
	return u, 3, true
}

// IsSurrogatePair reports whether hi/lo form a UTF-16 surrogate pair.
func IsSurrogatePair(hi, lo uint16) bool {
	return hi >= 0xd800 && hi <= 0xdbff && lo >= 0xdc00 && lo <= 0xdfff
}

// IsWhitespace reports whether r is JS whitespace (ECMAScript WhiteSpace +
// LineTerminator + U+FEFF).
func IsWhitespace(r rune) bool {
	return r == 0xfeff || unicode.IsSpace(r)
}

// TrimJSWhitespace trims JS whitespace from both ends of a UTF-8 string.
func TrimJSWhitespace(s string) string {
	return strings.TrimFunc(s, IsWhitespace)
}

// Equal reports whether a and b are the same string (code-unit equality).
func Equal(a, b JSString) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CharAt returns the code unit at i, or 0 when out of range.
func (s JSString) CharAt(i int) uint16 {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}

// CharCodeAt returns the code unit at i, or -1 when out of range.
func (s JSString) CharCodeAt(i int) int {
	if i < 0 || i >= len(s) {
		return -1
	}
	return int(s[i])
}

// CodePointAt returns the code point at i (decoding surrogate pairs), or -1
// when out of range.
func (s JSString) CodePointAt(i int) int {
	if i < 0 || i >= len(s) {
		return -1
	}
	if s[i] >= 0xd800 && s[i] <= 0xdbff && i+1 < len(s) && IsSurrogatePair(s[i], s[i+1]) {
		return int(utf16.DecodeRune(rune(s[i]), rune(s[i+1])))
	}
	return int(s[i])
}

// Slice returns s[start:end] with relative-index semantics already applied
// by the caller; it clamps defensively.
func (s JSString) Slice(start, end int) JSString {
	start = ClampIndex(start, len(s))
	end = ClampIndex(end, len(s))
	if start > end {
		start, end = end, start
	}
	return JSString(append([]uint16(nil), s[start:end]...))
}

// Substring implements String.prototype.substring semantics. hasEnd is
// false when the end argument was undefined.
func (s JSString) Substring(start float64, end float64, hasEnd bool) JSString {
	lo := ClampIndexFloat(ToIntegerOrInfinity(start), len(s))
	hi := len(s)
	if hasEnd {
		hi = ClampIndexFloat(ToIntegerOrInfinity(end), len(s))
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	return JSString(append([]uint16(nil), s[lo:hi]...))
}

// IndexOf returns the first index of needle at or after from, or -1.
func (s JSString) IndexOf(needle JSString, from int) int {
	if from < 0 {
		from = 0
	}
	if len(needle) == 0 {
		if from > len(s) {
			return len(s)
		}
		return from
	}
	for i := from; i+len(needle) <= len(s); i++ {
		if Equal(s[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

// LastIndexOf returns the last index of needle at or before from, or -1.
// Negative from is treated as 0 (verified against the Node oracle:
// "aaa".lastIndexOf("a", -1) === 0, "banana".lastIndexOf("na", -99) === -1).
func (s JSString) LastIndexOf(needle JSString, from int) int {
	if from < 0 {
		from = 0
	}
	if len(needle) == 0 {
		if from > len(s) {
			return len(s)
		}
		return from
	}
	if from > len(s)-len(needle) {
		from = len(s) - len(needle)
	}
	for i := from; i >= 0; i-- {
		if Equal(s[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

// Includes reports whether needle occurs in s (optionally from from).
func (s JSString) Includes(needle JSString, from int) bool {
	return s.IndexOf(needle, from) >= 0
}

// StartsWith reports whether s starts with needle at position pos.
func (s JSString) StartsWith(needle JSString, pos int) bool {
	pos = ClampIndex(pos, len(s))
	return len(needle) <= len(s)-pos && Equal(s[pos:pos+len(needle)], needle)
}

// EndsWith reports whether s ends with needle at position end.
func (s JSString) EndsWith(needle JSString, end int) bool {
	end = ClampIndex(end, len(s))
	return len(needle) <= end && Equal(s[end-len(needle):end], needle)
}

// fullUpperMap lists full case mappings that expand to multiple code points
// (JS String.prototype.toUpperCase uses full, not simple, case mapping).
var fullUpperMap = map[rune]string{
	0x00df: "SS",      // ß
	0x0149: "\u02bcN", // ŉ
	0xfb00: "FF",      // ﬀ
	0xfb01: "FI",      // ﬁ
	0xfb02: "FL",      // ﬂ
	0xfb03: "FFI",     // ﬃ
	0xfb04: "FFL",     // ﬄ
	0xfb05: "ST",      // ﬅ
	0xfb06: "ST",      // ﬆ
}

// fullLowerMap lists full lower-case mappings that expand.
var fullLowerMap = map[rune]string{
	0x0130: "i\u0307", // İ → i + combining dot above
	0x0149: "\u02bcn", // ŉ
}

// ToUpper returns the upper-case form (JS full case mapping; lone surrogates
// are preserved).
func (s JSString) ToUpper() JSString {
	return s.MapCase(func(r rune) string {
		if ext, ok := fullUpperMap[r]; ok {
			return ext
		}
		return string(unicode.ToUpper(r))
	})
}

// MapCase applies mapRune per code point with surrogate-pair awareness.
// Surrogate pairs are decoded, mapped, and re-encoded; lone surrogates pass
// through unchanged (JS case mapping does not transform unpaired surrogates).
func (s JSString) MapCase(mapRune func(rune) string) JSString {
	var out JSString
	for i := 0; i < len(s); {
		u := s[i]
		if u >= 0xd800 && u <= 0xdbff && i+1 < len(s) && IsSurrogatePair(u, s[i+1]) {
			r := utf16.DecodeRune(rune(u), rune(s[i+1]))
			out = append(out, FromGo(mapRune(r))...)
			i += 2
			continue
		}
		if u >= 0xd800 && u <= 0xdfff {
			// Lone surrogate: preserved verbatim.
			out = append(out, u)
			i++
			continue
		}
		out = append(out, FromGo(mapRune(rune(u)))...)
		i++
	}
	return out
}

// ToLower returns the lower-case form (see ToUpper).
func (s JSString) ToLower() JSString {
	return s.MapCase(func(r rune) string {
		if ext, ok := fullLowerMap[r]; ok {
			return ext
		}
		return string(unicode.ToLower(r))
	})
}

// Trim returns s with JS whitespace removed from both ends (unit-based so
// lone surrogates survive).
func (s JSString) Trim() JSString {
	lo, hi := 0, len(s)
	for lo < hi && IsWhitespace(rune(s[lo])) {
		lo++
	}
	for hi > lo && IsWhitespace(rune(s[hi-1])) {
		hi--
	}
	return JSString(append([]uint16(nil), s[lo:hi]...))
}

// TrimStart returns s with leading JS whitespace removed.
func (s JSString) TrimStart() JSString {
	lo := 0
	for lo < len(s) && IsWhitespace(rune(s[lo])) {
		lo++
	}
	return JSString(append([]uint16(nil), s[lo:]...))
}

// TrimEnd returns s with trailing JS whitespace removed.
func (s JSString) TrimEnd() JSString {
	hi := len(s)
	for hi > 0 && IsWhitespace(rune(s[hi-1])) {
		hi--
	}
	return JSString(append([]uint16(nil), s[:hi]...))
}

// Repeat repeats s count times; ok is false when the count is invalid
// (negative or infinite) or the result would exceed the max string length.
func (s JSString) Repeat(count float64) (JSString, bool) {
	if count < 0 || math.IsInf(count, 1) {
		return nil, false
	}
	if count == 0 || len(s) == 0 {
		return JSString{}, true
	}
	if count >= float64(MaxStringLength)/float64(len(s)) {
		return nil, false
	}
	out := make([]uint16, 0, len(s)*int(count))
	for i := 0; i < int(count); i++ {
		out = append(out, s...)
	}
	return JSString(out), true
}

// Concat returns s followed by the given suffixes.
func (s JSString) Concat(suffixes ...JSString) JSString {
	total := len(s)
	for _, suf := range suffixes {
		total += len(suf)
	}
	out := make([]uint16, 0, total)
	out = append(out, s...)
	for _, suf := range suffixes {
		out = append(out, suf...)
	}
	return JSString(out)
}

// PadStart pads s on the left with pad (repeating/truncating it) to target
// code units. ok is false when target exceeds the max string length.
func (s JSString) PadStart(target float64, pad JSString) (JSString, bool) {
	return s.pad(target, pad, true)
}

// PadEnd pads s on the right with pad to target code units.
func (s JSString) PadEnd(target float64, pad JSString) (JSString, bool) {
	return s.pad(target, pad, false)
}

func (s JSString) pad(target float64, pad JSString, left bool) (JSString, bool) {
	if target >= float64(MaxStringLength) {
		return nil, false
	}
	if target <= float64(len(s)) {
		return JSString(append([]uint16(nil), s...)), true
	}
	if len(pad) == 0 {
		return JSString(append([]uint16(nil), s...)), true
	}
	fill := int(target) - len(s)
	filler := make([]uint16, fill)
	for i := range filler {
		filler[i] = pad[i%len(pad)]
	}
	out := make([]uint16, 0, len(s)+fill)
	if left {
		out = append(out, filler...)
		out = append(out, s...)
	} else {
		out = append(out, s...)
		out = append(out, filler...)
	}
	return JSString(out), true
}

// Compare returns code-point ordering of a against b (locale-sensitive
// collation is out of scope), matching the runtime's localeCompare.
func Compare(a, b JSString) int {
	return strings.Compare(a.ToGo(), b.ToGo())
}

// Split splits s on sep. An empty sep splits into single code units; a nil
// sep (undefined argument) yields the whole string as one part. limit <= 0
// means no limit.
func (s JSString) Split(sep *JSString, limit int) []JSString {
	if limit <= 0 {
		// JS semantics: limit 0 or negative means no limit.
		limit = 0
	}
	var parts []JSString
	if sep == nil {
		parts = append(parts, JSString(append([]uint16(nil), s...)))
	} else if len(*sep) == 0 {
		for _, u := range s {
			parts = append(parts, JSString([]uint16{u}))
		}
	} else {
		start := 0
		for {
			i := s.IndexOf(*sep, start)
			if i < 0 {
				break
			}
			parts = append(parts, JSString(append([]uint16(nil), s[start:i]...)))
			start = i + len(*sep)
		}
		parts = append(parts, JSString(append([]uint16(nil), s[start:]...)))
	}
	if limit > 0 && len(parts) > limit {
		parts = parts[:limit]
	}
	return parts
}

// MaxStringLength is the implementation ceiling for string length: V8's
// kMaxLength ((1<<29) - 24 on 64-bit), matching the dynamic runtime's
// maxJSStringLength so prim-backed kernels and the dynamic dispatch raise
// overflow errors at exactly the same boundary (C3 kernel classification).
const MaxStringLength = 1<<29 - 24

// ClampIndex clamps i into [0, n].
func ClampIndex(i int, n int) int {
	if i < 0 {
		return 0
	}
	if i > n {
		return n
	}
	return i
}

// ClampIndexFloat mirrors the runtime's clampIndex: NaN and negatives clamp
// to 0, +Inf and over-length clamp to n.
func ClampIndexFloat(f float64, n int) int {
	if math.IsNaN(f) || f < 0 {
		return 0
	}
	if math.IsInf(f, 0) || f > float64(n) {
		return n
	}
	return int(f)
}

// ToIntegerOrInfinity implements ECMAScript ToIntegerOrInfinity.
func ToIntegerOrInfinity(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	if math.IsInf(f, 0) {
		return f
	}
	return math.Trunc(f)
}

// IsNaN reports whether f is NaN.
func IsNaN(f float64) bool { return math.IsNaN(f) }

// IsInfinite reports whether f is +Inf or -Inf.
func IsInfinite(f float64) bool { return math.IsInf(f, 0) }

// ToLength mirrors the runtime's toLength for already-coerced numbers.
func ToLength(f float64) float64 {
	n := ToIntegerOrInfinity(f)
	if n <= 0 {
		return 0
	}
	if n > float64(MaxStringLength) {
		return float64(MaxStringLength)
	}
	return n
}

// RelativeIndex mirrors the runtime's relativeIndex: resolve a possibly
// negative index against length n.
func RelativeIndex(f float64, n int) int {
	i := ToIntegerOrInfinity(f)
	if i < 0 {
		i += float64(n)
	}
	return ClampIndexFloat(i, n)
}

// LastStringFromIndex mirrors the runtime's lastStringFromIndex for numeric
// arguments (the undefined case is handled by the caller).
func LastStringFromIndex(f float64, n int) int {
	i := ToIntegerOrInfinity(f)
	if i < 0 {
		i += float64(n)
	}
	if i > float64(n) {
		return n
	}
	if i < 0 {
		return -1
	}
	return int(i)
}

// FromIndex mirrors the runtime's fromIndex: clamp a possibly-fractional
// index into [0, n].
func FromIndex(f float64, n int) int {
	return ClampIndexFloat(ToIntegerOrInfinity(f), n)
}

// SignedIndex mirrors the runtime's signedIndex: relative indexing returning
// -1 for out-of-range results.
func SignedIndex(f float64, n int) int {
	i := float64(RelativeIndex(f, n))
	if IsNaN(i) || i < 0 || i >= float64(n) {
		return -1
	}
	return int(i)
}

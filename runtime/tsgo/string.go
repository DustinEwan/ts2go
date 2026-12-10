package tsgo

import (
	"math"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

// StringRaw implements String.raw: raw template segments are concatenated
// with substitutions placed between them. Values are joined as UTF-16 code
// units so lone surrogates survive exactly as in JavaScript.
func StringRaw(args ...Value) Value {
	if len(args) == 0 || args[0].IsNull() || args[0].IsUndefined() {
		Throw(TypeError("Cannot convert undefined or null to object"))
	}
	raw := Get(args[0], String("raw"))
	if raw.IsNull() || raw.IsUndefined() {
		Throw(TypeError("Cannot convert undefined or null to object"))
	}
	length := int(Get(raw, String("length")).ToNumber())
	units := make([]uint16, 0)
	for i := 0; i < length; i++ {
		part := Get(raw, Number(float64(i))).ToStringValue()
		units = append(units, part.UTF16()...)
		if i+1 < length && i < len(args)-1 {
			sub := args[i+1].ToStringValue()
			units = append(units, sub.UTF16()...)
		}
	}
	return StringFromUTF16(units)
}

// utf16FromGo converts a UTF-8 Go string to UTF-16 code units. WTF-8 encoded
// surrogates are recognized so lone surrogates survive the conversion; other
// invalid UTF-8 bytes become U+FFFD. Delegates to prim.JSString (D1).
func utf16FromGo(s string) []uint16 {
	return prim.FromGo(s)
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

// utf16ToGo converts UTF-16 code units to UTF-8, replacing unpaired
// surrogates with U+FFFD. Delegates to prim.JSString (D1).
func utf16ToGo(units []uint16) string {
	return prim.JSString(units).ToGo()
}

func isSurrogatePair(hi, lo uint16) bool {
	return prim.IsSurrogatePair(hi, lo)
}

func isJSWhitespace(r rune) bool {
	return prim.IsWhitespace(r)
}

func trimJSWhitespace(s string) string {
	return prim.TrimJSWhitespace(s)
}

// stringToNumber implements the ECMAScript StringNumericLiteral grammar.
// Delegates to prim.StringToNumber.
func stringToNumber(units []uint16) float64 {
	return prim.StringToNumber(prim.JSString(units))
}

// NumberString converts a specialized numeric value to its JS string form.
func NumberString(f float64) Value {
	if f >= 0 && f < 10 && f == math.Trunc(f) {
		return DigitString(int(f))
	}
	return String(formatNumberJS(f))
}

// formatNumberJS formats a float64 using the JavaScript Number::toString
// notation rules. Delegates to prim.FormatNumber.
func formatNumberJS(f float64) string {
	return prim.FormatNumber(f)
}

// digitValue returns the numeric value of a hex digit byte, or -1.
func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

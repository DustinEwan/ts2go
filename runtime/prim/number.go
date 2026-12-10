package prim

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// StringToNumber implements the ECMAScript StringNumericLiteral grammar:
// the result of coercing a string to a number (Number(str), +str).
func StringToNumber(units []uint16) float64 {
	s := TrimJSWhitespace(JSString(units).ToGo())
	if s == "" {
		return 0
	}

	sign := ""
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = "-"
		}
		s = s[1:]
	}
	lower := strings.ToLower(s)
	if lower == "infinity" {
		if sign == "-" {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}

	if len(s) >= 2 && s[0] == '0' {
		switch s[1] {
		case 'x', 'X':
			if digits := s[2:]; digits != "" && allDigits(digits, 16) {
				return parsedIntegerWithSign(sign, digits, 16)
			}
			return math.NaN()
		case 'b', 'B':
			if digits := s[2:]; digits != "" && allDigits(digits, 2) {
				return parsedIntegerWithSign(sign, digits, 2)
			}
			return math.NaN()
		case 'o', 'O':
			if digits := s[2:]; digits != "" && allDigits(digits, 8) {
				return parsedIntegerWithSign(sign, digits, 8)
			}
			return math.NaN()
		}
	}

	if !isDecimalNumericLiteral(s) {
		return math.NaN()
	}
	n, err := strconv.ParseFloat(sign+s, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			if n == 0 {
				// Underflow keeps its sign (Number("-1e-4000") is -0).
				if sign == "-" {
					return math.Copysign(0, -1)
				}
				return 0
			}
			return n
		}
		return math.NaN()
	}
	return n
}

func parsedIntegerWithSign(sign, digits string, base int) float64 {
	var z big.Int
	if _, ok := z.SetString(digits, base); !ok {
		return math.NaN()
	}
	f, _ := z.Float64()
	if sign == "-" {
		return -f
	}
	return f
}

func allDigits(s string, base int) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		d := digitValue(s[i])
		if d < 0 || d >= base {
			return false
		}
	}
	return true
}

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

// isDecimalNumericLiteral checks the decimal part of the JS numeric string
// grammar. Go's ParseFloat is more permissive (underscores, hex floats, ...),
// so this validation is needed before calling it.
func isDecimalNumericLiteral(s string) bool {
	i := 0
	intDigits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		intDigits++
	}
	fracDigits := 0
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			fracDigits++
		}
	}
	if intDigits+fracDigits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expDigits := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			expDigits++
		}
		if expDigits == 0 {
			return false
		}
	}
	return i == len(s)
}

// FormatNumber formats f using the JavaScript Number::toString notation
// rules: shortest round-tripping digits, fixed notation for exponents in
// [-6, 21), exponential notation otherwise.
func FormatNumber(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == 0 {
		return "0"
	}

	s := strconv.FormatFloat(f, 'e', -1, 64)
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}
	ePos := strings.IndexByte(s, 'e')
	mantissa := s[:ePos]
	exp, err := strconv.Atoi(s[ePos+1:])
	if err != nil {
		return s
	}
	digits := strings.ReplaceAll(mantissa, ".", "")
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		digits = "0"
	}

	var out string
	switch {
	case exp >= -6 && exp < 21 && exp >= 0:
		if len(digits) <= exp+1 {
			out = digits + strings.Repeat("0", exp+1-len(digits))
		} else {
			out = digits[:exp+1] + "." + digits[exp+1:]
		}
	case exp >= -6 && exp < 21:
		out = "0." + strings.Repeat("0", -exp-1) + digits
	default:
		m := digits[:1]
		if len(digits) > 1 {
			m += "." + digits[1:]
		}
		sign := "+"
		e := exp
		if e < 0 {
			sign = "-"
			e = -e
		}
		out = m + "e" + sign + strconv.Itoa(e)
	}
	if neg {
		return "-" + out
	}
	return out
}

// DigitString returns the decimal representation of a small non-negative
// integer (the fast path used by number-to-string for 0..9).
func DigitString(i int) string { return strconv.Itoa(i) }

// ParseIntJS implements the JS Number.parseInt grammar: optional radix
// (2..36), optional sign, leading whitespace skipped, first invalid
// character terminates the scan.
func ParseIntJS(s string, radix int) float64 {
	s = TrimJSWhitespace(s)
	sign := 1.0
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	}
	if radix == 0 {
		radix = 10
		if strings.HasPrefix(strings.ToLower(s), "0x") {
			radix = 16
			s = s[2:]
		}
	}
	if radix < 2 || radix > 36 {
		return math.NaN()
	}
	end := 0
	for end < len(s) && digitValueRadix(s[end], radix) >= 0 {
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	// ParseFloat only handles decimal; use big.Int for arbitrary radix.
	z := new(big.Int)
	if _, ok := z.SetString(strings.ToLower(s[:end]), radix); !ok {
		return math.NaN()
	}
	out, _ := z.Float64()
	return sign * out
}

func digitValueRadix(c byte, radix int) int {
	d := digitValue(c)
	if d < 0 || d >= radix {
		return -1
	}
	return d
}

// ParseFloatJS implements the JS Number.parseFloat grammar: a prefix scan
// for a decimal float literal (no hex, no BigInt); NaN when no prefix is
// a valid literal.
func ParseFloatJS(s string) float64 {
	s = TrimJSWhitespace(s)
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	// Special literals.
	if matchPrefixIgnoreCase(s[i:], "infinity") {
		if i > 0 && s[0] == '-' {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	j := i
	intDigits := 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
		intDigits++
	}
	fracDigits := 0
	if j < len(s) && s[j] == '.' {
		j++
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			fracDigits++
		}
	}
	if intDigits+fracDigits == 0 {
		return math.NaN()
	}
	end := j
	if end < len(s) && (s[end] == 'e' || s[end] == 'E') {
		k := end + 1
		if k < len(s) && (s[k] == '+' || s[k] == '-') {
			k++
		}
		expDigits := 0
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
			expDigits++
		}
		if expDigits > 0 {
			end = k
		}
	}
	f, err := strconv.ParseFloat(s[:end], 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

func matchPrefixIgnoreCase(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return strings.EqualFold(s[:len(prefix)], prefix)
}

// SameValueZeroNumber implements SameValueZero for numbers: strict equality
// except that NaN equals NaN.
func SameValueZeroNumber(a, b float64) bool {
	if IsNaN(a) || IsNaN(b) {
		return IsNaN(a) && IsNaN(b)
	}
	return a == b
}

// SameValueNumber implements SameValue for numbers: like SameValueZero but
// +0 and -0 differ.
func SameValueNumber(a, b float64) bool {
	if IsNaN(a) || IsNaN(b) {
		return IsNaN(a) && IsNaN(b)
	}
	if a == 0 && b == 0 {
		return math.Signbit(a) == math.Signbit(b)
	}
	return a == b
}

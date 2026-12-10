package prim

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// JSONScanner is a Value-free JSON text scanner (D6 / c19). It produces UTF-16
// code units (strings) and float64 numbers (numbers) without referencing the
// runtime/tsgo value model, so the JSON parsing grammar lives in the internal
// kernel layer and runtime/tsgo only builds Values from it.
//
// Syntax errors are reported through OnSyntaxError, which the host backs with a
// throw (runtime/tsgo raises its SyntaxError). The scanner relies on
// OnSyntaxError not returning: once it is called, control never comes back, so
// the code after a Syntax call is unreachable (kept only to satisfy the compiler).
type JSONScanner struct {
	Src           string
	Pos           int
	OnSyntaxError func(what string, pos int)
}

// Syntax reports a JSON syntax error at the current position via the host
// callback (which throws). It never returns in practice.
func (s *JSONScanner) Syntax(what string) { s.OnSyntaxError(what, s.Pos) }

// WS skips JSON whitespace (space, tab, newline, carriage return).
func (s *JSONScanner) WS() {
	for s.Pos < len(s.Src) {
		switch s.Src[s.Pos] {
		case ' ', '\t', '\n', '\r':
			s.Pos++
		default:
			return
		}
	}
}

// Peek returns the byte at the current position, or 0 at EOF.
func (s *JSONScanner) Peek() byte {
	if s.Pos >= len(s.Src) {
		return 0
	}
	return s.Src[s.Pos]
}

// Expect consumes byte c or reports a syntax error.
func (s *JSONScanner) Expect(c byte) {
	if s.Peek() != c {
		s.Syntax("expected " + string(c))
	}
	s.Pos++
}

// Literal consumes the exact keyword word or reports a syntax error.
func (s *JSONScanner) Literal(word string) {
	if strings.HasPrefix(s.Src[s.Pos:], word) {
		s.Pos += len(word)
		return
	}
	s.Syntax("invalid literal")
}

// Hex4 consumes four hexadecimal digits and returns their value, or reports a
// syntax error on a short or invalid escape.
func (s *JSONScanner) Hex4() uint16 {
	if s.Pos+4 > len(s.Src) {
		s.Syntax("short unicode escape")
	}
	var value uint16
	for i := 0; i < 4; i++ {
		d := digitValue(s.Src[s.Pos+i])
		if d < 0 || d > 15 {
			s.Syntax("invalid unicode escape")
		}
		value = value*16 + uint16(d)
	}
	s.Pos += 4
	return value
}

// ScanString consumes a double-quoted JSON string and returns its UTF-16 code
// units. Escape sequences, surrogate-pair joining, and WTF-8 (lone surrogate)
// handling match JSON.parse exactly.
func (s *JSONScanner) ScanString() []uint16 {
	s.Expect('"')
	units := make([]uint16, 0, 16)
	for s.Pos < len(s.Src) {
		c := s.Src[s.Pos]
		switch {
		case c == '"':
			s.Pos++
			return units
		case c == '\\':
			s.Pos++
			if s.Pos >= len(s.Src) {
				s.Syntax("unterminated escape")
			}
			esc := s.Src[s.Pos]
			s.Pos++
			switch esc {
			case '"', '\\', '/':
				units = append(units, uint16(esc))
			case 'b':
				units = append(units, '\b')
			case 'f':
				units = append(units, '\f')
			case 'n':
				units = append(units, '\n')
			case 'r':
				units = append(units, '\r')
			case 't':
				units = append(units, '\t')
			case 'u':
				first := s.Hex4()
				if first >= 0xd800 && first <= 0xdbff && strings.HasPrefix(s.Src[s.Pos:], `\u`) {
					save := s.Pos
					s.Pos += 2
					second := s.Hex4()
					if second >= 0xdc00 && second <= 0xdfff {
						units = append(units, first, second)
					} else {
						s.Pos = save
						units = append(units, first)
					}
				} else {
					units = append(units, first)
				}
			default:
				s.Syntax("invalid escape")
			}
		case c < 0x20:
			s.Syntax("unescaped control character")
		default:
			if surrogate, size, ok := wtf8SurrogateAt(s.Src, s.Pos); ok {
				units = append(units, surrogate)
				s.Pos += size
				continue
			}
			r, size := utf8.DecodeRuneInString(s.Src[s.Pos:])
			if r == utf8.RuneError && size == 1 {
				units = append(units, uint16(utf8.RuneError))
				s.Pos++
				continue
			}
			if r <= 0xffff {
				units = append(units, uint16(r))
			} else {
				r -= 0x10000
				units = append(units, 0xd800+uint16(r>>10), 0xdc00+uint16(r&0x3ff))
			}
			s.Pos += size
		}
	}
	s.Syntax("unterminated string")
	return units
}

// ScanNumber consumes a JSON number and returns its float64 value. It applies
// no reviver delta and performs no NaN/Inf remapping; the host decides what an
// overflow (±Inf) means and whether to apply a numeric-reviver delta.
func (s *JSONScanner) ScanNumber() float64 {
	start := s.Pos
	if s.Peek() == '-' {
		s.Pos++
	}
	switch s.Peek() {
	case '0':
		s.Pos++
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		for s.Peek() >= '0' && s.Peek() <= '9' {
			s.Pos++
		}
	default:
		s.Syntax("invalid number")
	}
	if s.Peek() == '.' {
		s.Pos++
		if s.Peek() < '0' || s.Peek() > '9' {
			s.Syntax("invalid fraction")
		}
		for s.Peek() >= '0' && s.Peek() <= '9' {
			s.Pos++
		}
	}
	if s.Peek() == 'e' || s.Peek() == 'E' {
		s.Pos++
		if s.Peek() == '+' || s.Peek() == '-' {
			s.Pos++
		}
		if s.Peek() < '0' || s.Peek() > '9' {
			s.Syntax("invalid exponent")
		}
		for s.Peek() >= '0' && s.Peek() <= '9' {
			s.Pos++
		}
	}
	text := s.Src[start:s.Pos]
	n, err := strconv.ParseFloat(text, 64)
	if err != nil {
		ne, ok := err.(*strconv.NumError)
		if !ok || ne.Err != strconv.ErrRange {
			s.Syntax("invalid number")
		}
	}
	return n
}

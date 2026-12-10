// Package d1strings is the Phase 0 D1 micro-benchmark: it decides the
// string representation for the prim.JSString kernel.
//
// Option A (current runtime/tsgo representation): UTF-16 code units
// ([]uint16). Index access is O(1) and semantics are native, but every Go
// native (strings, strconv, file I/O) needs conversion at boundaries.
//
// Option B: UTF-8 Go string with validated ASCII fast path and conversion
// helpers. Go natives work directly; code-unit indexing needs decode scans.
//
// The benchmark exercises the operations prim.JSString must support:
// code-unit access (charCodeAt), length, substring, concat, equality,
// indexOf, and toUpperCase, over ASCII and non-ASCII corpora.
package d1strings

import (
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// ---- Option A: UTF-16 code units ----

type UTF16Str []uint16

func NewUTF16(s string) UTF16Str { return UTF16Str(utf16.Encode([]rune(s))) }

func (s UTF16Str) CodeUnitLen() int { return len(s) }
func (s UTF16Str) CharCodeAt(i int) uint16 {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}
func (s UTF16Str) Substring(a, b int) UTF16Str {
	if a > b {
		a, b = b, a
	}
	if a < 0 {
		a = 0
	}
	if b > len(s) {
		b = len(s)
	}
	out := make(UTF16Str, b-a)
	copy(out, s[a:b])
	return out
}
func (s UTF16Str) Concat(o UTF16Str) UTF16Str {
	out := make(UTF16Str, 0, len(s)+len(o))
	out = append(out, s...)
	out = append(out, o...)
	return out
}
func (s UTF16Str) Equals(o UTF16Str) bool {
	if len(s) != len(o) {
		return false
	}
	for i := range s {
		if s[i] != o[i] {
			return false
		}
	}
	return true
}
func (s UTF16Str) IndexOf(o UTF16Str) int {
	for i := 0; i+len(o) <= len(s); i++ {
		ok := true
		for j := range o {
			if s[i+j] != o[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
func (s UTF16Str) ToUpper() UTF16Str {
	// JS toUpperCase uses Unicode simple case mapping; mirror that by
	// decoding to runes and applying unicode.ToUpper per rune.
	runes := utf16.Decode(s)
	for i, r := range runes {
		runes[i] = unicode.ToUpper(r)
	}
	return UTF16Str(utf16.Encode(runes))
}
func (s UTF16Str) String() string { return string(utf16.Decode(s)) }

// ---- Option B: UTF-8 Go string + ASCII fast path ----

type UTF8Str string

func NewUTF8(s string) UTF8Str { return UTF8Str(s) }

// utf16Len caches nothing; computed by decoding. For ASCII it is len(s).
func (s UTF8Str) CodeUnitLen() int {
	if s.isASCII() {
		return len(s)
	}
	n := 0
	for _, r := range string(s) {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func (s UTF8Str) isASCII() bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// byteOffsetOfUnit maps a UTF-16 code-unit index to a byte offset.
func (s UTF8Str) byteOffsetOfUnit(unit int) int {
	if s.isASCII() {
		if unit > len(s) {
			return len(s)
		}
		return unit
	}
	off, n := 0, 0
	for i, r := range string(s) {
		sz := 1
		if r > 0xFFFF {
			sz = 2
		}
		if n+sz > unit {
			return off
		}
		n += sz
		off = i + utf8.RuneLen(r)
	}
	return len(s)
}

// scanUnit walks the string to code-unit index `unit`, returning the byte
// offset there, the rune (if any), and whether `unit` lands on the low half
// of a surrogate pair (in which case the rune spans the boundary).
func (s UTF8Str) scanUnit(unit int) (off int, r rune, lowHalf bool) {
	if s.isASCII() {
		if unit > len(s) {
			return len(s), 0, false
		}
		return unit, 0, false
	}
	str := string(s)
	off, n := 0, 0
	for i, rc := range str {
		sz := 1
		if rc > 0xFFFF {
			sz = 2
		}
		if n+sz > unit {
			// unit falls inside this rune; low half iff odd offset within it.
			return off + (unit-n)*utf8.RuneLen(rc)/sz, rc, (unit-n)%sz == 1
		}
		n += sz
		off = i + utf8.RuneLen(rc)
	}
	return len(str), 0, false
}

func (s UTF8Str) CharCodeAt(i int) uint16 {
	if s.isASCII() {
		if i < 0 || i >= len(s) {
			return 0
		}
		return uint16(s[i])
	}
	if i < 0 {
		return 0
	}
	off, r, lowHalf := s.scanUnit(i)
	if r == 0 {
		_ = off
		return 0
	}
	if r > 0xFFFF {
		hi, lo := utf16.EncodeRune(r)
		if lowHalf {
			return uint16(lo)
		}
		return uint16(hi)
	}
	return uint16(r)
}

func (s UTF8Str) Substring(a, b int) UTF8Str {
	if a > b {
		a, b = b, a
	}
	if a < 0 {
		a = 0
	}
	if b > s.CodeUnitLen() {
		b = s.CodeUnitLen()
	}
	return UTF8Str(string(s)[s.byteOffsetOfUnit(a):s.byteOffsetOfUnit(b)])
}

func (s UTF8Str) String() string { return string(s) }

func (s UTF8Str) Concat(o UTF8Str) UTF8Str {
	return UTF8Str(string(s) + string(o))
}

func (s UTF8Str) Equals(o UTF8Str) bool { return s == o }

func (s UTF8Str) IndexOf(o UTF8Str) int {
	i := strings.Index(string(s), string(o))
	if i < 0 {
		return -1
	}
	// Convert byte offset to code-unit offset.
	return UTF8Str(string(s)[:i]).CodeUnitLen()
}

func (s UTF8Str) ToUpper() UTF8Str {
	if s.isASCII() {
		return UTF8Str(strings.ToUpper(string(s)))
	}
	return UTF8Str(strings.ToUpper(string(s)))
}

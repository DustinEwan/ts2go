package prim_test

import (
	"math"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

// These tests exercise runtime/prim's Value-free JSONScanner directly (D6 / c19).
// The scanner is the JSON parsing grammar extracted from runtime/tsgo; the
// end-to-end Node equivalence is established by the runtime/tsgo parse tests,
// the golden fixtures, and examples/apis (JSON.parse) under the Node oracle.

func scanUnits(t *testing.T, input string) []uint16 {
	t.Helper()
	s := &prim.JSONScanner{Src: input, OnSyntaxError: func(what string, pos int) {
		t.Fatalf("ScanString(%s): unexpected syntax error %q at %d", input, what, pos)
	}}
	return s.ScanString()
}

func TestJSONScannerStringUnits(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []uint16
	}{
		{"empty", `""`, []uint16{}},
		{"ascii", `"abc"`, []uint16{'a', 'b', 'c'}},
		{"quote escape", `"a\"b"`, []uint16{'a', '"', 'b'}},
		{"backslash escape", `"a\\b"`, []uint16{'a', '\\', 'b'}},
		{"solidus escape", `"a\/b"`, []uint16{'a', '/', 'b'}},
		{"control escapes", `"a\bb\fb\nb\rb\tb"`, []uint16{'a', '\b', 'b', '\f', 'b', '\n', 'b', '\r', 'b', '\t', 'b'}},
		{"hex escape", `"\u0041\u0041b"`, []uint16{'A', 'A', 'b'}},
		{"surrogate pair", `"😀"`, []uint16{0xd83d, 0xde00}},
		{"lone high surrogate", `"\ud800"`, []uint16{0xd800}},
		{"lone low surrogate", `"\udc00"`, []uint16{0xdc00}},
		{"truncated pair keeps first", `"\ud83dA"`, []uint16{0xd83d, 'A'}},
		{"raw emoji utf8", `"😀"`, []uint16{0xd83d, 0xde00}},
		{"latin-1 supplement", `"eé"`, []uint16{'e', 0xe9}},
		{"cjk bmp", `"中"`, []uint16{0x4e2d}},
	}
	for _, c := range cases {
		got := scanUnits(t, c.input)
		if len(got) != len(c.want) {
			t.Errorf("%s: ScanString(%s) = %#v, want %#v", c.name, c.input, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: ScanString(%s) = %#v, want %#v", c.name, c.input, got, c.want)
				break
			}
		}
	}
}

func TestJSONScannerNumber(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  float64
	}{
		{"zero", "0", 0},
		{"negative zero", "-0", math.Copysign(0, -1)},
		{"integer", "42", 42},
		{"negative integer", "-17", -17},
		{"float", "-3.5", -3.5},
		{"exponent", "1e3", 1000},
		{"exponent plus", "1E+2", 100},
		{"exponent minus", "1.5e-2", 0.015},
		{"overflow positive", "1e999", math.Inf(1)},
		{"overflow negative", "-1e999", math.Inf(-1)},
		{"max finite", "1.7976931348623157e308", 1.7976931348623157e308},
	}
	for _, c := range cases {
		s := &prim.JSONScanner{Src: c.input, OnSyntaxError: func(what string, pos int) {
			t.Fatalf("ScanNumber(%s): unexpected syntax error %q at %d", c.input, what, pos)
		}}
		got := s.ScanNumber()
		if c.want == 0 {
			if math.Signbit(got) != math.Signbit(c.want) {
				t.Errorf("%s: ScanNumber(%s) signbit = %v, want %v", c.name, c.input, math.Signbit(got), math.Signbit(c.want))
			}
			continue
		}
		if got != c.want {
			t.Errorf("%s: ScanNumber(%s) = %v, want %v", c.name, c.input, got, c.want)
		}
	}
}

func catchScan(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

func TestJSONScannerSyntaxErrors(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		scan     func(s *prim.JSONScanner)
		wantWhat string
		wantPos  int
	}{
		{"unterminated string", `"unterminated`, func(s *prim.JSONScanner) { s.ScanString() }, "unterminated string", 13},
		{"invalid escape", `"\x"`, func(s *prim.JSONScanner) { s.ScanString() }, "invalid escape", 3},
		{"invalid unicode escape", `"\u12g4"`, func(s *prim.JSONScanner) { s.ScanString() }, "invalid unicode escape", 3},
		{"unescaped control char", "\"a\x01b\"", func(s *prim.JSONScanner) { s.ScanString() }, "unescaped control character", 2},
		{"invalid fraction", "1.", func(s *prim.JSONScanner) { s.ScanNumber() }, "invalid fraction", 2},
		{"invalid number eof", "-", func(s *prim.JSONScanner) { s.ScanNumber() }, "invalid number", 1},
		{"invalid exponent", "1e", func(s *prim.JSONScanner) { s.ScanNumber() }, "invalid exponent", 2},
		{"expected quote", "abc", func(s *prim.JSONScanner) { s.ScanString() }, "expected \"", 0},
		{"invalid literal", "tru", func(s *prim.JSONScanner) { s.Literal("true") }, "invalid literal", 0},
	}
	for _, c := range cases {
		var gotWhat string
		var gotPos int
		s := &prim.JSONScanner{Src: c.input, OnSyntaxError: func(what string, pos int) {
			gotWhat = what
			gotPos = pos
			prim.Throw("syntax-error") // stop the scan; mirrors the host throw contract
		}}
		r := catchScan(func() { c.scan(s) })
		if r == nil {
			t.Errorf("%s: Scan(%s) did not report a syntax error", c.name, c.input)
			continue
		}
		if gotWhat != c.wantWhat || gotPos != c.wantPos {
			t.Errorf("%s: Scan(%s) error = (%q, %d), want (%q, %d)", c.name, c.input, gotWhat, gotPos, c.wantWhat, c.wantPos)
		}
	}
}

func TestJSONScannerWSAndPeek(t *testing.T) {
	s := &prim.JSONScanner{Src: "  \t\n\r  x", OnSyntaxError: func(string, int) {}}
	s.WS()
	if s.Pos != 7 {
		t.Errorf("WS skipped to %d, want 7", s.Pos)
	}
	if s.Peek() != 'x' {
		t.Errorf("Peek = %q, want 'x'", s.Peek())
	}
	s.Pos = len(s.Src)
	if s.Peek() != 0 {
		t.Errorf("Peek at EOF = %q, want 0", s.Peek())
	}
}

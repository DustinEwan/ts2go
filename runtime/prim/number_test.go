package prim_test

import (
	"math"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

func num(t *testing.T, str string) float64 {
	t.Helper()
	return prim.StringToNumber(prim.FromGo(str))
}

func TestStringToNumberGrammar(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		nan  bool
	}{
		{"", 0, false},
		{"  42  ", 42, false},
		{"3.14", 3.14, false},
		{"-0", math.Copysign(0, -1), false},
		{"+7", 7, false},
		{"0x10", 16, false},
		{"0Xff", 255, false},
		{"0b101", 5, false},
		{"0o17", 15, false},
		{"-0x10", -16, false},
		{"Infinity", math.Inf(1), false},
		{"-Infinity", math.Inf(-1), false},
		{"  +Infinity  ", math.Inf(1), false},
		{"1e3", 1000, false},
		{"1E-3", 0.001, false},
		{".5", 0.5, false},
		{"5.", 5, false},
		{"NaN", math.NaN(), true},
		{"abc", math.NaN(), true},
		{"1abc", math.NaN(), true}, // grammar rejects trailing junk
		{"0x", math.NaN(), true},
		{"1e", math.NaN(), true},
		{"--1", math.NaN(), true},
		{"1.2.3", math.NaN(), true},
		{"0x1g", math.NaN(), true},
		{"1_000", math.NaN(), true}, // Go underscore hack must not leak
		{"0x1p3", math.NaN(), true}, // hex float must not leak
	}
	for _, tc := range cases {
		got := num(t, tc.in)
		if tc.nan {
			if !math.IsNaN(got) {
				t.Fatalf("StringToNumber(%q) = %v, want NaN", tc.in, got)
			}
			continue
		}
		if got != tc.want {
			t.Fatalf("StringToNumber(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// Sign of zero for negative zero and underflow.
	if v := num(t, "-0"); !math.Signbit(v) {
		t.Fatal("-0 should be negative zero")
	}
	if v := num(t, "-1e-4000"); !math.Signbit(v) || v != 0 {
		t.Fatal("underflow should keep sign")
	}
}

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{1, "1"},
		{-1, "-1"},
		{0.5, "0.5"},
		{100, "100"},
		{1e6, "1000000"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{0.000001, "0.000001"},
		{123.456, "123.456"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{3.14, "3.14"},
		{1e15, "1000000000000000"},
		{5e-324, "5e-324"},
	}
	for _, tc := range cases {
		if got := prim.FormatNumber(tc.in); got != tc.want {
			t.Fatalf("FormatNumber(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseIntJS(t *testing.T) {
	cases := []struct {
		in    string
		radix int
		want  float64
		nan   bool
	}{
		{"42", 0, 42, false},
		{"  42px", 0, 42, false},
		{"-42", 0, -42, false},
		{"+42", 0, 42, false},
		{"0x1f", 0, 31, false},
		{"0b101", 10, 5, false}, // radix 10: stops at '0'... actually "0" then stops at 'b' => 0
		{"101", 2, 5, false},
		{"zzz", 0, math.NaN(), true},
		{"", 0, math.NaN(), true},
		{"42", 1, math.NaN(), true},
		{"42", 37, math.NaN(), true},
	}
	for _, tc := range cases {
		got := prim.ParseIntJS(tc.in, tc.radix)
		if tc.nan {
			if !math.IsNaN(got) {
				t.Fatalf("ParseIntJS(%q,%d) = %v, want NaN", tc.in, tc.radix, got)
			}
			continue
		}
		want := tc.want
		if tc.in == "0b101" && tc.radix == 10 {
			want = 0 // "0" parses, 'b' terminates the scan
		}
		if got != want {
			t.Fatalf("ParseIntJS(%q,%d) = %v, want %v", tc.in, tc.radix, got, want)
		}
	}
}

func TestParseFloatJS(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		nan  bool
	}{
		{"3.14abc", 3.14, false},
		{"  -0.5rem", -0.5, false},
		{".5em", 0.5, false},
		{"5.", 5, false},
		{"1e3px", 1000, false},
		{"Infinity", math.Inf(1), false},
		{"-Infinity", math.Inf(-1), false},
		{"abc", math.NaN(), true},
		{"", math.NaN(), true},
		{"0x10", 0, false}, // parseFloat stops at 'x' after parsing "0"
		{".e5", math.NaN(), true},
	}
	for _, tc := range cases {
		got := prim.ParseFloatJS(tc.in)
		if tc.nan {
			if !math.IsNaN(got) {
				t.Fatalf("ParseFloatJS(%q) = %v, want NaN", tc.in, got)
			}
			continue
		}
		if got != tc.want {
			t.Fatalf("ParseFloatJS(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestNumberEquality(t *testing.T) {
	nan := math.NaN()
	zero := float64(0)
	negZero := math.Copysign(0, -1)
	if !prim.SameValueZeroNumber(nan, nan) {
		t.Fatal("SameValueZero: NaN equals NaN")
	}
	if prim.SameValueNumber(nan, nan) == false {
		t.Fatal("SameValue: NaN equals NaN")
	}
	if !prim.SameValueZeroNumber(zero, negZero) {
		t.Fatal("SameValueZero: +0 equals -0")
	}
	if prim.SameValueNumber(zero, negZero) {
		t.Fatal("SameValue: +0 differs from -0")
	}
	if !prim.SameValueZeroNumber(1, 1) || prim.SameValueZeroNumber(1, 2) {
		t.Fatal("SameValueZero numeric mismatch")
	}
}

func TestGenericEquality(t *testing.T) {
	if !prim.SameValue(float64(1), float64(1)) || prim.SameValue(float64(1), "1") {
		t.Fatal("SameValue mismatch")
	}
	if !prim.SameValue(nil, nil) || prim.SameValue(nil, float64(0)) {
		t.Fatal("SameValue nil mismatch")
	}
	if !prim.SameValueZero(math.NaN(), math.NaN()) {
		t.Fatal("SameValueZero any mismatch")
	}
	if !prim.SameValueZeroString(prim.FromGo("a"), prim.FromGo("a")) {
		t.Fatal("SameValueZeroString mismatch")
	}
}

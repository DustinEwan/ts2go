package tsgo

import (
	"testing"

	"github.com/DustinEwan/ts2go/internal/builtins"
)

// TestDispatchSurfaceMatchesBuiltinsTable pins the generated dispatch tables
// to the compiler authority: every string/array KindMethod entry in
// internal/builtins must resolve through the runtime dispatch, and names
// outside the table must not (string toString/valueOf are served by
// builtinMember's generic ToPrimitive switch, not by stringMethod).
func TestDispatchSurfaceMatchesBuiltinsTable(t *testing.T) {
	for _, e := range builtins.Entries() {
		if e.Kind != builtins.KindMethod {
			continue
		}
		for _, r := range e.Receivers {
			switch r {
			case builtins.ReceiverString:
				if _, ok := stringMethod([]uint16{'a'}, e.Member); !ok {
					t.Errorf("string member %q does not dispatch", e.Member)
				}
			case builtins.ReceiverArray:
				// The receiver is never touched by the lookup itself.
				if _, ok := arrayMethod(nil, e.Member); !ok {
					t.Errorf("array member %q does not dispatch", e.Member)
				}
			}
		}
	}
	for _, name := range []string{"toString", "valueOf", "nonexistent"} {
		if _, ok := stringMethod([]uint16{'a'}, name); ok {
			t.Errorf("string member %q must not be in the dispatch table", name)
		}
	}
}

// TestStringMemberResults pins the extracted string member implementations
// against the semantics the old inline dispatch cases provided (spot checks
// for the trickier members).
func TestStringMemberResults(t *testing.T) {
	s := String("hello")
	check := func(name string, got, want Value) {
		t.Helper()
		if !sameUnits(got.ToStringValue().UTF16(), want.ToStringValue().UTF16()) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	check("charAt(1)", stringMember_charAt(s.UTF16(), []Value{Number(1)}), String("e"))
	check("charAt(9)", stringMember_charAt(s.UTF16(), []Value{Number(9)}), String(""))
	check("substring(4,1)", stringMember_substring(s.UTF16(), []Value{Number(4), Number(1)}), String("ell"))
	check("indexOf(ll)", stringMember_indexOf(s.UTF16(), []Value{String("ll")}), Number(2))
	check("lastIndexOf(l)", stringMember_lastIndexOf(s.UTF16(), []Value{String("l")}), Number(3))

	if got := stringMember_charCodeAt(s.UTF16(), []Value{Number(0)}); got.ToNumber() != 104 {
		t.Errorf("charCodeAt(0) = %v", got)
	}
	if got := stringMember_split(s.UTF16(), []Value{String("")}); got.Array().length != 5 {
		t.Errorf("split('') should yield one element per code unit, got %v", got)
	}

	// Lone surrogate handling (the adversarial-corpus corner).
	lone := StringFromUTF16([]uint16{0xd83d, 0x61}) // lone high surrogate + 'a'
	if got := stringMember_charCodeAt(lone.UTF16(), []Value{Number(0)}); got.ToNumber() != 0xd83d {
		t.Errorf("lone surrogate charCodeAt = %v", got)
	}
	if got := stringMember_codePointAt(lone.UTF16(), []Value{Number(0)}); got.ToNumber() != 0xd83d {
		t.Errorf("lone surrogate codePointAt = %v", got)
	}
	// A real surrogate pair codePointAt consumes both units.
	pair := String("✨")
	if got := stringMember_codePointAt(pair.UTF16(), []Value{Number(0)}); got.ToNumber() != 0x2728 {
		t.Errorf("paired surrogate codePointAt = %v", got)
	}
}

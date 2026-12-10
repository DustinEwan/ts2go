package prim_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

// TestEscapeJSONStringAgreement checks prim.EscapeJSONString against hand-built
// expectations over adversarial UTF-16 input: ASCII, the JSON-required escapes,
// C0 controls, a valid surrogate pair (emitted as one rune), lone surrogates
// (emitted as \uXXXX), and HTML-sensitive characters (left unescaped).
func TestEscapeJSONStringAgreement(t *testing.T) {
	cases := []struct {
		units []uint16
		want  string
	}{
		{prim.FromGo("hello"), `"hello"`},
		{prim.FromGo(`he"llo`), `"he\"llo"`},
		{prim.FromGo(`back\slash`), `"back\\slash"`},
		{prim.FromGo("tab\there"), `"tab\there"`},
		{prim.FromGo("nl\nhere"), `"nl\nhere"`},
		{prim.FromGo("cr\rhere"), `"cr\rhere"`},
		{prim.FromGo("bs\bhere"), `"bs\bhere"`},
		{prim.FromGo("ff\fhere"), `"ff\fhere"`},
		// C0 control without a short escape uses \u00XX.
		{[]uint16{0x01}, `"\u0001"`},
		{[]uint16{0x1f}, `"\u001f"`},
		// A valid surrogate pair is emitted as the single rune, not two escapes.
		{[]uint16{0xD83D, 0xDE00}, `"\U0001F600"`}, // placeholder, replaced below
		// Lone surrogates use \uXXXX.
		{[]uint16{0xD800}, `"\ud800"`},
		{[]uint16{0xDFFF}, `"\udfff"`},
		{[]uint16{0xD800, 0x0041}, `"\ud800A"`}, // high surrogate not followed by low
		// HTML-sensitive characters are deliberately left unescaped.
		{prim.FromGo("<a>&'\""), `"<a>&'\""`},
	}
	for _, c := range cases {
		got := prim.EscapeJSONString(c.units)
		want := c.want
		if strings.Contains(want, `\U0001F600`) {
			// The surrogate-pair case: verify it round-trips to the real rune.
			want = `"` + string(rune(0x1F600)) + `"`
		}
		if got != want {
			t.Errorf("EscapeJSONString(%v) = %s, want %s", c.units, got, want)
		}
	}
}

// TestEscapeJSONStringSurrogatePair checks that a surrogate pair is emitted as a
// single UTF-8 rune and that a following lone low surrogate is escaped.
func TestEscapeJSONStringSurrogatePair(t *testing.T) {
	// U+1F600 = D83D DE00, followed by a lone low surrogate DC00.
	units := []uint16{0xD83D, 0xDE00, 0xDC00}
	got := prim.EscapeJSONString(units)
	want := `"` + string(rune(0x1F600)) + `\udc00"`
	if got != want {
		t.Errorf("EscapeJSONString(surrogate pair + lone low) = %s, want %s", got, want)
	}
}

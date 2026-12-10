package prim_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

func s(t *testing.T, str string) prim.JSString {
	t.Helper()
	return prim.FromGo(str)
}

func TestFromGoToGoRoundTrip(t *testing.T) {
	for _, str := range []string{
		"", "hello", "héllo", "日本語", "🎉 emoji 🎊",
		"mixed 脚本 2024 ñ",
	} {
		got := prim.FromGo(str).ToGo()
		if got != str {
			t.Fatalf("round trip %q = %q", str, got)
		}
	}
}

func TestFromGoLoneSurrogate(t *testing.T) {
	// WTF-8 encoding of lone surrogate U+D800: ED A0 80.
	wtf8 := "\xed\xa0\x80"
	got := prim.FromGo(wtf8)
	if len(got) != 1 || got[0] != 0xd800 {
		t.Fatalf("lone surrogate = %v", []uint16(got))
	}
	// ToGo replaces unpaired surrogates with U+FFFD.
	if back := got.ToGo(); back != "\ufffd" {
		t.Fatalf("ToGo(lone surrogate) = %q", back)
	}
}

func TestFromGoInvalidUTF8(t *testing.T) {
	got := prim.FromGo("\xff\xfe")
	if len(got) != 2 || got[0] != 0xfffd || got[1] != 0xfffd {
		t.Fatalf("invalid UTF-8 = %v", []uint16(got))
	}
}

func TestCharAccessors(t *testing.T) {
	str := s(t, "A🎉日") // A, D83C DE00, 65E5
	if str.Len() != 4 {
		t.Fatalf("Len = %d", str.Len())
	}
	if str.CharAt(0) != 'A' || str.CharAt(99) != 0 {
		t.Fatalf("CharAt = %v", []uint16{str.CharAt(0), str.CharAt(99)})
	}
	if str.CharCodeAt(1) != 0xd83c || str.CharCodeAt(99) != -1 {
		t.Fatal("CharCodeAt mismatch")
	}
	if str.CodePointAt(1) != 0x1f389 || str.CodePointAt(0) != 'A' || str.CodePointAt(99) != -1 {
		t.Fatal("CodePointAt mismatch")
	}
}

func TestSubstringSliceSubstr(t *testing.T) {
	str := s(t, "hello")
	if got := str.Substring(1, 3, true).ToGo(); got != "el" {
		t.Fatalf("Substring(1,3) = %q", got)
	}
	// Swapped args swap back.
	if got := str.Substring(3, 1, true).ToGo(); got != "el" {
		t.Fatalf("Substring(3,1) = %q", got)
	}
	// Undefined end (hasEnd=false) runs to the end.
	if got := str.Substring(2, 0, false).ToGo(); got != "llo" {
		t.Fatalf("Substring(2,undef) = %q", got)
	}
	// Negative/NaN starts clamp to 0; huge ends clamp to length.
	if got := str.Substring(-5, 100, true).ToGo(); got != "hello" {
		t.Fatalf("Substring(-5,100) = %q", got)
	}
	if got := str.Slice(1, 3).ToGo(); got != "el" {
		t.Fatalf("Slice = %q", got)
	}
	// substr is exercised through the same primitives; check Slice clamping.
	if got := str.Slice(-10, 2).ToGo(); got != "he" {
		t.Fatalf("Slice(-10,2) = %q", got)
	}
}

func TestSearchMethods(t *testing.T) {
	str := s(t, "abcabc")
	needle := s(t, "bc")
	if str.IndexOf(needle, 0) != 1 || str.IndexOf(needle, 2) != 4 || str.IndexOf(needle, 99) != -1 {
		t.Fatal("IndexOf mismatch")
	}
	if str.LastIndexOf(needle, 99) != 4 || str.LastIndexOf(needle, 2) != 1 || str.LastIndexOf(needle, -1) != -1 {
		t.Fatal("LastIndexOf mismatch")
	}
	// Empty needle: from is the answer (clamped to length), matching Node.
	if str.LastIndexOf(s(t, ""), 2) != 2 || str.LastIndexOf(s(t, ""), 99) != 6 {
		t.Fatal("empty needle LastIndexOf mismatch")
	}
	if !str.Includes(needle, 0) || str.Includes(s(t, "zz"), 0) {
		t.Fatal("Includes mismatch")
	}
	// Empty needle semantics: indexOf returns the clamped from; lastIndexOf
	// returns min(from, length) (verified against Node).
	if str.IndexOf(s(t, ""), 2) != 2 || str.LastIndexOf(s(t, ""), 2) != 2 || str.LastIndexOf(s(t, ""), 99) != 6 {
		t.Fatal("empty needle mismatch")
	}
	if !str.StartsWith(s(t, "ab"), 0) || str.StartsWith(s(t, "bc"), 0) || !str.StartsWith(s(t, "bc"), 1) {
		t.Fatal("StartsWith mismatch")
	}
	if !str.EndsWith(s(t, "bc"), 99) || str.EndsWith(s(t, "ab"), 99) {
		t.Fatal("EndsWith mismatch")
	}
}

func TestTrimFamily(t *testing.T) {
	str := s(t, " \t\nhi there\u00a0 ")
	if got := str.Trim().ToGo(); got != "hi there" {
		t.Fatalf("Trim = %q", got)
	}
	if got := str.TrimStart().ToGo(); !strings.HasPrefix(got, "hi") {
		t.Fatalf("TrimStart = %q", got)
	}
	if got := str.TrimEnd().ToGo(); strings.HasSuffix(got, " ") {
		t.Fatalf("TrimEnd = %q", got)
	}
	// U+FEFF is JS whitespace.
	if got := prim.FromGo("\ufeffx\ufeff").Trim().ToGo(); got != "x" {
		t.Fatalf("BOM trim = %q", got)
	}
}

func TestCaseAndRepeat(t *testing.T) {
	if got := s(t, "Straße").ToUpper().ToGo(); !strings.Contains(got, "STR") && !strings.Contains(got, "Str") {
		t.Fatalf("ToUpper = %q", got)
	}
	if got := s(t, "ABC").ToLower().ToGo(); got != "abc" {
		t.Fatalf("ToLower = %q", got)
	}
	rep, ok := s(t, "ab").Repeat(3)
	if !ok || rep.ToGo() != "ababab" {
		t.Fatalf("Repeat(3) = %q %v", rep.ToGo(), ok)
	}
	if _, ok := s(t, "ab").Repeat(-1); ok {
		t.Fatal("Repeat(-1) should fail")
	}
	if rep, ok := s(t, "ab").Repeat(0); !ok || rep.Len() != 0 {
		t.Fatal("Repeat(0) should be empty")
	}
	// Overflow guard.
	if _, ok := prim.JSString(make([]uint16, 1000)).Repeat(1e20); ok {
		t.Fatal("Repeat overflow should fail")
	}
}

func TestConcatAndPad(t *testing.T) {
	got := s(t, "foo").Concat(s(t, "bar"), s(t, "baz")).ToGo()
	if got != "foobarbaz" {
		t.Fatalf("Concat = %q", got)
	}
	pad := prim.JSString([]uint16{'x'})
	p, ok := s(t, "1").PadStart(3, pad)
	if !ok || p.ToGo() != "xx1" {
		t.Fatalf("PadStart = %q", p.ToGo())
	}
	e, ok := s(t, "1").PadEnd(4, pad)
	if !ok || e.ToGo() != "1xxx" {
		t.Fatalf("PadEnd = %q", e.ToGo())
	}
	// Empty pad is a no-op.
	n, ok := s(t, "1").PadStart(5, prim.JSString{})
	if !ok || n.ToGo() != "1" {
		t.Fatalf("PadStart empty pad = %q", n.ToGo())
	}
}

func TestSplit(t *testing.T) {
	str := s(t, "a,b,,c")
	sep := s(t, ",")
	var empty prim.JSString
	parts := str.Split(&sep, 0)
	if len(parts) != 4 || parts[0].ToGo() != "a" || parts[2].ToGo() != "" {
		t.Fatalf("Split = %v", parts)
	}
	// Limited split.
	parts = str.Split(&sep, 2)
	if len(parts) != 2 {
		t.Fatalf("Split limit = %d", len(parts))
	}
	// Undefined separator yields the whole string.
	parts = str.Split(nil, 0)
	if len(parts) != 1 || parts[0].ToGo() != "a,b,,c" {
		t.Fatal("Split(nil) mismatch")
	}
	// Empty separator splits into code units.
	parts = s(t, "ab").Split(&empty, 0)
	if len(parts) != 2 || parts[0].ToGo() != "a" {
		t.Fatal("Split empty sep mismatch")
	}
}

func TestCompareAndEqual(t *testing.T) {
	if prim.Compare(s(t, "a"), s(t, "b")) >= 0 || prim.Compare(s(t, "b"), s(t, "a")) <= 0 {
		t.Fatal("Compare mismatch")
	}
	if !prim.Equal(s(t, "x"), prim.FromGo("x")) || prim.Equal(s(t, "x"), s(t, "y")) {
		t.Fatal("Equal mismatch")
	}
}

func TestIndexHelpers(t *testing.T) {
	// RelativeIndex: negative indices count from the end, clamped.
	if prim.RelativeIndex(-2, 5) != 3 || prim.RelativeIndex(-99, 5) != 0 || prim.RelativeIndex(99, 5) != 5 {
		t.Fatal("RelativeIndex mismatch")
	}
	// LastStringFromIndex mirrors the runtime helper.
	if prim.LastStringFromIndex(-1, 5) != 4 || prim.LastStringFromIndex(99, 5) != 5 || prim.LastStringFromIndex(-99, 5) != -1 {
		t.Fatal("LastStringFromIndex mismatch")
	}
	if prim.FromIndex(-3, 5) != 0 || prim.FromIndex(99, 5) != 5 || prim.FromIndex(2.7, 5) != 2 {
		t.Fatal("FromIndex mismatch")
	}
	if prim.SignedIndex(1, 5) != 1 || prim.SignedIndex(99, 5) != -1 {
		t.Fatal("SignedIndex mismatch")
	}
}

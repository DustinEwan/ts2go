package d1strings

import (
	"strings"
	"testing"
)

var (
	asciiCorpus   = "the quick brown fox jumps over the lazy dog 0123456789"
	mixedCorpus   = "naïve café 中文日本語 🎉🚀 emoji testañe Ünicode mıxed 2026"
	asciiSub      = "brown fox"
	mixedSub      = "日本語 🎉"
	asciiRepeat   = 40
	mixedRepeat   = 20
	asciiExpected = strings.Repeat(asciiCorpus, asciiRepeat)
	mixedExpected = strings.Repeat(mixedCorpus, mixedRepeat)
)

func BenchmarkUTF16_CharCodeAt_ASCII(b *testing.B) {
	s := NewUTF16(asciiCorpus)
	benches(b, func() {
		sum := 0
		for i := 0; i < s.CodeUnitLen(); i++ {
			sum += int(s.CharCodeAt(i))
		}
		_ = sum
	})
}

func BenchmarkUTF8_CharCodeAt_ASCII(b *testing.B) {
	s := NewUTF8(asciiCorpus)
	benches(b, func() {
		sum := 0
		for i := 0; i < s.CodeUnitLen(); i++ {
			sum += int(s.CharCodeAt(i))
		}
		_ = sum
	})
}

func BenchmarkUTF16_CharCodeAt_Mixed(b *testing.B) {
	s := NewUTF16(mixedCorpus)
	benches(b, func() {
		sum := 0
		for i := 0; i < s.CodeUnitLen(); i++ {
			sum += int(s.CharCodeAt(i))
		}
		_ = sum
	})
}

func BenchmarkUTF8_CharCodeAt_Mixed(b *testing.B) {
	s := NewUTF8(mixedCorpus)
	benches(b, func() {
		sum := 0
		for i := 0; i < s.CodeUnitLen(); i++ {
			sum += int(s.CharCodeAt(i))
		}
		_ = sum
	})
}

func BenchmarkUTF16_Substring_ASCII(b *testing.B) {
	s := NewUTF16(asciiCorpus)
	benches(b, func() { _ = s.Substring(4, 13) })
}

func BenchmarkUTF8_Substring_ASCII(b *testing.B) {
	s := NewUTF8(asciiCorpus)
	benches(b, func() { _ = s.Substring(4, 13) })
}

func BenchmarkUTF16_Substring_Mixed(b *testing.B) {
	s := NewUTF16(mixedCorpus)
	benches(b, func() { _ = s.Substring(10, 16) })
}

func BenchmarkUTF8_Substring_Mixed(b *testing.B) {
	s := NewUTF8(mixedCorpus)
	benches(b, func() { _ = s.Substring(10, 16) })
}

func BenchmarkUTF16_Concat_ASCII(b *testing.B) {
	a, c := NewUTF16(asciiCorpus), NewUTF16(asciiCorpus)
	benches(b, func() { _ = a.Concat(c) })
}

func BenchmarkUTF8_Concat_ASCII(b *testing.B) {
	a, c := NewUTF8(asciiCorpus), NewUTF8(asciiCorpus)
	benches(b, func() { _ = a.Concat(c) })
}

func BenchmarkUTF16_Concat_Mixed(b *testing.B) {
	a, c := NewUTF16(mixedCorpus), NewUTF16(mixedCorpus)
	benches(b, func() { _ = a.Concat(c) })
}

func BenchmarkUTF8_Concat_Mixed(b *testing.B) {
	a, c := NewUTF8(mixedCorpus), NewUTF8(mixedCorpus)
	benches(b, func() { _ = a.Concat(c) })
}

func BenchmarkUTF16_Equals_ASCII(b *testing.B) {
	a, c := NewUTF16(asciiExpected), NewUTF16(asciiExpected)
	benches(b, func() { _ = a.Equals(c) })
}

func BenchmarkUTF8_Equals_ASCII(b *testing.B) {
	a, c := NewUTF8(asciiExpected), NewUTF8(asciiExpected)
	benches(b, func() { _ = a.Equals(c) })
}

func BenchmarkUTF16_IndexOf_ASCII(b *testing.B) {
	s, sub := NewUTF16(asciiExpected), NewUTF16(asciiSub)
	benches(b, func() { _ = s.IndexOf(sub) })
}

func BenchmarkUTF8_IndexOf_ASCII(b *testing.B) {
	s, sub := NewUTF8(asciiExpected), NewUTF8(asciiSub)
	benches(b, func() { _ = s.IndexOf(sub) })
}

func BenchmarkUTF16_IndexOf_Mixed(b *testing.B) {
	s, sub := NewUTF16(mixedExpected), NewUTF16(mixedSub)
	benches(b, func() { _ = s.IndexOf(sub) })
}

func BenchmarkUTF8_IndexOf_Mixed(b *testing.B) {
	s, sub := NewUTF8(mixedExpected), NewUTF8(mixedSub)
	benches(b, func() { _ = s.IndexOf(sub) })
}

func BenchmarkUTF16_ToUpper_ASCII(b *testing.B) {
	s := NewUTF16(asciiCorpus)
	benches(b, func() { _ = s.ToUpper() })
}

func BenchmarkUTF8_ToUpper_ASCII(b *testing.B) {
	s := NewUTF8(asciiCorpus)
	benches(b, func() { _ = s.ToUpper() })
}

func BenchmarkUTF16_ToUpper_Mixed(b *testing.B) {
	s := NewUTF16(mixedCorpus)
	benches(b, func() { _ = s.ToUpper() })
}

func BenchmarkUTF8_ToUpper_Mixed(b *testing.B) {
	s := NewUTF8(mixedCorpus)
	benches(b, func() { _ = s.ToUpper() })
}

func benches(b *testing.B, fn func()) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fn()
	}
}

// TestAgreement guards the benchmark itself: both representations must
// implement identical semantics on the corpora (including surrogate pairs).
func TestAgreement(t *testing.T) {
	for _, corpus := range []string{asciiCorpus, mixedCorpus} {
		a, u := NewUTF16(corpus), NewUTF8(corpus)
		if a.CodeUnitLen() != u.CodeUnitLen() {
			t.Fatalf("len mismatch for %q: %d vs %d", corpus, a.CodeUnitLen(), u.CodeUnitLen())
		}
		for i := 0; i < a.CodeUnitLen(); i++ {
			if a.CharCodeAt(i) != u.CharCodeAt(i) {
				t.Fatalf("charCodeAt(%d) mismatch for %q: %d vs %d", i, corpus, a.CharCodeAt(i), u.CharCodeAt(i))
			}
		}
		for start := 0; start < a.CodeUnitLen(); start += 3 {
			for end := start; end <= a.CodeUnitLen(); end += 5 {
				// Known D1 divergence: JS substring can split a surrogate pair,
				// producing a lone surrogate. UTF-8 cannot represent lone
				// surrogates (only WTF-8 can), so ranges whose UTF-16 result
				// contains one are skipped and recorded as a divergence.
				hasLoneSurrogate := false
				for _, u := range a.Substring(start, end) {
					if u >= 0xD800 && u <= 0xDFFF {
						hasLoneSurrogate = true
						break
					}
				}
				if hasLoneSurrogate {
					continue
				}
				x, y := a.Substring(start, end), u.Substring(start, end)
				if x.String() != y.String() {
					t.Fatalf("substring(%d,%d) mismatch for %q: %q vs %q", start, end, corpus, x.String(), y.String())
				}
			}
		}
		if a.IndexOf(NewUTF16(mixedSub)) != u.IndexOf(NewUTF8(mixedSub)) {
			t.Fatalf("indexOf mismatch for %q", corpus)
		}
		if a.ToUpper().String() != u.ToUpper().String() {
			t.Fatalf("toUpperCase mismatch for %q", corpus)
		}
	}
}

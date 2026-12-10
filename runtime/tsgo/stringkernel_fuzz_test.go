package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// FuzzStringKernelDifferential fuzzes the static string kernels against dynamic
// tsgo.CallMethod dispatch over arbitrary receivers and indices. Agreement with
// the dynamic ABI is what makes the P3 lowering semantics-preserving.
//
// Go's fuzzer supplies valid UTF-8 (no lone surrogates); lone-surrogate,
// emoji, and mixed-script coverage lives in stringkernel_agreement_test.go.
// Case-mapping (StringToUpper/StringToLower) and lastIndexOf are excluded: the
// prim kernels deliberately follow the JS spec there (full Unicode case folds,
// negative-from semantics) where the legacy dynamic path diverges — see the
// agreement test header for details.
func FuzzStringKernelDifferential(f *testing.F) {
	seeds := []string{
		"", "a", "hello", "a\U0001F4A1b", "naïve café",
		"ﬁ", "STRASSE", "Ελληνικά", "日本語", "0123456789", "banana", "aaa",
	}
	for _, s := range seeds {
		for _, i := range []int{-3, -1, 0, 1, 2, 5} {
			f.Add(s, i)
		}
	}
	f.Fuzz(func(t *testing.T, s string, idx int) {
		recv := tsgo.String(s)
		n := tsgo.Number(float64(idx))
		needle := tsgo.String("a")
		check := func(name string, kernel, dynamic tsgo.Value) {
			t.Helper()
			if kernel.GoString() != dynamic.GoString() {
				t.Fatalf("%s(%q, %d): kernel=%s dynamic=%s", name, s, idx, kernel.GoString(), dynamic.GoString())
			}
		}
		check("at", tsgo.StringAt(recv, n), tsgo.CallMethod(recv, "at", n))
		check("charAt", tsgo.StringCharAt(recv, n), tsgo.CallMethod(recv, "charAt", n))
		check("codePointAt", tsgo.StringCodePointAt(recv, n), tsgo.CallMethod(recv, "codePointAt", n))
		check("slice", tsgo.StringSlice(recv, n), tsgo.CallMethod(recv, "slice", n))
		check("substring", tsgo.StringSubstring(recv, n), tsgo.CallMethod(recv, "substring", n))
		check("substr", tsgo.StringSubstr(recv, n), tsgo.CallMethod(recv, "substr", n))
		check("indexOf", tsgo.StringIndexOf(recv, needle, n), tsgo.CallMethod(recv, "indexOf", needle, n))
		check("includes", tsgo.StringIncludes(recv, needle, n), tsgo.CallMethod(recv, "includes", needle, n))
		check("startsWith", tsgo.StringStartsWith(recv, needle, n), tsgo.CallMethod(recv, "startsWith", needle, n))
		check("endsWith", tsgo.StringEndsWith(recv, needle, n), tsgo.CallMethod(recv, "endsWith", needle, n))
	})
}

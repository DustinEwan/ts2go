package tsgo_test

import (
	"math"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/difftest"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// checkStringAgreement verifies that a static-string kernel produces exactly
// the same result as the dynamic tsgo.CallMethod dispatch for the same
// receiver and arguments. The kernels are the P3 lowering targets; agreement
// with the dynamic ABI is what makes the lowering semantics-preserving.
//
// NOTE: case-mapping kernels (StringToUpper/StringToLower) intentionally use
// runtime/prim's full case mappings (ﬁ -> FI, ß -> SS), which is what
// JavaScript specifies; they are therefore excluded from strict agreement with
// the legacy dynamic dispatch and are instead validated against the Node
// oracle in the differential suite. StringLastIndexOf is likewise excluded:
// the kernel uses prim's oracle-verified negative-from semantics, which the
// legacy dynamic dispatch does not implement.
func checkStringAgreement(t *testing.T, kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value, method string, recv tsgo.Value, args ...tsgo.Value) {
	t.Helper()
	difftest.CheckOne(t, method, kernel, difftest.Legacy(method), recv, args...)
}

// agreementReceivers builds adversarial KindString receivers via the shared
// difftest corpus.
func agreementReceivers() []tsgo.Value {
	return difftest.StringReceivers()
}

func TestStringKernelAgreementAt(t *testing.T) {
	for _, recv := range agreementReceivers() {
		for _, i := range []float64{-3, -1, 0, 1, 2, 5, 100} {
			checkStringAgreement(t, tsgo.StringAt, "at", recv, tsgo.Number(i))
		}
	}
}

func TestStringKernelAgreementCharAccess(t *testing.T) {
	for _, recv := range agreementReceivers() {
		for _, i := range []float64{-1, 0, 1, 3, 100} {
			checkStringAgreement(t, tsgo.StringCharAt, "charAt", recv, tsgo.Number(i))
			checkStringAgreement(t, tsgo.StringCodePointAt, "codePointAt", recv, tsgo.Number(i))
		}
	}
}

func TestStringKernelAgreementSlice(t *testing.T) {
	for _, recv := range agreementReceivers() {
		for _, a := range []tsgo.Value{tsgo.Undefined, tsgo.Number(-2), tsgo.Number(0), tsgo.Number(2), tsgo.Number(100)} {
			checkStringAgreement(t, tsgo.StringSlice, "slice", recv, a)
			checkStringAgreement(t, tsgo.StringSlice, "slice", recv, a, tsgo.Number(1))
			checkStringAgreement(t, tsgo.StringSubstring, "substring", recv, a)
			checkStringAgreement(t, tsgo.StringSubstring, "substring", recv, a, tsgo.Number(3))
			checkStringAgreement(t, tsgo.StringSubstr, "substr", recv, a)
			checkStringAgreement(t, tsgo.StringSubstr, "substr", recv, a, tsgo.Number(2))
		}
	}
}

func TestStringKernelAgreementSearch(t *testing.T) {
	needles := []string{"a", "na", "\U0001F4A1", "", "x", "日本"}
	for _, recv := range agreementReceivers() {
		for _, nd := range needles {
			needle := tsgo.String(nd)
			for _, from := range []tsgo.Value{tsgo.Undefined, tsgo.Number(-1), tsgo.Number(0), tsgo.Number(2), tsgo.Number(100)} {
				checkStringAgreement(t, tsgo.StringIndexOf, "indexOf", recv, needle, from)
				checkStringAgreement(t, tsgo.StringIncludes, "includes", recv, needle, from)
				checkStringAgreement(t, tsgo.StringStartsWith, "startsWith", recv, needle, from)
				checkStringAgreement(t, tsgo.StringEndsWith, "endsWith", recv, needle, from)
			}
		}
	}
}

func TestStringKernelAgreementTrimRepeatPad(t *testing.T) {
	for _, recv := range agreementReceivers() {
		checkStringAgreement(t, tsgo.StringTrim, "trim", recv)
		checkStringAgreement(t, tsgo.StringTrimStart, "trimStart", recv)
		checkStringAgreement(t, tsgo.StringTrimEnd, "trimEnd", recv)
		for _, n := range []float64{0, 1, 3, 10} {
			checkStringAgreement(t, tsgo.StringRepeat, "repeat", recv, tsgo.Number(n))
		}
		checkStringAgreement(t, tsgo.StringConcat, "concat", recv, tsgo.String("x"), tsgo.Number(1))
		for _, target := range []float64{0, 5, 20} {
			checkStringAgreement(t, tsgo.StringPadEnd, "padEnd", recv, tsgo.Number(target), tsgo.String("."))
			checkStringAgreement(t, tsgo.StringPadEnd, "padEnd", recv, tsgo.Number(target))
		}
	}
}

func TestStringKernelAgreementSplitLocale(t *testing.T) {
	for _, recv := range agreementReceivers() {
		for _, sep := range []tsgo.Value{tsgo.Undefined, tsgo.String(""), tsgo.String("a"), tsgo.String("\U0001F4A1")} {
			checkStringAgreement(t, tsgo.StringSplit, "split", recv, sep)
		}
		checkStringAgreement(t, tsgo.StringLocaleCompare, "localeCompare", recv, tsgo.String("a"))
	}
}

// TestStringKernelAgreementErrorPaths pins the C3 genuine-gap classification
// for the repeat/padEnd error paths: the kernels raise the dynamic dispatch's
// exact RangeError payloads in kernel (no CallMethod retry), so the thrown
// payloads must match. Overflow uses the shared ceiling (prim.MaxStringLength
// == maxJSStringLength) so both sides trip at the same boundary.
func TestStringKernelAgreementErrorPaths(t *testing.T) {
	recv := tsgo.String("ab") // len 2; overflow boundary at (1<<29-24)/2
	for _, n := range []float64{-1, math.Inf(1)} {
		difftest.CheckThrowAgreement(t, "repeat", tsgo.StringRepeat, difftest.Legacy("repeat"), recv, tsgo.Number(n))
	}
	// 3e8 >= (1<<29-24)/2 -> overflow on both sides.
	difftest.CheckThrowAgreement(t, "repeat", tsgo.StringRepeat, difftest.Legacy("repeat"), recv, tsgo.Number(3e8))
	// 1e9 clamps to the ceiling via toLength, then trips the >= ceiling check.
	difftest.CheckThrowAgreement(t, "padEnd", tsgo.StringPadEnd, difftest.Legacy("padEnd"), recv, tsgo.Number(1e9))
}

// TestStringKernelFailClosedOnNonString pins the C3 classification: the emitter
// only emits string kernel calls at sites where the shape pass proved the
// receiver family, so a non-string receiver is a compiler invariant violation.
// The kernel fails closed with an invariant panic instead of silently retrying
// the dynamic CallMethod ABI.
func TestStringKernelFailClosedOnNonString(t *testing.T) {
	nonStrings := []tsgo.Value{
		tsgo.Number(42),
		tsgo.Undefined,
		tsgo.Bool(true),
		tsgo.NewArray(tsgo.Number(1)),
	}
	cases := []struct {
		kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value
		name   string
		args   []tsgo.Value
	}{
		{tsgo.StringAt, "StringAt", []tsgo.Value{tsgo.Number(0)}},
		{tsgo.StringSlice, "StringSlice", []tsgo.Value{tsgo.Number(0), tsgo.Number(1)}},
		{tsgo.StringIndexOf, "StringIndexOf", []tsgo.Value{tsgo.String("a")}},
		{tsgo.StringIncludes, "StringIncludes", []tsgo.Value{tsgo.String("a")}},
	}
	for _, recv := range nonStrings {
		for _, c := range cases {
			func() {
				defer func() {
					r := recover()
					if r == nil {
						t.Errorf("%s on %s: expected invariant panic, got none", c.name, recv.GoString())
						return
					}
					msg, ok := r.(string)
					if !ok || !strings.Contains(msg, "invariant violated") {
						t.Errorf("%s on %s: unexpected panic value %v", c.name, recv.GoString(), r)
					}
				}()
				c.kernel(recv, c.args...)
			}()
		}
	}
}

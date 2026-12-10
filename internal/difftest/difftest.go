// Package difftest is the reusable differential harness for ts2go runtime
// lowering targets (Phase B of the migration-enabler plan): a candidate
// implementation is compared against its legacy reference over a shared
// adversarial corpus, so new kernels, static lowering, and profiles can be
// validated as semantics-preserving before any contract change.
//
// The harness compares by GoString rendering, which normalizes Value shapes
// (including holes-as-undefined, NaN, and -0) the same way the runtime's
// own contract tests do.
package difftest

import (
	"fmt"
	"math"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// Fn is one implementation of a method-shaped operation: a receiver plus
// zero or more arguments, matching the tsgo kernel signature.
type Fn func(tsgo.Value, ...tsgo.Value) tsgo.Value

// Op pairs a candidate implementation with its legacy reference. Legacy is
// normally Legacy(method) — the dynamic tsgo.CallMethod dispatch — but any
// reference implementation can be supplied (e.g. an older kernel version).
type Op struct {
	Name      string
	Candidate Fn
	Legacy    Fn
	// ArgSets are the argument tuples exercised against every receiver.
	ArgSets [][]tsgo.Value
}

// Legacy returns the dynamic dispatch reference for a method name.
func Legacy(method string) Fn {
	return func(recv tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.CallMethod(recv, method, args...)
	}
}

// CheckAgreement runs every op over the cross product of receivers and the
// op's argument sets, reporting any candidate/legacy divergence.
func CheckAgreement(t testing.TB, label string, receivers []tsgo.Value, ops []Op) {
	t.Helper()
	for _, op := range ops {
		for _, recv := range receivers {
			for _, args := range op.ArgSets {
				CheckOne(t, op.Name, op.Candidate, op.Legacy, recv, args...)
			}
		}
	}
}

// CheckOne compares one candidate/legacy invocation pair.
func CheckOne(t testing.TB, name string, candidate, legacy Fn, recv tsgo.Value, args ...tsgo.Value) {
	t.Helper()
	got := candidate(recv, args...).GoString()
	want := legacy(recv, args...).GoString()
	if got != want {
		t.Errorf("%s on %s: candidate=%s legacy=%s", name, recv.GoString(), got, want)
	}
}

// CheckThrowAgreement compares one candidate/legacy invocation pair where a
// thrown outcome is a valid result: both sides must agree on either the
// returned value or the thrown payload (C3 kernel classification: kernels
// raise the dynamic dispatch's exact error payloads in kernel rather than
// retrying the dynamic ABI, so the thrown payloads must match).
func CheckThrowAgreement(t testing.TB, name string, candidate, legacy Fn, recv tsgo.Value, args ...tsgo.Value) {
	t.Helper()
	got := captureOutcome(candidate, recv, args...)
	want := captureOutcome(legacy, recv, args...)
	if got != want {
		t.Errorf("%s on %s: candidate=%s legacy=%s", name, recv.GoString(), got, want)
	}
}

// captureOutcome renders one invocation's outcome: the GoString of the return
// value, or "throw:<payload>" when the call throws a JavaScript value, or
// "panic:<v>" for any other panic (which must never happen in agreement).
func captureOutcome(fn Fn, recv tsgo.Value, args ...tsgo.Value) (out string) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if v, ok := tsgo.RecoverThrown(r); ok {
			out = "throw:" + v.GoString()
			return
		}
		out = fmt.Sprintf("panic:%v", r)
	}()
	return fn(recv, args...).GoString()
}

// ArrayReceivers is the shared adversarial KindArray corpus: empty, dense
// numeric, negative numbers, holes (via new Array(n)), NaN (exercising
// SameValueZero in includes vs strict equality in indexOf), mixed types, and
// repeated elements (for lastIndexOf).
func ArrayReceivers() []tsgo.Value {
	return []tsgo.Value{
		tsgo.NewArray(),
		tsgo.NewArray(tsgo.Number(1), tsgo.Number(2), tsgo.Number(3)),
		tsgo.NewArray(tsgo.Number(-1), tsgo.Number(0), tsgo.Number(1)),
		tsgo.NewArray(tsgo.Number(5), tsgo.Number(5), tsgo.Number(5)),
		tsgo.NewArrayFromLength(tsgo.Number(4)), // [ <4 holes> ]
		tsgo.NewArray(tsgo.Number(1), tsgo.Undefined, tsgo.Number(3)),
		tsgo.NewArray(tsgo.Number(math.NaN()), tsgo.Number(1), tsgo.Number(math.NaN())),
		tsgo.NewArray(tsgo.String("a"), tsgo.Number(1), tsgo.Bool(true), tsgo.Undefined),
		tsgo.NewArray(tsgo.Number(1), tsgo.Number(2), tsgo.Number(1), tsgo.Number(2), tsgo.Number(1)),
	}
}

// StringReceivers is the shared adversarial KindString corpus: ASCII, emoji
// (surrogate pairs), lone surrogates (constructed from raw UTF-16 units since
// Go string literals cannot encode them), mixed scripts, ligatures, and the
// empty string.
func StringReceivers() []tsgo.Value {
	return []tsgo.Value{
		tsgo.String(""),
		tsgo.String("a"),
		tsgo.String("hello"),
		tsgo.String("\U0001F4A1"),                           // U+1F4A1 light bulb (surrogate pair)
		tsgo.String("a\U0001F4A1b"),                         // mixed ASCII + surrogate pair
		tsgo.StringFromUTF16([]uint16{0xD800}),              // lone high surrogate
		tsgo.StringFromUTF16([]uint16{0xDC00}),              // lone low surrogate
		tsgo.StringFromUTF16([]uint16{0xD800, 'x', 0xDC00}), // lone surrogates around ASCII
		tsgo.String("naïve café"),                           // mixed scripts / accented
		tsgo.String("ﬁ"),                                    // Latin small ligature FI
		tsgo.String("STRASSE ß"),                            // sharp s
		tsgo.String("Ελληνικά text"),                        // Greek
		tsgo.String("日本語のテキスト"),                             // Japanese
		tsgo.String("0123456789"),
		tsgo.String("aaa"),
		tsgo.String("banana"),
	}
}

package tsgo_test

import (
	"math"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/difftest"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// checkArrayAgreement verifies that a static-array kernel produces exactly the
// same result as the dynamic tsgo.CallMethod dispatch (through arrayMethod) for
// the same receiver and arguments. The kernels are the P4 lowering targets; the
// differential check itself lives in the reusable internal/difftest harness.
func checkArrayAgreement(t *testing.T, kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value, method string, recv tsgo.Value, args ...tsgo.Value) {
	t.Helper()
	difftest.CheckOne(t, method, kernel, difftest.Legacy(method), recv, args...)
}

// arrayAgreementReceivers builds adversarial KindArray receivers via the shared
// difftest corpus.
func arrayAgreementReceivers() []tsgo.Value {
	return difftest.ArrayReceivers()
}

func TestArrayKernelAgreementAt(t *testing.T) {
	for _, recv := range arrayAgreementReceivers() {
		for _, i := range []float64{-5, -3, -1, 0, 1, 2, 3, 4, 100} {
			checkArrayAgreement(t, tsgo.ArrayAt, "at", recv, tsgo.Number(i))
		}
	}
}

func TestArrayKernelAgreementSlice(t *testing.T) {
	for _, recv := range arrayAgreementReceivers() {
		for _, start := range []float64{math.NaN(), -3, -1, 0, 1, 2, 10} {
			for _, end := range []float64{math.NaN(), -2, 0, 1, 3, 100} {
				checkArrayAgreement(t, tsgo.ArraySlice, "slice", recv, tsgo.Number(start), tsgo.Number(end))
			}
		}
		// slice with only a start argument, and with no arguments.
		checkArrayAgreement(t, tsgo.ArraySlice, "slice", recv, tsgo.Number(1))
		checkArrayAgreement(t, tsgo.ArraySlice, "slice", recv)
	}
}

func TestArrayKernelAgreementIndexOf(t *testing.T) {
	needles := []tsgo.Value{tsgo.Number(1), tsgo.Number(2), tsgo.Number(5), tsgo.Number(math.NaN()), tsgo.String("a"), tsgo.Undefined}
	for _, recv := range arrayAgreementReceivers() {
		for _, needle := range needles {
			for _, from := range []float64{math.NaN(), -2, 0, 1, 2, 10} {
				checkArrayAgreement(t, tsgo.ArrayIndexOf, "indexOf", recv, needle, tsgo.Number(from))
				checkArrayAgreement(t, tsgo.ArrayLastIndexOf, "lastIndexOf", recv, needle, tsgo.Number(from))
			}
			// fromIndex omitted (undefined).
			checkArrayAgreement(t, tsgo.ArrayIndexOf, "indexOf", recv, needle)
			checkArrayAgreement(t, tsgo.ArrayLastIndexOf, "lastIndexOf", recv, needle)
		}
	}
}

func TestArrayKernelAgreementIncludes(t *testing.T) {
	needles := []tsgo.Value{tsgo.Number(1), tsgo.Number(2), tsgo.Number(5), tsgo.Number(math.NaN()), tsgo.String("a"), tsgo.Undefined}
	for _, recv := range arrayAgreementReceivers() {
		for _, needle := range needles {
			for _, from := range []float64{math.NaN(), -2, 0, 1, 10} {
				checkArrayAgreement(t, tsgo.ArrayIncludes, "includes", recv, needle, tsgo.Number(from))
			}
			checkArrayAgreement(t, tsgo.ArrayIncludes, "includes", recv, needle)
		}
	}
}

// TestArrayKernelAgreementMap checks the map kernel against dynamic dispatch.
// The callback doubles each element; agreement of the produced array (holes
// preserved, length snapshotted) is the invariant.
func TestArrayKernelAgreementMap(t *testing.T) {
	cb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(tsgo.Num(tsgo.Arg(args, 0)) * 2)
	})
	for _, recv := range arrayAgreementReceivers() {
		checkArrayAgreement(t, tsgo.ArrayMap, "map", recv, cb)
	}
}

// TestArrayKernelAgreementFilter checks the filter kernel against dynamic
// dispatch. The callback keeps positive elements; agreement of the produced
// array (holes skipped, order preserved) is the invariant.
func TestArrayKernelAgreementFilter(t *testing.T) {
	cb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Bool(tsgo.Num(tsgo.Arg(args, 0)) > 0)
	})
	for _, recv := range arrayAgreementReceivers() {
		checkArrayAgreement(t, tsgo.ArrayFilter, "filter", recv, cb)
	}
}

// TestArrayKernelAgreementForEach checks the forEach kernel against dynamic
// dispatch by recording every (index, element) the callback receives through a
// shared sink. forEach itself returns undefined, so the observable contract is
// the sequence of callback invocations: length snapshot, holes skipped, and
// (element, index, self) ordering must match the dynamic path exactly.
func TestArrayKernelAgreementForEach(t *testing.T) {
	for _, recv := range arrayAgreementReceivers() {
		var kernelLog, dynamicLog []string
		kernelCb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
			kernelLog = append(kernelLog, tsgo.Number(tsgo.Num(tsgo.Arg(args, 1))).GoString()+":"+tsgo.Arg(args, 0).GoString())
			return tsgo.Undefined
		})
		dynamicCb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
			dynamicLog = append(dynamicLog, tsgo.Number(tsgo.Num(tsgo.Arg(args, 1))).GoString()+":"+tsgo.Arg(args, 0).GoString())
			return tsgo.Undefined
		})
		tsgo.ArrayForEach(recv, kernelCb)
		tsgo.CallMethod(recv, "forEach", dynamicCb)
		if strings.Join(kernelLog, "|") != strings.Join(dynamicLog, "|") {
			t.Errorf("forEach on %s: kernel log=%v dynamic log=%v", recv.GoString(), kernelLog, dynamicLog)
		}
	}
}

// TestArrayKernelCallbackNotAFunction verifies the fail-closed path: when the
// callback is not a function, both the kernel and the dynamic dispatch throw.
// The kernel raises the dynamic dispatch's exact TypeError payload in kernel
// (C3: genuine gap, no CallMethod retry), so the thrown payload is identical.
func TestArrayKernelCallbackNotAFunction(t *testing.T) {
	recv := tsgo.NewArray(tsgo.Number(1), tsgo.Number(2))
	kernels := map[string]func(tsgo.Value, ...tsgo.Value) tsgo.Value{
		"forEach": tsgo.ArrayForEach,
		"map":     tsgo.ArrayMap,
		"filter":  tsgo.ArrayFilter,
	}
	for name, kernel := range kernels {
		got := callOrThrow(func() tsgo.Value { return kernel(recv, tsgo.Number(42)) })
		want := callOrThrow(func() tsgo.Value { return tsgo.CallMethod(recv, name, tsgo.Number(42)) })
		if got == "" || got != want {
			t.Errorf("%s with non-function callback: kernel=%q dynamic=%q (expected identical throw)", name, got, want)
		}
	}
}

// TestArrayKernelAgreementReduce checks the reduce/reduceRight kernels against
// dynamic dispatch. The callback sums elements; agreement covers the
// initial-value-present path, the no-initial path (first present element seeds
// the accumulator, holes skipped) and the throw on an empty array with no
// initial value — all owned by arrayReduce, which both paths share.
func TestArrayKernelAgreementReduce(t *testing.T) {
	cb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(tsgo.Num(tsgo.Arg(args, 0)) + tsgo.Num(tsgo.Arg(args, 1)))
	})
	for _, recv := range arrayAgreementReceivers() {
		// With an explicit initial value.
		checkArrayAgreement(t, tsgo.ArrayReduce, "reduce", recv, cb, tsgo.Number(100))
		checkArrayAgreement(t, tsgo.ArrayReduceRight, "reduceRight", recv, cb, tsgo.Number(100))
		// Without an initial value (seeds from the first present element); the
		// empty receiver throws, so both sides go through the throw-aware check.
		checkArrayAgreementThrowing(t, tsgo.ArrayReduce, "reduce", recv, cb)
		checkArrayAgreementThrowing(t, tsgo.ArrayReduceRight, "reduceRight", recv, cb)
	}
}

// TestArrayKernelAgreementFindLast checks the findLast/findLastIndex kernels
// against dynamic dispatch. These visit holes (unlike forEach/map/filter), so
// the hole-bearing receivers exercise the a.Get-without-Has path. The callback
// matches elements greater than 2.
func TestArrayKernelAgreementFindLast(t *testing.T) {
	cb := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Bool(tsgo.Num(tsgo.Arg(args, 0)) > 2)
	})
	for _, recv := range arrayAgreementReceivers() {
		checkArrayAgreement(t, tsgo.ArrayFindLast, "findLast", recv, cb)
		checkArrayAgreement(t, tsgo.ArrayFindLastIndex, "findLastIndex", recv, cb)
	}
}

// checkArrayMutatingAgreement compares a mutating kernel against dynamic
// dispatch. Because the operation mutates its receiver, the kernel and the
// dynamic call each get their own fresh receiver from the same factory; the
// post-state of both arrays (and the returned value) must agree.
func checkArrayMutatingAgreement(t *testing.T, kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value, name string, factory func() tsgo.Value, args ...tsgo.Value) {
	t.Helper()
	gotRecv := factory()
	got := kernel(gotRecv, args...)
	wantRecv := factory()
	want := tsgo.CallMethod(wantRecv, name, args...)
	if got.GoString() != want.GoString() {
		t.Errorf("%s result: kernel=%s dynamic=%s", name, got.GoString(), want.GoString())
	}
	if gotRecv.GoString() != wantRecv.GoString() {
		t.Errorf("%s receiver post-state: kernel=%s dynamic=%s", name, gotRecv.GoString(), wantRecv.GoString())
	}
}

// TestArrayKernelAgreementMutating checks the splice/copyWithin kernels against
// dynamic dispatch on fresh receivers, covering the mutating post-state and the
// returned removed-elements array.
func TestArrayKernelAgreementMutating(t *testing.T) {
	receivers := arrayAgreementReceivers()
	for i := range receivers {
		// Each side gets its own fresh receiver (index i rebuilt per call),
		// because splice/copyWithin mutate their receiver in place.
		factory := func() tsgo.Value { return arrayAgreementReceivers()[i] }
		checkArrayMutatingAgreement(t, tsgo.ArraySplice, "splice", factory, tsgo.Number(1), tsgo.Number(1), tsgo.Number(9))
		checkArrayMutatingAgreement(t, tsgo.ArrayCopyWithin, "copyWithin", factory, tsgo.Number(0), tsgo.Number(0), tsgo.Number(2))
		checkArrayMutatingAgreement(t, tsgo.ArrayCopyWithin, "copyWithin", factory, tsgo.Number(-2), tsgo.Number(-1))
	}
}

// checkArrayAgreementThrowing is checkArrayAgreement for kernels that may
// throw (e.g. reduce on an empty array with no initial value). Both sides are
// normalized through callOrThrow so a matching throw counts as agreement.
func checkArrayAgreementThrowing(t *testing.T, kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value, name string, recv tsgo.Value, extra ...tsgo.Value) {
	t.Helper()
	got := callOrThrow(func() tsgo.Value { return kernel(recv, extra...) })
	want := callOrThrow(func() tsgo.Value { return tsgo.CallMethod(recv, name, extra...) })
	if got != want {
		t.Errorf("%s on %s with %v: kernel=%s dynamic=%s", name, recv.GoString(), extra, got, want)
	}
}

// callOrThrow runs f, returning its GoString result or the sentinel "throw" if
// it panics. The dynamic ABI may throw on non-array receivers; agreement is
// the invariant, so both sides are normalized through this helper.
func callOrThrow(f func() tsgo.Value) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "throw"
		}
	}()
	return f().GoString()
}

// TestArrayKernelFailClosedOnNonArray pins the C3 classification: the emitter
// only emits array kernel calls at sites where the shape pass proved the
// receiver family, so a non-array receiver is a compiler invariant violation.
// The kernel fails closed with an invariant panic instead of silently retrying
// the dynamic CallMethod ABI (which would mask the violation and could diverge
// from the static semantics).
func TestArrayKernelFailClosedOnNonArray(t *testing.T) {
	nonArrays := []tsgo.Value{
		tsgo.Number(42),
		tsgo.String("hello"),
		tsgo.Undefined,
		tsgo.Bool(true),
	}
	cases := []struct {
		kernel func(tsgo.Value, ...tsgo.Value) tsgo.Value
		name   string
		args   []tsgo.Value
	}{
		{tsgo.ArrayAt, "ArrayAt", []tsgo.Value{tsgo.Number(0)}},
		{tsgo.ArraySlice, "ArraySlice", []tsgo.Value{tsgo.Number(0), tsgo.Number(1)}},
		{tsgo.ArrayIndexOf, "ArrayIndexOf", []tsgo.Value{tsgo.Number(1)}},
		{tsgo.ArrayIncludes, "ArrayIncludes", []tsgo.Value{tsgo.Number(1)}},
	}
	for _, recv := range nonArrays {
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

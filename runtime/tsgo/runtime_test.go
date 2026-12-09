package tsgo_test

import (
	"io"
	"math"
	"os"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func constant(v tsgo.Value) func() tsgo.Value {
	return func() tsgo.Value { return v }
}

func catchPanic(fn func()) (r any) {
	defer func() { r = recover() }()
	fn()
	return nil
}

func captureOutput(t *testing.T, stderr bool, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	target := &os.Stdout
	if stderr {
		target = &os.Stderr
	}
	old := *target
	*target = w
	defer func() { *target = old }()

	fn()
	*target = old
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPrintAndMain(t *testing.T) {
	tsgo.ResetMicrotasks()
	out := captureOutput(t, false, func() {
		tsgo.Print(tsgo.String("a"), tsgo.Number(1), tsgo.Null)
	})
	if out != "a 1 null\n" {
		t.Errorf("Print output = %q", out)
	}

	if got := captureOutput(t, true, func() {
		tsgo.Main(func() tsgo.Value { return tsgo.Number(3) })
	}); got != "" {
		t.Errorf("Main with no throw wrote %q", got)
	}

	errOut := captureOutput(t, true, func() {
		tsgo.Main(func() tsgo.Value {
			tsgo.Throw(tsgo.String("top-level failure"))
			return tsgo.Undefined
		})
	})
	if errOut != "top-level failure\n" {
		t.Errorf("Main error output = %q", errOut)
	}

	// Ordinary Go panics are not swallowed by Main.
	panicked := catchPanic(func() {
		tsgo.Main(func() tsgo.Value { panic("go panic") })
	})
	if _, ok := tsgo.RecoverThrown(panicked); ok || panicked == nil {
		t.Fatalf("Main should rethrow non-JS panics, got %v", panicked)
	}
}

func TestThrowRecoverAndTryCatch(t *testing.T) {
	v, ok := tsgo.RecoverThrown(tsgo.String("not a throw"))
	if ok || !v.IsUndefined() {
		t.Fatal("RecoverThrown accepted a non-throw payload")
	}

	var caught tsgo.Value
	tsgo.TryCatch(func() { tsgo.Throw(tsgo.Number(42)) }, func(v tsgo.Value) { caught = v })
	if caught.ToNumber() != 42 {
		t.Fatalf("TryCatch caught %v", caught)
	}

	panicked := catchPanic(func() {
		tsgo.TryCatch(func() { tsgo.Throw(tsgo.Bool(false)) }, nil)
	})
	v, ok = tsgo.RecoverThrown(panicked)
	if !ok || tsgo.Truthy(v) {
		t.Fatalf("nil catch must rethrow, got %v / %v", v, ok)
	}

	panicked = catchPanic(func() {
		tsgo.TryCatch(func() { panic("go panic") }, func(tsgo.Value) { t.Error("caught a Go panic as JS value") })
	})
	if panicked != "go panic" {
		t.Fatalf("Go panic was altered: %v", panicked)
	}
}

func TestFunctionCallsAndThis(t *testing.T) {
	fn := tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Add(tsgo.Get(this, tsgo.String("prefix")), tsgo.Arg(args, 0))
	})
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("prefix"), tsgo.String("pre-"))
	tsgo.Set(obj, tsgo.String("run"), fn)
	if got := tsgo.CallMethod(obj, "run", tsgo.String("x")).GoString(); got != "pre-x" {
		t.Errorf("method call = %q", got)
	}
	if got := tsgo.Call(fn, tsgo.String("y")).GoString(); got != "undefinedy" {
		t.Errorf("plain call = %q", got)
	}
	if !tsgo.Arg(nil, 0).IsUndefined() || !tsgo.Arg([]tsgo.Value{tsgo.Number(1)}, 1).IsUndefined() {
		t.Fatal("Arg out of range")
	}

	nat := tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Number(float64(len(args))) })
	if got := tsgo.Call(nat, tsgo.Number(1), tsgo.Number(2)).ToNumber(); got != 2 {
		t.Errorf("Native call = %v", got)
	}

	adder := tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Add(tsgo.Number(this.ToNumber()), tsgo.Arg(args, 0))
	})
	if got := tsgo.CallMethod(adder, "call", tsgo.Number(10), tsgo.Number(5)).ToNumber(); got != 15 {
		t.Errorf("function.call = %v", got)
	}
	if got := tsgo.CallMethod(adder, "apply", tsgo.Number(10), tsgo.NewArray(tsgo.Number(5))).ToNumber(); got != 15 {
		t.Errorf("function.apply = %v", got)
	}
	bound := tsgo.CallMethod(adder, "bind", tsgo.Number(10))
	if got := tsgo.Call(bound, tsgo.Number(5)).ToNumber(); got != 15 {
		t.Errorf("bound function = %v", got)
	}

	panicked := catchPanic(func() { tsgo.Call(tsgo.Number(1)) })
	if _, ok := tsgo.RecoverThrown(panicked); !ok {
		t.Fatal("calling a non-function should throw a JS value")
	}
	panicked = catchPanic(func() { tsgo.CallMethod(obj, "missing") })
	if _, ok := tsgo.RecoverThrown(panicked); !ok {
		t.Fatal("calling a missing method should throw a JS value")
	}
}

func TestMathGlobals(t *testing.T) {
	if n := tsgo.MathMax().ToNumber(); !math.IsInf(n, -1) {
		t.Errorf("Math.max() = %v", n)
	}
	if n := tsgo.MathMin().ToNumber(); n != math.Inf(1) {
		t.Errorf("Math.min() = %v", n)
	}
	negZero := math.Copysign(0, -1)
	if n := tsgo.MathMax(tsgo.Number(negZero), tsgo.Number(0)).ToNumber(); math.Signbit(n) {
		t.Errorf("Math.max(-0, 0) must be +0")
	}
	if n := tsgo.MathMax(tsgo.Number(0), tsgo.Number(negZero)).ToNumber(); math.Signbit(n) {
		t.Errorf("Math.max(0, -0) must be +0")
	}
	if n := tsgo.MathMax(tsgo.Number(negZero), tsgo.Number(negZero)).ToNumber(); !math.Signbit(n) {
		t.Errorf("Math.max(-0, -0) must be -0")
	}
	if n := tsgo.MathMax(tsgo.Number(1), tsgo.String("2")).ToNumber(); n != 2 {
		t.Errorf("Math.max = %v", n)
	}
	if n := tsgo.MathMin(tsgo.Number(1), tsgo.Number(2)).ToNumber(); n != 1 {
		t.Errorf("Math.min = %v", n)
	}
	if n := tsgo.MathMax(tsgo.String("oops"), tsgo.Number(1)).ToNumber(); !math.IsNaN(n) {
		t.Errorf("Math.max(NaN, 1) = %v", n)
	}
	if n := tsgo.MathAbs(tsgo.Number(-3)).ToNumber(); n != 3 {
		t.Errorf("Math.abs = %v", n)
	}
	if n := tsgo.MathFloor(tsgo.Number(-1.2)).ToNumber(); n != -2 {
		t.Errorf("Math.floor = %v", n)
	}
	if n := tsgo.MathCeil(tsgo.Number(1.2)).ToNumber(); n != 2 {
		t.Errorf("Math.ceil = %v", n)
	}
	if n := tsgo.MathRound(tsgo.Number(1.5)).ToNumber(); n != 2 {
		t.Errorf("Math.round = %v", n)
	}
	if n := tsgo.MathRound(tsgo.Number(-0.5)).ToNumber(); !math.Signbit(n) {
		t.Errorf("Math.round(-0.5) = %v", n)
	}
	if n := tsgo.MathSqrt(tsgo.Number(-1)).ToNumber(); !math.IsNaN(n) {
		t.Errorf("Math.sqrt(-1) = %v", n)
	}
	if n := tsgo.MathPow(tsgo.Number(2), tsgo.Number(10)).ToNumber(); n != 1024 {
		t.Errorf("Math.pow = %v", n)
	}
	if n := tsgo.MathLog(tsgo.Number(1)).ToNumber(); n != 0 {
		t.Errorf("Math.log(1) = %v", n)
	}
	if n := tsgo.MathExp(tsgo.Number(0)).ToNumber(); n != 1 {
		t.Errorf("Math.exp(0) = %v", n)
	}
	if r := tsgo.MathRandom().ToNumber(); r < 0 || r >= 1 {
		t.Errorf("Math.random() = %v, want [0,1)", r)
	}
	if got := tsgo.CallMethod(tsgo.Math, "log", tsgo.Number(1)).ToNumber(); got != 0 {
		t.Errorf("Math object log = %v", got)
	}
	if got := tsgo.CallMethod(tsgo.Math, "abs", tsgo.Number(-4)).ToNumber(); got != 4 {
		t.Errorf("Math object method = %v", got)
	}
	if got := tsgo.CallMethod(tsgo.JSON, "stringify", tsgo.NewArray(tsgo.Number(1))).GoString(); got != "[1]" {
		t.Errorf("JSON object method = %q", got)
	}
}

func TestMicrotasks(t *testing.T) {
	tsgo.ResetMicrotasks()
	var order []string
	tsgo.QueueMicrotask(func() tsgo.Value {
		order = append(order, "a")
		tsgo.QueueMicrotask(func() tsgo.Value {
			order = append(order, "c")
			return tsgo.Number(3)
		})
		return tsgo.Number(1)
	})
	tsgo.QueueMicrotask(func() tsgo.Value {
		order = append(order, "b")
		return tsgo.Number(2)
	})
	if last := tsgo.RunMicrotasks(); last.ToNumber() != 3 {
		t.Errorf("last microtask result = %v", last)
	}
	if len(order) != 3 || order[0] != "a" || order[1] != "b" || order[2] != "c" {
		t.Errorf("microtask order = %v", order)
	}
	if !tsgo.RunMicrotasks().IsUndefined() {
		t.Error("drained queue should return undefined")
	}

	tsgo.QueueMicrotask(nil)
	if !tsgo.RunMicrotasks().IsUndefined() {
		t.Error("nil microtask should be ignored")
	}
	called := false
	tsgo.QueueMicrotask(func() tsgo.Value { called = true; return tsgo.Undefined })
	tsgo.ResetMicrotasks()
	tsgo.RunMicrotasks()
	if called {
		t.Error("ResetMicrotasks did not discard queued work")
	}

	tsgo.ResetMicrotasks()
	drained := false
	tsgo.QueueMicrotask(func() tsgo.Value { drained = true; return tsgo.Undefined })
	if got := captureOutput(t, true, func() {
		tsgo.Main(func() tsgo.Value { return tsgo.Number(0) })
	}); got != "" {
		t.Errorf("Main microtask output = %q", got)
	}
	if !drained {
		t.Error("Main must drain microtasks before returning")
	}

	tsgo.ResetMicrotasks()
	afterThrow := false
	tsgo.QueueMicrotask(func() tsgo.Value { tsgo.Throw(tsgo.String("micro failure")); return tsgo.Undefined })
	tsgo.QueueMicrotask(func() tsgo.Value { afterThrow = true; return tsgo.Undefined })
	got := captureOutput(t, true, func() {
		tsgo.Main(func() tsgo.Value { return tsgo.Undefined })
	})
	if got != "micro failure\n" || !afterThrow {
		t.Errorf("throwing microtask output = %q, afterThrow=%v", got, afterThrow)
	}
	tsgo.ResetMicrotasks()
}

func TestLogicalAndRelationalHelpers(t *testing.T) {
	calls := 0
	right := func() tsgo.Value { calls++; return tsgo.String("right") }
	if got := tsgo.LogicalAnd(constant(tsgo.Bool(false)), right).GoString(); got != "false" || calls != 0 {
		t.Errorf("LogicalAnd short circuit = %q, calls=%d", got, calls)
	}
	if got := tsgo.LogicalAnd(constant(tsgo.String("left")), right).GoString(); got != "right" || calls != 1 {
		t.Errorf("LogicalAnd = %q, calls=%d", got, calls)
	}
	if got := tsgo.LogicalOr(constant(tsgo.String("left")), right).GoString(); got != "left" || calls != 1 {
		t.Errorf("LogicalOr short circuit = %q, calls=%d", got, calls)
	}
	if got := tsgo.LogicalOr(constant(tsgo.Number(0)), right).GoString(); got != "right" || calls != 2 {
		t.Errorf("LogicalOr = %q, calls=%d", got, calls)
	}
	if got := tsgo.NullishCoalesce(constant(tsgo.Number(0)), right).ToNumber(); got != 0 || calls != 2 {
		t.Errorf("NullishCoalesce(0) = %v, calls=%d", got, calls)
	}
	if got := tsgo.NullishCoalesce(constant(tsgo.Null), right).GoString(); got != "right" || calls != 3 {
		t.Errorf("NullishCoalesce(null) = %q, calls=%d", got, calls)
	}

	branchCalls := 0
	got := tsgo.Conditional(
		func() bool { return true },
		func() tsgo.Value { branchCalls++; return tsgo.Number(1) },
		func() tsgo.Value { branchCalls += 10; return tsgo.Number(2) },
	)
	if got.ToNumber() != 1 || branchCalls != 1 {
		t.Errorf("Conditional = %v, calls=%d", got, branchCalls)
	}

	if !tsgo.Less(tsgo.Number(1), tsgo.Number(2)) || !tsgo.Greater(tsgo.Number(2), tsgo.Number(1)) ||
		!tsgo.LessEqual(tsgo.Number(2), tsgo.Number(2)) || !tsgo.GreaterEqual(tsgo.Number(2), tsgo.Number(2)) {
		t.Fatal("numeric relational comparison")
	}
	if tsgo.Less(tsgo.String("2"), tsgo.String("10")) || !tsgo.Greater(tsgo.String("b"), tsgo.String("a")) ||
		tsgo.LessEqual(tsgo.Number(math.NaN()), tsgo.Number(math.NaN())) {
		t.Fatal("string comparison and NaN relational rules")
	}
}

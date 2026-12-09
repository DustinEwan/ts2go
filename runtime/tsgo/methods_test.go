package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestNumberToFixedAndToLocaleString(t *testing.T) {
	elapsed := tsgo.Number(1.234)
	if got := tsgo.CallMethod(elapsed, "toFixed", tsgo.Number(1)).GoString(); got != "1.2" {
		t.Errorf("toFixed(1) = %q, want 1.2", got)
	}
	if got := tsgo.CallMethod(tsgo.Number(1.005), "toFixed", tsgo.Number(2)).GoString(); got != "1.00" {
		t.Errorf("toFixed(2) = %q, want 1.00", got)
	}
	if got := tsgo.CallMethod(tsgo.Number(-0.5), "toFixed").GoString(); got != "-0" {
		t.Errorf("toFixed() = %q, want -0", got)
	}
	threw := false
	tsgo.TryCatch(func() { tsgo.CallMethod(elapsed, "toFixed", tsgo.Number(-1)) }, func(v tsgo.Value) {
		threw = true
	})
	if !threw {
		t.Error("toFixed(-1) should throw RangeError")
	}

	if got := tsgo.CallMethod(tsgo.Number(1234567.89), "toLocaleString").GoString(); got != "1,234,567.89" {
		t.Errorf("toLocaleString() = %q, want 1,234,567.89", got)
	}
	if got := tsgo.CallMethod(tsgo.Number(1000), "toLocaleString").GoString(); got != "1,000" {
		t.Errorf("toLocaleString() integer = %q, want 1,000", got)
	}
	if got := tsgo.CallMethod(tsgo.Number(-1234.5), "toLocaleString").GoString(); got != "-1,234.5" {
		t.Errorf("toLocaleString() negative = %q, want -1,234.5", got)
	}
}

func TestStringMatchUsesDeterministicRegExp(t *testing.T) {
	result := tsgo.CallMethod(tsgo.String("hello 123 world"), "match", tsgo.String(`\d+`))
	if result.IsNull() {
		t.Fatal("match returned null for a matching pattern")
	}
	if arr := result.Array(); arr == nil || arr.Len() != 1 || arr.Get(0).GoString() != "123" {
		t.Fatalf("match captures = %v, want [123]", result)
	}
	if got := tsgo.Get(result, tsgo.String("index")).ToNumber(); got != 6 {
		t.Errorf("match index = %v, want 6", got)
	}

	pattern := tsgo.NewObject()
	tsgo.Set(pattern, tsgo.String("source"), tsgo.String("^f(o|e)o$"))
	tsgo.Set(pattern, tsgo.String("flags"), tsgo.String("i"))
	result = tsgo.CallMethod(tsgo.String("FOO"), "match", pattern)
	if arr := result.Array(); arr == nil || arr.Len() != 2 || arr.Get(1).GoString() != "O" {
		t.Fatalf("regexp match captures = %v, want [FOO,O]", result)
	}
	if !tsgo.CallMethod(tsgo.String("abc"), "match", tsgo.String("z")).IsNull() {
		t.Error("match should return null when there is no match")
	}
}

func TestInOperatorChecksObjectMembership(t *testing.T) {
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("a"), tsgo.Number(1))
	tsgo.Set(obj, tsgo.String("b"), tsgo.Number(2))

	if !tsgo.In(tsgo.String("a"), obj).ToBoolean() {
		t.Error(`"a" in obj should be true`)
	}
	if !tsgo.In(tsgo.String("b"), obj).ToBoolean() {
		t.Error(`"b" in obj should be true`)
	}
	if tsgo.In(tsgo.String("zz"), obj).ToBoolean() {
		t.Error(`"zz" in obj should be false`)
	}

	arr := tsgo.NewArray(tsgo.Number(10), tsgo.Number(20), tsgo.Number(30))
	if !tsgo.In(tsgo.Number(1), arr).ToBoolean() {
		t.Error("1 in arr should be true (index exists)")
	}
	if tsgo.In(tsgo.Number(5), arr).ToBoolean() {
		t.Error("5 in arr should be false (index out of range)")
	}
	if !tsgo.In(tsgo.String("length"), arr).ToBoolean() {
		t.Error(`"length" in arr should be true`)
	}

	// A non-object right operand is not an error; membership is false.
	if tsgo.In(tsgo.String("a"), tsgo.Number(5)).ToBoolean() {
		t.Error(`"a" in 5 should be false`)
	}
}

func TestSpreadObjectIntoCopiesProperties(t *testing.T) {
	base := tsgo.NewObject()
	tsgo.Set(base, tsgo.String("a"), tsgo.Number(1))
	tsgo.Set(base, tsgo.String("b"), tsgo.Number(2))

	// Object spread copies enumerable own properties.
	merged := tsgo.NewObject()
	tsgo.SpreadObjectInto(merged, base)
	tsgo.Set(merged, tsgo.String("c"), tsgo.Number(3))
	if got := tsgo.Get(merged, tsgo.String("a")).ToNumber(); got != 1 {
		t.Errorf("merged.a = %v, want 1", got)
	}
	if got := tsgo.Get(merged, tsgo.String("c")).ToNumber(); got != 3 {
		t.Errorf("merged.c = %v, want 3", got)
	}

	// Later spreads and assignments override earlier ones.
	target := tsgo.NewObject()
	tsgo.SpreadObjectInto(target, base)
	tsgo.SpreadObjectInto(target, merged)
	if got := tsgo.Get(target, tsgo.String("a")).ToNumber(); got != 1 {
		t.Errorf("target.a = %v, want 1", got)
	}
	if got := tsgo.Get(target, tsgo.String("c")).ToNumber(); got != 3 {
		t.Errorf("target.c = %v, want 3", got)
	}

	// Spread of an array copies its index properties.
	fromArr := tsgo.NewObject()
	tsgo.SpreadObjectInto(fromArr, tsgo.NewArray(tsgo.Number(10), tsgo.Number(20)))
	if got := tsgo.Get(fromArr, tsgo.String("0")).ToNumber(); got != 10 {
		t.Errorf("fromArr[0] = %v, want 10", got)
	}
	if got := tsgo.Get(fromArr, tsgo.String("1")).ToNumber(); got != 20 {
		t.Errorf("fromArr[1] = %v, want 20", got)
	}

	// Spreading a non-object contributes nothing.
	empty := tsgo.NewObject()
	tsgo.SpreadObjectInto(empty, tsgo.Undefined)
	if empty.Object().Len() != 0 {
		t.Errorf("spread of undefined should add no properties, got %d", empty.Object().Len())
	}
}

func TestObjectRestCollectsRemainingProperties(t *testing.T) {
	source := tsgo.NewObject()
	tsgo.Set(source, tsgo.String("a"), tsgo.Number(1))
	tsgo.Set(source, tsgo.String("b"), tsgo.Number(2))
	tsgo.Set(source, tsgo.String("c"), tsgo.Number(3))

	// const {a, ...rest} = source captures b and c, excluding a.
	rest := tsgo.ObjectRest(source, tsgo.String("a"))
	if got := tsgo.Get(rest, tsgo.String("b")).ToNumber(); got != 2 {
		t.Errorf("rest.b = %v, want 2", got)
	}
	if got := tsgo.Get(rest, tsgo.String("c")).ToNumber(); got != 3 {
		t.Errorf("rest.c = %v, want 3", got)
	}
	if !tsgo.Get(rest, tsgo.String("a")).IsUndefined() {
		t.Errorf("rest should not contain excluded key 'a'")
	}
	if rest.Object().Len() != 2 {
		t.Errorf("rest should have 2 properties, got %d", rest.Object().Len())
	}

	// Excluding multiple keys removes each of them.
	rest2 := tsgo.ObjectRest(source, tsgo.String("a"), tsgo.String("b"))
	if rest2.Object().Len() != 1 {
		t.Errorf("rest2 should have 1 property, got %d", rest2.Object().Len())
	}
	if got := tsgo.Get(rest2, tsgo.String("c")).ToNumber(); got != 3 {
		t.Errorf("rest2.c = %v, want 3", got)
	}

	// A non-object source yields an empty object.
	empty := tsgo.ObjectRest(tsgo.Undefined, tsgo.String("a"))
	if empty.Object().Len() != 0 {
		t.Errorf("rest of undefined should be empty, got %d properties", empty.Object().Len())
	}

	// Rest preserves source insertion order.
	ordered := tsgo.NewObject()
	tsgo.Set(ordered, tsgo.String("z"), tsgo.Number(26))
	tsgo.Set(ordered, tsgo.String("y"), tsgo.Number(25))
	tsgo.Set(ordered, tsgo.String("x"), tsgo.Number(24))
	restOrdered := tsgo.ObjectRest(ordered, tsgo.String("z"))
	if got := tsgo.Get(restOrdered, tsgo.String("y")).ToNumber(); got != 25 {
		t.Errorf("restOrdered.y = %v, want 25", got)
	}
	if got := tsgo.Get(restOrdered, tsgo.String("x")).ToNumber(); got != 24 {
		t.Errorf("restOrdered.x = %v, want 24", got)
	}
}

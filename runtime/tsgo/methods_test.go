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

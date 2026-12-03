package tsgo

import "testing"

func TestNumSlotHonorsDelete(t *testing.T) {
	obj := NewObject()
	SetNumSlot(obj, 0, "value", 7)
	if got := NumSlot(obj, 0); got != 7 {
		t.Fatalf("NumSlot before delete = %v, want 7", got)
	}
	Delete(obj, Key("value"))
	if got := NumSlot(obj, 0); got != 0 {
		t.Fatalf("NumSlot after delete = %v, want 0", got)
	}
}

func TestPushNumPreservesSparseLength(t *testing.T) {
	array := NewArray()
	Set(array, Number(2), Number(9))
	if got := PushNum(array, 1); got != 1 {
		t.Fatalf("PushNum = %v, want 1", got)
	}
	if got := Num(ArrayLength(array)); got != 4 {
		t.Fatalf("length = %v, want 4", got)
	}
	if got := Num(Get(array, Number(2))); got != 9 {
		t.Fatalf("sparse element = %v, want 9", got)
	}
	if got := Num(Get(array, Number(3))); got != 1 {
		t.Fatalf("appended element = %v, want 1", got)
	}
}

func TestJSONRoundtripNumberNormalizesNonFinite(t *testing.T) {
	got := JSONRoundtripNumber(Number(mathNaN()), 1)
	if got.kind != KindNull {
		t.Fatalf("NaN roundtrip kind = %v, want null", got.kind)
	}
}

func mathNaN() float64 {
	var zero float64
	return zero / zero
}

func TestFastChainIdentity(t *testing.T) {
	identity := func(v float64) float64 { return v }
	a := PromiseChain2Num(1, identity, identity)
	b := PromiseChain2Num(2, identity, identity)
	if !StrictEqual(a, a) {
		t.Fatal("fast chain is not equal to itself")
	}
	if StrictEqual(a, b) {
		t.Fatal("distinct fast chains compared equal")
	}
	RunMicrotasks()
}

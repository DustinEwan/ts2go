package tsgo

import "testing"

func isTrue(v Value) bool { return v.kind == KindBoolean && v.num == 1 }

func TestMapBasic(t *testing.T) {
	m := NewMap()
	CallMethod(m, "set", String("a"), Number(1))
	CallMethod(m, "set", String("b"), Number(2))

	if got := CallMethod(m, "get", String("a")); got.kind != KindNumber || got.num != 1 {
		t.Fatalf("get a = %v", got)
	}
	if got := CallMethod(m, "has", String("a")); !isTrue(got) {
		t.Fatal("has a should be true")
	}
	if got := CallMethod(m, "has", String("z")); isTrue(got) {
		t.Fatal("has z should be false")
	}

	sizeVal, ok := getMember(m, "size")
	if !ok || sizeVal.kind != KindNumber || sizeVal.num != 2 {
		t.Fatalf("size = %v ok=%v", sizeVal, ok)
	}

	if got := CallMethod(m, "delete", String("a")); !isTrue(got) {
		t.Fatal("delete a should be true")
	}
	sizeVal, _ = getMember(m, "size")
	if sizeVal.num != 1 {
		t.Fatalf("size after delete = %v", sizeVal.num)
	}
}

func TestSetBasic(t *testing.T) {
	s := NewSet()
	CallMethod(s, "add", String("a"))
	CallMethod(s, "add", String("a"))
	CallMethod(s, "add", String("b"))

	if got := CallMethod(s, "has", String("a")); !isTrue(got) {
		t.Fatal("has a should be true")
	}
	sizeVal, ok := getMember(s, "size")
	if !ok || sizeVal.num != 2 {
		t.Fatalf("set size = %v ok=%v", sizeVal, ok)
	}
}

func TestMapSeeded(t *testing.T) {
	pairs := NewArray(NewArray(String("x"), Number(1)), NewArray(String("y"), Number(2)))
	m := NewMap(pairs)
	sizeVal, _ := getMember(m, "size")
	if sizeVal.num != 2 {
		t.Fatalf("seeded size = %v", sizeVal.num)
	}
	if got := CallMethod(m, "get", String("y")); got.num != 2 {
		t.Fatalf("get y = %v", got)
	}
}

func TestMapIterators(t *testing.T) {
	m := NewMap()
	CallMethod(m, "set", String("a"), Number(1))
	CallMethod(m, "set", String("b"), Number(2))

	vals := CallMethod(m, "values")
	if arr := vals.Array(); arr == nil || arr.length != 2 {
		t.Fatalf("values len = %v", vals)
	}
	keys := CallMethod(m, "keys")
	if arr := keys.Array(); arr == nil || arr.length != 2 {
		t.Fatalf("keys len = %v", keys)
	}
}

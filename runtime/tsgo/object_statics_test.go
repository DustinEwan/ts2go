package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// makeObj builds {a:1, b:2, c:3} as a tsgo object value.
func makeObj() tsgo.Value {
	o := tsgo.NewObject()
	tsgo.Set(o, tsgo.Key("a"), tsgo.Number(1))
	tsgo.Set(o, tsgo.Key("b"), tsgo.Number(2))
	tsgo.Set(o, tsgo.Key("c"), tsgo.Number(3))
	return o
}

// TestObjectEntries verifies Object.entries returns [key, value] pairs in
// insertion order.
func TestObjectEntries(t *testing.T) {
	entries := tsgo.ObjectEntries(makeObj())
	if !tsgo.IsArray(entries) {
		t.Fatalf("Object.entries must return an array, got %v", entries.Kind())
	}
	arr := entries.Array()
	if arr == nil || arr.Len() != 3 {
		t.Fatalf("Object.entries must return 3 pairs, got %d", arr.Len())
	}
	want := []struct {
		key string
		num float64
	}{{"a", 1}, {"b", 2}, {"c", 3}}
	for i, w := range want {
		pair := arr.Get(i)
		p := pair.Array()
		if p == nil || p.Len() != 2 {
			t.Fatalf("pair %d must be a 2-element array", i)
		}
		if got := p.Get(0).GoString(); got != w.key {
			t.Errorf("pair %d key = %q, want %q", i, got, w.key)
		}
		if got := tsgo.Num(p.Get(1)); got != w.num {
			t.Errorf("pair %d value = %v, want %v", i, got, w.num)
		}
	}
}

// TestObjectFromEntries verifies Object.fromEntries rebuilds an object from an
// array of pairs.
func TestObjectFromEntries(t *testing.T) {
	pairs := tsgo.NewArray(
		tsgo.NewArray(tsgo.String("x"), tsgo.Number(10)),
		tsgo.NewArray(tsgo.String("y"), tsgo.Number(20)),
	)
	built := tsgo.ObjectFromEntries(pairs)
	obj := built.Object()
	if obj == nil {
		t.Fatalf("Object.fromEntries must return an object, got %v", built.Kind())
	}
	if got := tsgo.Num(tsgo.Get(built, tsgo.Key("x"))); got != 10 {
		t.Errorf("built.x = %v, want 10", got)
	}
	if got := tsgo.Num(tsgo.Get(built, tsgo.Key("y"))); got != 20 {
		t.Errorf("built.y = %v, want 20", got)
	}
	if obj.Len() != 2 {
		t.Errorf("built must have 2 properties, got %d", obj.Len())
	}
}

// TestObjectKeys verifies Object.keys returns the own property names.
func TestObjectKeys(t *testing.T) {
	keys := tsgo.ObjectKeys(makeObj())
	arr := keys.Array()
	if arr == nil || arr.Len() != 3 {
		t.Fatalf("Object.keys must return 3 keys, got %d", arr.Len())
	}
	for i, want := range []string{"a", "b", "c"} {
		if got := arr.Get(i).GoString(); got != want {
			t.Errorf("keys[%d] = %q, want %q", i, got, want)
		}
	}
}

// TestObjectValues verifies Object.values returns the own property values.
func TestObjectValues(t *testing.T) {
	values := tsgo.ObjectValues(makeObj())
	arr := values.Array()
	if arr == nil || arr.Len() != 3 {
		t.Fatalf("Object.values must return 3 values, got %d", arr.Len())
	}
	for i, want := range []float64{1, 2, 3} {
		if got := tsgo.Num(arr.Get(i)); got != want {
			t.Errorf("values[%d] = %v, want %v", i, got, want)
		}
	}
}

// TestObjectEntriesFromEntriesRoundTrip reproduces the pi-insights shape
// Object.fromEntries(Object.entries(o)) and verifies the round trip.
func TestObjectEntriesFromEntriesRoundTrip(t *testing.T) {
	entries := tsgo.ObjectEntries(makeObj())
	built := tsgo.ObjectFromEntries(entries)
	src := makeObj().Object()
	got := built.Object()
	if src.Len() != got.Len() {
		t.Fatalf("round trip changed property count: %d vs %d", src.Len(), got.Len())
	}
	for _, k := range []string{"a", "b", "c"} {
		if tsgo.Num(tsgo.Get(built, tsgo.Key(k))) != tsgo.Num(tsgo.Get(makeObj(), tsgo.Key(k))) {
			t.Errorf("round trip mismatch for key %q", k)
		}
	}
}

// TestObjectStaticsNonObjectSource verifies non-object sources yield empty
// results rather than panicking.
func TestObjectStaticsNonObjectSource(t *testing.T) {
	entries := tsgo.ObjectEntries(tsgo.Undefined)
	if arr := entries.Array(); arr == nil || arr.Len() != 0 {
		t.Fatalf("Object.entries(undefined) must be an empty array")
	}
	keys := tsgo.ObjectKeys(tsgo.Number(5))
	if arr := keys.Array(); arr == nil || arr.Len() != 0 {
		t.Fatalf("Object.keys(5) must be an empty array")
	}
	built := tsgo.ObjectFromEntries(tsgo.Number(5))
	if obj := built.Object(); obj == nil || obj.Len() != 0 {
		t.Fatalf("Object.fromEntries(5) must be an empty object")
	}
}

package prim_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/prim"
)

func TestOrderedMapSemantics(t *testing.T) {
	m := prim.NewOrderedMap(nil)
	m.Set(float64(1), "one")
	m.Set("a", true)
	m.Set(float64(2), "two")
	if m.Len() != 3 {
		t.Fatalf("Len = %d", m.Len())
	}
	// Insertion order preserved.
	keys := m.Keys()
	if keys[0].(float64) != 1 || keys[1].(string) != "a" || keys[2].(float64) != 2 {
		t.Fatalf("insertion order = %v", keys)
	}
	// Replace updates in place, keeping position.
	m.Set(float64(1), "ONE")
	if v, _ := m.Get(float64(1)); v.(string) != "ONE" {
		t.Fatalf("Get after replace = %v", v)
	}
	keys = m.Keys()
	if keys[0].(float64) != 1 {
		t.Fatal("replace changed insertion order")
	}
	// NaN key: SameValueZero makes NaN equal NaN.
	nan := math_NaN()
	m.Set(nan, "nan")
	if !m.Has(nan) {
		t.Fatal("NaN key missing")
	}
	m.Set(nan, "NAN")
	if v, _ := m.Get(nan); v.(string) != "NAN" {
		t.Fatal("NaN replace failed")
	}
	if m.Len() != 4 {
		t.Fatalf("NaN set added duplicate: Len = %d", m.Len())
	}
	// Delete keeps relative order of the rest.
	m.Delete(float64(1))
	keys = m.Keys()
	if keys[0].(string) != "a" {
		t.Fatalf("order after delete = %v", keys)
	}
	if m.Delete("missing") {
		t.Fatal("delete of missing key returned true")
	}
	m.Clear()
	if m.Len() != 0 {
		t.Fatal("Clear failed")
	}
}

func math_NaN() float64 {
	n := 0.0
	return n / n
}

func TestOrderedMapEntries(t *testing.T) {
	m := prim.NewOrderedMap(nil)
	m.Set("k1", 1.0)
	m.Set("k2", 2.0)
	entries := m.Entries()
	if len(entries) != 2 || entries[0][0].(string) != "k1" || entries[1][1].(float64) != 2 {
		t.Fatalf("Entries = %v", entries)
	}
	values := m.Values()
	if values[0].(float64) != 1 || values[1].(float64) != 2 {
		t.Fatalf("Values = %v", values)
	}
}

func TestOrderedSetSemantics(t *testing.T) {
	s := prim.NewOrderedSet(nil)
	s.Add("a")
	s.Add("b")
	s.Add("a") // duplicate ignored
	if s.Len() != 2 {
		t.Fatalf("Len = %d", s.Len())
	}
	items := s.Items()
	if items[0].(string) != "a" || items[1].(string) != "b" {
		t.Fatalf("insertion order = %v", items)
	}
	nan := math_NaN()
	s.Add(nan)
	if !s.Has(nan) || s.Len() != 3 {
		t.Fatal("NaN membership failed")
	}
	s.Add(nan)
	if s.Len() != 3 {
		t.Fatal("NaN added twice")
	}
	if !s.Delete("a") || s.Len() != 2 {
		t.Fatal("Delete failed")
	}
	if s.Delete("a") {
		t.Fatal("Delete of missing returned true")
	}
	s.Clear()
	if s.Len() != 0 {
		t.Fatal("Clear failed")
	}
}

func TestMicrotaskQueue(t *testing.T) {
	var q prim.MicrotaskQueue
	var order []int
	q.Enqueue(func() { order = append(order, 1) })
	q.Enqueue(func() {
		order = append(order, 2)
		// Enqueue during drain: must run in the same drain.
		q.Enqueue(func() { order = append(order, 3) })
	})
	drained := q.Drain(func(fn func()) { fn() })
	if drained != 3 {
		t.Fatalf("drained = %d", drained)
	}
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("order = %v", order)
	}
	if q.Len() != 0 || q.Running() {
		t.Fatal("queue not empty after drain")
	}
}

func TestMicrotaskQueueNestedDrainIsNoOp(t *testing.T) {
	var q prim.MicrotaskQueue
	ran := false
	q.Enqueue(func() {
		// Nested drain request while draining: no-op.
		inner := q.Drain(func(fn func()) { ran = true })
		if inner != 0 {
			t.Fatalf("nested drain ran %d tasks", inner)
		}
	})
	q.Drain(func(fn func()) { fn() })
	if ran {
		t.Fatal("nested drain should be a no-op")
	}
}

func TestMicrotaskQueueResetAndAll(t *testing.T) {
	var q prim.MicrotaskQueue
	q.Enqueue(func() {})
	q.Enqueue(func() {})
	if q.Len() != 2 {
		t.Fatal("Len mismatch")
	}
	tasks := q.All()
	if len(tasks) != 2 || q.Len() != 0 {
		t.Fatal("All mismatch")
	}
	q.Enqueue(func() {})
	q.Reset()
	if q.Len() != 0 {
		t.Fatal("Reset mismatch")
	}
}

func TestThrowModel(t *testing.T) {
	// JS throws are recoverable as JS values.
	func() {
		defer func() {
			r := recover()
			v, ok := prim.RecoverThrown(r)
			if !ok || v.(string) != "boom" {
				t.Fatalf("RecoverThrown = %v %v", v, ok)
			}
		}()
		prim.Throw("boom")
	}()
	// Ordinary Go panics are not JS throws.
	func() {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic")
			}
			if _, ok := prim.RecoverThrown(r); ok {
				t.Fatal("Go panic misidentified as JS throw")
			}
		}()
		panic("go panic")
	}()
	// TryCatch routes JS throws to catch.
	var caught any
	prim.TryCatch(func() { prim.Throw(42) }, func(v any) { caught = v })
	if caught.(int) != 42 {
		t.Fatalf("caught = %v", caught)
	}
	// TryCatch with nil catch re-raises.
	func() {
		defer func() {
			r := recover()
			if _, ok := prim.RecoverThrown(r); !ok {
				t.Fatal("nil catch should re-raise")
			}
		}()
		prim.TryCatch(func() { prim.Throw("x") }, nil)
	}()
	// TryCatch does not catch Go panics.
	func() {
		defer func() {
			if r := recover(); r == nil || prim.IsThrown(r) {
				t.Fatal("Go panic should pass through")
			}
		}()
		prim.TryCatch(func() { panic("plain") }, func(any) {})
	}()
}

func TestExceptionKinds(t *testing.T) {
	e := prim.TypeErrorf("bad %d", 1)
	if e.Kind.String() != "TypeError" || e.Message != "bad 1" {
		t.Fatalf("exception = %v", e)
	}
	if prim.KindRangeError.String() != "RangeError" || prim.KindSyntaxError.String() != "SyntaxError" {
		t.Fatal("kind names mismatch")
	}
	if prim.KindError.String() != "Error" {
		t.Fatal("Error kind name mismatch")
	}
}

package tsgo_test

import (
	"reflect"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestIteratorOverArraysAndStrings(t *testing.T) {
	tests := []struct {
		name   string
		source tsgo.Value
		want   [][]uint16
	}{
		{"array", tsgo.NewArray(tsgo.Number(1), tsgo.Number(2)), [][]uint16{{'1'}, {'2'}}},
		{"string", tsgo.String("ab"), [][]uint16{{'a'}, {'b'}}},
		{"surrogate pair", tsgo.StringFromUTF16([]uint16{'A', 0xd83d, 0xde00}), [][]uint16{{'A'}, {0xd83d}, {0xde00}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it := tsgo.NewIterator(tt.source)
			var got [][]uint16
			for {
				result := tsgo.IteratorNext(it)
				if tsgo.IteratorDone(result) {
					break
				}
				got = append(got, tsgo.IteratorValue(result).UTF16())
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIteratorOverSet(t *testing.T) {
	s := tsgo.NewSet(tsgo.NewArray(tsgo.String("a"), tsgo.String("b"), tsgo.String("c")))
	got := tsgo.SpreadValues(s)
	if len(got) != 3 {
		t.Fatalf("SpreadValues len = %d, want 3", len(got))
	}
	wantSpread := [][]uint16{{'a'}, {'b'}, {'c'}}
	for i, w := range wantSpread {
		if !reflect.DeepEqual(got[i].UTF16(), w) {
			t.Fatalf("SpreadValues[%d] = %v, want %v", i, got[i], w)
		}
	}
	it := tsgo.NewIterator(s)
	var seen [][]uint16
	for {
		result := tsgo.IteratorNext(it)
		if tsgo.IteratorDone(result) {
			break
		}
		seen = append(seen, tsgo.IteratorValue(result).UTF16())
	}
	if !reflect.DeepEqual(seen, wantSpread) {
		t.Fatalf("set iteration = %v, want %v", seen, wantSpread)
	}
}

func TestIteratorOverSetBuiltByAdd(t *testing.T) {
	s := tsgo.NewSet()
	tsgo.CallMethod(s, "add", tsgo.String("x"))
	tsgo.CallMethod(s, "add", tsgo.String("y"))
	tsgo.CallMethod(s, "add", tsgo.String("x")) // duplicate ignored
	got := tsgo.SpreadValues(s)
	if len(got) != 2 {
		t.Fatalf("SpreadValues len = %d, want 2", len(got))
	}
	if !reflect.DeepEqual(got[0].UTF16(), []uint16{'x'}) || !reflect.DeepEqual(got[1].UTF16(), []uint16{'y'}) {
		t.Fatalf("set iteration = %v", got)
	}
}

func TestIteratorOverNextObjectAndCleanup(t *testing.T) {
	var closed int
	var index int
	iterator := tsgo.NewObject()
	tsgo.Set(iterator, tsgo.String("next"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		index++
		result := tsgo.NewObject()
		tsgo.Set(result, tsgo.String("value"), tsgo.Number(float64(index)))
		tsgo.Set(result, tsgo.String("done"), tsgo.Bool(index > 3))
		return result
	}))
	tsgo.Set(iterator, tsgo.String("return"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		closed++
		return tsgo.NewObject()
	}))

	var got []float64
	for i := 0; i < 10; i++ {
		result := tsgo.IteratorNext(iterator)
		if tsgo.IteratorDone(result) {
			break
		}
		got = append(got, tsgo.IteratorValue(result).ToNumber())
		if i == 1 {
			tsgo.IteratorReturn(iterator)
			break
		}
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("values = %v, want [1 2]", got)
	}
	if closed != 1 {
		t.Fatalf("return called %d times, want 1", closed)
	}
}

func TestSpreadIntoPreservesOrderAndEvaluatesSourceOnce(t *testing.T) {
	calls := 0
	iterator := tsgo.NewObject()
	tsgo.Set(iterator, tsgo.String("next"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		calls++
		result := tsgo.NewObject()
		tsgo.Set(result, tsgo.String("value"), tsgo.Number(float64(calls)))
		tsgo.Set(result, tsgo.String("done"), tsgo.Bool(calls > 2))
		return result
	}))
	prefix := []tsgo.Value{tsgo.Number(0)}
	values := tsgo.SpreadInto(prefix, iterator)
	if calls != 3 {
		t.Fatalf("iterator.next called %d times, want 3", calls)
	}
	if len(values) != 3 || values[0].ToNumber() != 0 || values[1].ToNumber() != 1 || values[2].ToNumber() != 2 {
		t.Fatalf("values = %v, want [0 1 2]", values)
	}
	if got := tsgo.SpreadValues(tsgo.NewArray(tsgo.Number(4), tsgo.Number(5))); len(got) != 2 ||
		got[0].ToNumber() != 4 || got[1].ToNumber() != 5 {
		t.Fatalf("SpreadValues = %v, want [4 5]", got)
	}
}

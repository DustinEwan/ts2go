package tsgo_test

import (
	"reflect"
	"testing"

	"github.com/dusti/ts2go/runtime/tsgo"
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

package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

var benchSink tsgo.Value

func BenchmarkAddNumbers(b *testing.B) {
	x, y := tsgo.Number(1), tsgo.Number(2)
	for i := 0; i < b.N; i++ {
		benchSink = tsgo.Add(x, y)
	}
}

func BenchmarkCallVariadic(b *testing.B) {
	fn := tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Arg(args, 0) })
	x := tsgo.Number(1)
	for i := 0; i < b.N; i++ {
		benchSink = tsgo.Call(fn, x)
	}
}

func BenchmarkObjectSetGet(b *testing.B) {
	o := tsgo.NewObject()
	k := tsgo.String("value")
	x := tsgo.Number(1)
	for i := 0; i < b.N; i++ {
		tsgo.Set(o, k, x)
		benchSink = tsgo.Get(o, k)
	}
}

func BenchmarkArraySetGet(b *testing.B) {
	a := tsgo.NewArray()
	x := tsgo.Number(1)
	for i := 0; i < b.N; i++ {
		idx := tsgo.Number(float64(i))
		tsgo.Set(a, idx, x)
		benchSink = tsgo.Get(a, idx)
	}
}

func BenchmarkStringFromASCII(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchSink = tsgo.String("abcdefghij")
	}
}

func BenchmarkCallMethodCharCodeAt(b *testing.B) {
	s := tsgo.String("abcdefghij")
	i := tsgo.Number(3)
	for i2 := 0; i2 < b.N; i2++ {
		benchSink = tsgo.CallMethod(s, "charCodeAt", i)
	}
}

func BenchmarkPromiseThen(b *testing.B) {
	p := tsgo.PromiseResolve(tsgo.Number(0))
	cb := tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Arg(args, 0) })
	for i := 0; i < b.N; i++ {
		benchSink = tsgo.PromiseThen(p, cb, tsgo.Undefined)
	}
	tsgo.RunMicrotasks()
}

func BenchmarkJSONRoundTrip(b *testing.B) {
	payload := tsgo.NewObject()
	tsgo.Set(payload, tsgo.String("a"), tsgo.Number(1))
	tsgo.Set(payload, tsgo.String("b"), tsgo.String("v"))
	list := tsgo.NewArray()
	tsgo.Set(list, tsgo.Number(0), tsgo.Number(1))
	tsgo.Set(payload, tsgo.String("c"), list)
	text := tsgo.JSONStringify(payload).GoString()
	revive := tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Arg(args, 1) })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = tsgo.JSONParseValue(tsgo.String(text), revive)
	}
}

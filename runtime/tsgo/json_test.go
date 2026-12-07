package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestJSONStringifyOrderAndOmission(t *testing.T) {
	o := tsgo.NewObject()
	tsgo.Set(o, tsgo.String("later"), tsgo.Bool(false))
	tsgo.Set(o, tsgo.String("drop"), tsgo.Undefined)
	tsgo.Set(o, tsgo.String("fn"), tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Undefined }))
	tsgo.Set(o, tsgo.String("2"), tsgo.Number(1e-7))
	tsgo.Set(o, tsgo.String("text"), tsgo.String("<&>"))

	got := tsgo.JSONStringify(o).GoString()
	want := `{"2":1e-7,"later":false,"text":"<&>"}`
	if got != want {
		t.Fatalf("JSON.stringify = %s, want %s", got, want)
	}
	if !tsgo.JSONStringify(tsgo.Undefined).IsUndefined() || !tsgo.JSONStringify(tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Undefined })).IsUndefined() {
		t.Fatal("top-level undefined/function must stringify to undefined")
	}
}

func TestJSONStringifyArrays(t *testing.T) {
	a := tsgo.NewArray(tsgo.Undefined, tsgo.Number(2), tsgo.NaN, tsgo.Infinity, tsgo.NegativeInfinity)
	a.Array().Set(7, tsgo.String("end"))
	got := tsgo.JSONStringify(a).GoString()
	want := `[null,2,null,null,null,null,null,"end"]`
	if got != want {
		t.Fatalf("JSON.stringify(array) = %s, want %s", got, want)
	}
	if got := tsgo.JSONStringify(tsgo.Number(-0.0)).GoString(); got != "0" {
		t.Errorf("JSON.stringify(-0) = %s", got)
	}
}

func TestJSONStringEscaping(t *testing.T) {
	s := tsgo.StringFromUTF16([]uint16{'a', '\n', '\t', '"', '\\', 0x0001, 0xd83d, 0xde00, 0xd800})
	got := tsgo.JSONStringify(s).GoString()
	want := `"a\n\t\"\\\u0001😀\ud800"`
	if got != want {
		t.Fatalf("JSON.stringify(string) = %s, want %s", got, want)
	}
}

func TestJSONParseOrderAndSurrogates(t *testing.T) {
	v := tsgo.JSONParse(`{"z":1,"a":[true,null,"\ud83d\ude00","\ud800"]}`)
	keys := v.Object().Keys()
	if len(keys) != 2 || keys[0].GoString() != "z" || keys[1].GoString() != "a" {
		t.Fatalf("parsed keys = %v", keys)
	}
	arr := tsgo.Get(v, tsgo.String("a"))
	if !tsgo.Truthy(tsgo.Get(arr, tsgo.Number(0))) || !tsgo.Get(arr, tsgo.Number(1)).IsNull() {
		t.Fatal("parsed array primitives")
	}
	if got := tsgo.Get(arr, tsgo.Number(2)).UTF16(); len(got) != 2 || got[0] != 0xd83d || got[1] != 0xde00 {
		t.Fatalf("parsed surrogate pair = %v", got)
	}
	if got := tsgo.Get(arr, tsgo.Number(3)).UTF16(); len(got) != 1 || got[0] != 0xd800 {
		t.Fatalf("parsed lone surrogate = %v", got)
	}
	if n := tsgo.JSONParse("-0").ToNumber(); n != 0 || !mathSignbit(n) {
		t.Fatal("JSON.parse(-0) lost negative zero")
	}
}

func mathSignbit(f float64) bool {
	return f == 0 && (1/f < 0)
}

func TestJSONRoundTrip(t *testing.T) {
	source := tsgo.NewObject()
	nested := tsgo.NewObject()
	tsgo.Set(nested, tsgo.String("count"), tsgo.Number(12))
	tsgo.Set(nested, tsgo.String("gone"), tsgo.Undefined)
	tsgo.Set(source, tsgo.String("nested"), nested)
	tsgo.Set(source, tsgo.String("items"), tsgo.NewArray(tsgo.String("x"), tsgo.Undefined, tsgo.Bool(true)))

	text := tsgo.JSONStringify(source).GoString()
	if text != `{"nested":{"count":12},"items":["x",null,true]}` {
		t.Fatalf("round-trip text = %s", text)
	}
	parsed := tsgo.JSONParse(text)
	if tsgo.Get(tsgo.Get(parsed, tsgo.String("nested")), tsgo.String("count")).ToNumber() != 12 {
		t.Fatal("round-trip nested value")
	}
	if !tsgo.Get(tsgo.Get(parsed, tsgo.String("items")), tsgo.Number(1)).IsNull() {
		t.Fatal("round-trip undefined array element")
	}
	if got := tsgo.JSONStringify(parsed).GoString(); got != text {
		t.Fatalf("second stringify = %s, want %s", got, text)
	}
}

func TestJSONToJSONAndErrors(t *testing.T) {
	o := tsgo.NewObject()
	tsgo.Set(o, tsgo.String("toJSON"), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(9)
	}))
	if got := tsgo.JSONStringify(o).GoString(); got != "9" {
		t.Fatalf("toJSON = %s", got)
	}

	circular := tsgo.NewObject()
	tsgo.Set(circular, tsgo.String("self"), circular)
	panicked := catchPanic(func() { tsgo.JSONStringify(circular) })
	v, ok := tsgo.RecoverThrown(panicked)
	if !ok || tsgo.Get(v, tsgo.String("message")).IsUndefined() {
		t.Fatalf("circular JSON error = %v, %v", v, ok)
	}

	for _, bad := range []string{`{`, `[1,]`, `"unterminated`, `01`, `{"a":}`} {
		panicked = catchPanic(func() { tsgo.JSONParse(bad) })
		if _, ok := tsgo.RecoverThrown(panicked); !ok {
			t.Errorf("JSONParse(%q) should throw", bad)
		}
	}
}

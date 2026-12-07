package tsgo_test

import (
	"reflect"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestStringFromCharCode(t *testing.T) {
	empty := tsgo.StringFromCharCode()
	if empty.Kind() != tsgo.KindString || empty.GoString() != "" {
		t.Fatalf("String.fromCharCode() = %v, want empty string", empty)
	}

	v := tsgo.StringFromCharCode(
		tsgo.Number(65), tsgo.Number(0x1f600), tsgo.Number(-1), tsgo.Number(65536),
		tsgo.NaN, tsgo.Infinity, tsgo.Number(65.9), tsgo.String("66"), tsgo.Undefined,
	)
	want := []uint16{0x41, 0xf600, 0xffff, 0, 0, 0, 0x41, 0x42, 0}
	got := v.UTF16()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("String.fromCharCode units = %v, want %v", got, want)
	}

	pair := tsgo.StringFromCharCode(tsgo.Number(0xd83d), tsgo.Number(0xde00))
	if pair.GoString() != "😀" {
		t.Errorf("surrogate pair = %q, want 😀", pair.GoString())
	}
	lone := tsgo.StringFromCharCode(tsgo.Number(0xd800))
	if units := lone.UTF16(); len(units) != 1 || units[0] != 0xd800 {
		t.Errorf("lone surrogate units = %v, want [0xd800]", units)
	}
}

func TestJSONParseValueReviverOrderAndThis(t *testing.T) {
	var calls []string
	reviver := tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		key := tsgo.Arg(args, 0)
		value := tsgo.Arg(args, 1)
		if held := tsgo.Get(this, key); !tsgo.StrictEqual(held, value) {
			t.Errorf("reviver this[%q] = %v, want %v", key.GoString(), held, value)
		}
		label := value.GoString()
		switch value.Kind() {
		case tsgo.KindObject:
			label = "object"
		case tsgo.KindArray:
			label = "array"
		}
		calls = append(calls, key.GoString()+":"+label)
		if value.Kind() == tsgo.KindNumber {
			return tsgo.Number(value.ToNumber() * 2)
		}
		return value
	})

	result := tsgo.JSONParseValue(tsgo.String(`{"a":{"b":2,"c":[3,4]},"d":5}`), reviver)
	if got, want := tsgo.JSONStringify(result).GoString(), `{"a":{"b":4,"c":[6,8]},"d":10}`; got != want {
		t.Errorf("revived JSON = %s, want %s", got, want)
	}
	wantCalls := []string{"b:2", "0:3", "1:4", "c:array", "a:object", "d:5", ":object"}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("reviver calls = %v, want %v", calls, wantCalls)
	}
}

func TestJSONParseValueReviverDeletionAndRoot(t *testing.T) {
	drop := tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		switch tsgo.Arg(args, 0).GoString() {
		case "a", "0":
			return tsgo.Undefined
		}
		return tsgo.Arg(args, 1)
	})
	result := tsgo.JSONParseValue(tsgo.String(`{"a":1,"b":[2,3]}`), drop)
	if got, want := tsgo.JSONStringify(result).GoString(), `{"b":[null,3]}`; got != want {
		t.Errorf("deleted properties = %s, want %s", got, want)
	}
	array := tsgo.Get(result, tsgo.String("b")).Array()
	if array.Has(0) || array.Len() != 2 || array.Get(1).ToNumber() != 3 {
		t.Errorf("array after deletion: len=%d has0=%v", array.Len(), array.Has(0))
	}

	rootDelete := tsgo.JSONParseValue(tsgo.String(`{"a":1}`), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		if tsgo.Arg(args, 0).GoString() == "" {
			return tsgo.Undefined
		}
		return tsgo.Arg(args, 1)
	}))
	if !rootDelete.IsUndefined() {
		t.Errorf("deleting the root = %v, want undefined", rootDelete)
	}

	rootReplace := tsgo.JSONParseValue(tsgo.String(`{"a":1}`), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		if tsgo.Arg(args, 0).GoString() == "" {
			return tsgo.String("root")
		}
		return tsgo.Arg(args, 1)
	}))
	if got := rootReplace.GoString(); got != "root" {
		t.Errorf("replacing the root = %q, want root", got)
	}
}

func TestJSONParseValueNonFunctionReviverAndAdapter(t *testing.T) {
	text := `{"a":[1,2]}`
	plain := tsgo.JSONStringify(tsgo.JSONParse(text)).GoString()
	ignored := []tsgo.Value{
		tsgo.Undefined, tsgo.Null, tsgo.Bool(true), tsgo.Number(1),
		tsgo.String("fn"), tsgo.NewObject(), tsgo.NewArray(tsgo.Number(1)),
	}
	for _, reviver := range ignored {
		got := tsgo.JSONParseValue(tsgo.String(text), reviver)
		if s := tsgo.JSONStringify(got).GoString(); s != plain {
			t.Errorf("non-function reviver %v changed result to %s", reviver, s)
		}
	}
	if got := tsgo.JSONParseValueFunc(tsgo.String(text), tsgo.Number(0)); tsgo.JSONStringify(got).GoString() != plain {
		t.Errorf("JSONParseValueFunc without a reviver = %s", tsgo.JSONStringify(got).GoString())
	}

	double := tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		value := tsgo.Arg(args, 1)
		if value.Kind() == tsgo.KindNumber {
			return tsgo.Number(value.ToNumber() * 2)
		}
		return value
	})
	result := tsgo.JSONParseValueFunc(tsgo.String(text), double)
	if got, want := tsgo.JSONStringify(result).GoString(), `{"a":[2,4]}`; got != want {
		t.Errorf("JSONParseValueFunc with reviver = %s, want %s", got, want)
	}
}

func TestJSONParseValueReviverThrow(t *testing.T) {
	panicked := catchPanic(func() {
		tsgo.JSONParseValue(tsgo.String(`{"a":1}`), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
			tsgo.Throw(tsgo.String("boom"))
			return tsgo.Undefined
		}))
	})
	v, ok := tsgo.RecoverThrown(panicked)
	if !ok || v.GoString() != "boom" {
		t.Fatalf("reviver throw = %v, %v; want boom", v, ok)
	}
}

func TestConsoleWritersUseStderr(t *testing.T) {
	args := []tsgo.Value{tsgo.String("a"), tsgo.Number(1), tsgo.Null, tsgo.Bool(false)}
	writers := []struct {
		name string
		fn   func(...tsgo.Value) tsgo.Value
	}{
		{"error", tsgo.ConsoleError},
		{"warn", tsgo.ConsoleWarn},
		{"info", tsgo.ConsoleInfo},
	}
	for _, w := range writers {
		var ret tsgo.Value
		errOut := captureOutput(t, true, func() { ret = w.fn(args...) })
		if errOut != "a 1 null false\n" {
			t.Errorf("console.%s stderr = %q, want %q", w.name, errOut, "a 1 null false\n")
		}
		if !ret.IsUndefined() {
			t.Errorf("console.%s returned %v, want undefined", w.name, ret)
		}
		if stdout := captureOutput(t, false, func() { w.fn(args...) }); stdout != "" {
			t.Errorf("console.%s wrote to stdout: %q", w.name, stdout)
		}
	}

	if out := captureOutput(t, true, func() { tsgo.ConsoleError() }); out != "\n" {
		t.Errorf("console.error() stderr = %q, want newline", out)
	}
	if out := captureOutput(t, false, func() { tsgo.Print(args...) }); out != "a 1 null false\n" {
		t.Errorf("Print stdout = %q", out)
	}
}

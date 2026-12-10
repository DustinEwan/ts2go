package tsgo_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestPrimitiveKindsAndCoercion(t *testing.T) {
	if tsgo.Undefined.Kind() != tsgo.KindUndefined || !tsgo.Undefined.IsUndefined() {
		t.Fatal("undefined kind")
	}
	if tsgo.Null.Kind() != tsgo.KindNull || !tsgo.Null.IsNull() {
		t.Fatal("null kind")
	}
	if tsgo.Number(1).Kind() != tsgo.KindNumber || tsgo.Bool(true).Kind() != tsgo.KindBoolean ||
		tsgo.String("x").Kind() != tsgo.KindString {
		t.Fatal("primitive kinds")
	}
	if tsgo.NewObject().Kind() != tsgo.KindObject || tsgo.NewArray().Kind() != tsgo.KindArray ||
		tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Undefined }).Kind() != tsgo.KindFunction {
		t.Fatal("object-like kinds")
	}
	if !math.IsNaN(tsgo.Undefined.ToNumber()) || tsgo.Null.ToNumber() != 0 {
		t.Fatal("undefined/null ToNumber")
	}
	if !tsgo.Truthy(tsgo.String("x")) || tsgo.Truthy(tsgo.String("")) || tsgo.Truthy(tsgo.Number(math.NaN())) ||
		tsgo.Truthy(tsgo.Number(-0.0)) || !tsgo.Truthy(tsgo.NewObject()) {
		t.Fatal("truthiness")
	}
	if tsgo.Number(math.NaN()).ToStringValue().GoString() != "NaN" ||
		tsgo.Number(math.Inf(-1)).ToStringValue().GoString() != "-Infinity" ||
		tsgo.Null.ToStringValue().GoString() != "null" ||
		tsgo.Undefined.ToStringValue().GoString() != "undefined" ||
		tsgo.Bool(false).ToStringValue().GoString() != "false" {
		t.Fatal("ToStringValue for primitives")
	}
	if tsgo.TypeOf(tsgo.Null).GoString() != "object" || tsgo.TypeOf(tsgo.Undefined).GoString() != "undefined" ||
		tsgo.TypeOf(tsgo.String("x")).GoString() != "string" ||
		tsgo.TypeOf(tsgo.NewArray()).GoString() != "object" ||
		tsgo.TypeOf(tsgo.Native(func(args ...tsgo.Value) tsgo.Value { return tsgo.Undefined })).GoString() != "function" {
		t.Fatal("typeof")
	}
}

func TestStringToNumberAndJSNumberFormat(t *testing.T) {
	cases := []struct {
		text string
		want float64
	}{
		{" 42 ", 42},
		{"", 0},
		{"0x10", 16},
		{"-0b101", -5},
		{"0o17", 15},
		{"1e2", 100},
		{".5", 0.5},
		{"5.", 5},
		{"Infinity", math.Inf(1)},
		{"-Infinity", math.Inf(-1)},
		{"1_0", math.NaN()},
		{"0x1p2", math.NaN()},
		{"12abc", math.NaN()},
	}
	for _, tc := range cases {
		got := tsgo.String(tc.text).ToNumber()
		if math.IsNaN(tc.want) {
			if !math.IsNaN(got) {
				t.Errorf("Number(%q) = %v, want NaN", tc.text, got)
			}
			continue
		}
		if got != tc.want {
			t.Errorf("Number(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
	if n := tsgo.String("-0").ToNumber(); n != 0 || !math.Signbit(n) {
		t.Error(`Number("-0") must preserve negative zero`)
	}

	formatted := []struct {
		n    float64
		want string
	}{
		{0, "0"},
		{-0.0, "0"},
		{1e21, "1e+21"},
		{1e20, "100000000000000000000"},
		{1e-7, "1e-7"},
		{1e-6, "0.000001"},
		{1.25, "1.25"},
		{math.Inf(1), "Infinity"},
	}
	for _, tc := range formatted {
		if got := tsgo.Number(tc.n).ToStringValue().GoString(); got != tc.want {
			t.Errorf("String(%v) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestInt32AndUint32Conversions(t *testing.T) {
	if got := tsgo.Number(-1).ToUint32(); got != 4294967295 {
		t.Errorf("ToUint32(-1) = %d", got)
	}
	if got := tsgo.Number(-1).ToInt32(); got != -1 {
		t.Errorf("ToInt32(-1) = %d", got)
	}
	if got := tsgo.Number(4294967296).ToInt32(); got != 0 {
		t.Errorf("ToInt32(2^32) = %d", got)
	}
	if got := tsgo.Number(4294967297).ToUint32(); got != 1 {
		t.Errorf("ToUint32(2^32+1) = %d", got)
	}
	if got := tsgo.String("x").ToUint32(); got != 0 {
		t.Errorf("ToUint32(NaN) = %d", got)
	}
	if got := tsgo.Number(math.Inf(1)).ToInt32(); got != 0 {
		t.Errorf("ToInt32(Infinity) = %d", got)
	}
}

func TestArithmeticAndSpecialNumbers(t *testing.T) {
	if got := tsgo.Add(tsgo.String("a"), tsgo.Number(1)).GoString(); got != "a1" {
		t.Errorf("string addition = %q", got)
	}
	if got := tsgo.Add(tsgo.Number(1), tsgo.String("2")).GoString(); got != "12" {
		t.Errorf("numeric-string addition = %q", got)
	}
	if got := tsgo.Subtract(tsgo.String("5"), tsgo.Number(2)).ToNumber(); got != 3 {
		t.Errorf("subtract = %v", got)
	}
	if got := tsgo.Multiply(tsgo.String("3"), tsgo.String("4")).ToNumber(); got != 12 {
		t.Errorf("multiply = %v", got)
	}
	if got := tsgo.Divide(tsgo.Number(1), tsgo.Number(0)).ToNumber(); !math.IsInf(got, 1) {
		t.Errorf("1/0 = %v", got)
	}
	if got := tsgo.Divide(tsgo.Number(0), tsgo.Number(0)).ToNumber(); !math.IsNaN(got) {
		t.Errorf("0/0 = %v", got)
	}
	if got := tsgo.Modulo(tsgo.Number(-7), tsgo.Number(3)).ToNumber(); got != -1 {
		t.Errorf("-7 %% 3 = %v", got)
	}
	if got := tsgo.Modulo(tsgo.Number(7), tsgo.Number(-3)).ToNumber(); got != 1 {
		t.Errorf("7 %% -3 = %v", got)
	}
	if got := tsgo.Power(tsgo.Number(2), tsgo.Number(10)).ToNumber(); got != 1024 {
		t.Errorf("2 ** 10 = %v", got)
	}
	if got := tsgo.UnaryMinus(tsgo.String("0")).ToNumber(); got != 0 || !math.Signbit(got) {
		t.Error("unary minus must preserve negative zero")
	}
	if got := tsgo.UnaryPlus(tsgo.String("0x10")).ToNumber(); got != 16 {
		t.Errorf("unary plus = %v", got)
	}
}

func TestBitwiseOperations(t *testing.T) {
	if got := tsgo.BitAnd(tsgo.Number(5), tsgo.Number(3)).ToNumber(); got != 1 {
		t.Errorf("5 & 3 = %v", got)
	}
	if got := tsgo.BitOr(tsgo.Number(5), tsgo.Number(3)).ToNumber(); got != 7 {
		t.Errorf("5 | 3 = %v", got)
	}
	if got := tsgo.BitXor(tsgo.Number(5), tsgo.Number(3)).ToNumber(); got != 6 {
		t.Errorf("5 ^ 3 = %v", got)
	}
	if got := tsgo.BitNot(tsgo.Number(0)).ToNumber(); got != -1 {
		t.Errorf("~0 = %v", got)
	}
	if got := tsgo.LeftShift(tsgo.Number(1), tsgo.Number(33)).ToNumber(); got != 2 {
		t.Errorf("1 << 33 = %v", got)
	}
	if got := tsgo.RightShift(tsgo.Number(-8), tsgo.Number(1)).ToNumber(); got != -4 {
		t.Errorf("-8 >> 1 = %v", got)
	}
	if got := tsgo.UnsignedRightShift(tsgo.Number(-1), tsgo.Number(0)).ToNumber(); got != 4294967295 {
		t.Errorf("-1 >>> 0 = %v", got)
	}
	if got := tsgo.UnsignedRightShift(tsgo.Number(-8), tsgo.Number(34)).ToNumber(); got != 1073741822 {
		t.Errorf("-8 >>> 34 = %v", got)
	}
	if got := tsgo.BitAnd(tsgo.Number(-1), tsgo.Number(4294967295)).ToNumber(); got != -1 {
		t.Errorf("-1 & 2^32-1 = %v", got)
	}
}

func TestEqualityAndObjectPrimitives(t *testing.T) {
	if !tsgo.StrictEqual(tsgo.Number(0), tsgo.Number(-0)) || tsgo.StrictEqual(tsgo.Number(math.NaN()), tsgo.Number(math.NaN())) {
		t.Fatal("strict number equality")
	}
	if !tsgo.LooseEqual(tsgo.Null, tsgo.Undefined) || !tsgo.LooseEqual(tsgo.Number(5), tsgo.String("5")) ||
		!tsgo.LooseEqual(tsgo.Bool(false), tsgo.String("")) || !tsgo.LooseEqual(tsgo.Number(0), tsgo.String("")) ||
		!tsgo.LooseEqual(tsgo.Bool(true), tsgo.Number(1)) || tsgo.LooseEqual(tsgo.Null, tsgo.Number(0)) {
		t.Fatal("abstract equality")
	}
	if !tsgo.NotLooseEqual(tsgo.String("1"), tsgo.String("2")) || !tsgo.NotStrictEqual(tsgo.Undefined, tsgo.Null) ||
		!tsgo.Not(tsgo.String("")) || tsgo.Not(tsgo.Number(1)) {
		t.Fatal("negated comparisons")
	}

	obj := tsgo.NewObject()
	obj.Object().Set(tsgo.String("valueOf"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(3)
	}))
	if !tsgo.LooseEqual(obj, tsgo.String("3")) || tsgo.Add(obj, tsgo.Number(2)).ToNumber() != 5 ||
		tsgo.Add(obj, tsgo.String("x")).GoString() != "3x" {
		t.Fatal("object ToPrimitive via valueOf")
	}

	obj2 := tsgo.NewObject()
	obj2.Object().Set(tsgo.String("valueOf"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value { return this }))
	obj2.Object().Set(tsgo.String("toString"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(7)
	}))
	if obj2.ToNumber() != 7 || obj2.ToStringValue().GoString() != "7" {
		t.Fatal("fallback from valueOf to toString")
	}

	a := tsgo.NewArray()
	b := tsgo.NewArray()
	if !tsgo.StrictEqual(a, a) || tsgo.StrictEqual(a, b) {
		t.Fatal("object identity equality")
	}
}

func TestUTF16StringSemantics(t *testing.T) {
	s := tsgo.String("a😀b")
	units := s.UTF16()
	want := []uint16{0x61, 0xd83d, 0xde00, 0x62}
	if !reflect.DeepEqual(units, want) {
		t.Fatalf("UTF16 = %v, want %v", units, want)
	}
	if tsgo.Length(s) != 4 {
		t.Errorf("Length = %d, want 4 UTF-16 units", tsgo.Length(s))
	}
	if got := tsgo.Get(s, tsgo.Number(1)).UTF16(); !reflect.DeepEqual(got, []uint16{0xd83d}) {
		t.Errorf("index 1 = %v", got)
	}
	if got := tsgo.Get(s, tsgo.String("2")).UTF16(); !reflect.DeepEqual(got, []uint16{0xde00}) {
		t.Errorf("index 2 = %v", got)
	}
	if got := tsgo.CallMethod(s, "slice", tsgo.Number(1), tsgo.Number(3)).UTF16(); !reflect.DeepEqual(got, []uint16{0xd83d, 0xde00}) {
		t.Errorf("slice = %v", got)
	}
	if got := tsgo.Add(tsgo.StringFromUTF16([]uint16{0xd800}), tsgo.StringFromUTF16([]uint16{0xdc00})).UTF16(); !reflect.DeepEqual(got, []uint16{0xd800, 0xdc00}) {
		t.Errorf("concatenated surrogates = %v", got)
	}

	lone := tsgo.StringFromUTF16([]uint16{0xd800})
	if lone.GoString() != "\ufffd" || lone.UTF16()[0] != 0xd800 || tsgo.Length(lone) != 1 {
		t.Fatal("lone surrogate GoString/UTF16 mismatch")
	}
	if got := tsgo.String(string([]byte{0xed, 0xa0, 0x80})).UTF16(); !reflect.DeepEqual(got, []uint16{0xd800}) {
		t.Fatalf("WTF-8 surrogate conversion = %v", got)
	}
	if got := tsgo.CallMethod(tsgo.String("a,b"), "split", tsgo.String(",")).Kind(); got != tsgo.KindArray ||
		tsgo.Length(tsgo.CallMethod(tsgo.String("a,b"), "split", tsgo.String(","))) != 2 {
		t.Fatal("split without a limit must return all parts")
	}
	if got := tsgo.CallMethod(tsgo.String("abc"), "replace", tsgo.String("b"), tsgo.String("<$&>")).GoString(); got != "a<b>c" {
		t.Errorf("replace = %q", got)
	}
	if got := tsgo.CallMethod(tsgo.String("$$&"), "replace", tsgo.String("&"), tsgo.String("$$&")).GoString(); got != "$$$&" {
		t.Errorf("replace $$ = %q", got)
	}
	if got := tsgo.CallMethod(tsgo.String("x"), "replace", tsgo.String("x"), tsgo.String("$$")).GoString(); got != "$" {
		t.Errorf("replace $$ only = %q", got)
	}
	if got := tsgo.CallMethod(lone, "charCodeAt", tsgo.Number(0)).ToNumber(); got != 0xd800 {
		t.Errorf("charCodeAt = %v", got)
	}
	if got := tsgo.CallMethod(tsgo.String("ab"), "charAt", tsgo.Number(-1)).GoString(); got != "" {
		t.Errorf("charAt(-1) = %q", got)
	}
	if got := tsgo.CallMethod(tsgo.String("a😀"), "codePointAt", tsgo.Number(1)).ToNumber(); got != 0x1f600 {
		t.Errorf("codePointAt = %v", got)
	}
}

func TestSparseArraysAndArrayMethods(t *testing.T) {
	a := tsgo.NewArray(tsgo.Undefined, tsgo.Number(2), tsgo.Undefined)
	if tsgo.Length(a) != 3 || !tsgo.Get(a, tsgo.Number(0)).IsUndefined() || tsgo.Get(a, tsgo.Number(1)).ToNumber() != 2 {
		t.Fatal("sparse array length/indexing")
	}
	a.Array().Set(5, tsgo.Number(6))
	if tsgo.Length(a) != 6 || !tsgo.Get(a, tsgo.Number(4)).IsUndefined() || tsgo.Get(a, tsgo.Number(5)).ToNumber() != 6 {
		t.Fatal("setting a high index must extend length and leave holes")
	}
	a.Array().Delete(5)
	if tsgo.Length(a) != 6 || !tsgo.Get(a, tsgo.Number(5)).IsUndefined() {
		t.Fatal("delete must leave a hole")
	}
	a.Array().SetLength(2)
	if tsgo.Length(a) != 2 || !tsgo.Get(a, tsgo.Number(2)).IsUndefined() {
		t.Fatal("SetLength truncation")
	}
	if tsgo.Get(a, tsgo.String("length")).ToNumber() != 2 {
		t.Fatal("array length property")
	}

	b := tsgo.NewArray(tsgo.Number(1), tsgo.Undefined, tsgo.Number(3))
	if got := tsgo.CallMethod(b, "join", tsgo.String("-")).GoString(); got != "1--3" {
		t.Errorf("join = %q", got)
	}
	if got := tsgo.CallMethod(b, "push", tsgo.Number(4)).ToNumber(); got != 4 || tsgo.Length(b) != 4 {
		t.Errorf("push = %v", got)
	}
	if got := tsgo.CallMethod(b, "pop").ToNumber(); got != 4 || tsgo.Length(b) != 3 {
		t.Errorf("pop = %v", got)
	}
	if got := tsgo.CallMethod(b, "shift").ToNumber(); got != 1 || tsgo.Length(b) != 2 {
		t.Errorf("shift = %v", got)
	}
	if got := tsgo.CallMethod(b, "unshift", tsgo.Number(0)).ToNumber(); got != 3 || tsgo.Get(b, tsgo.Number(0)).ToNumber() != 0 {
		t.Errorf("unshift = %v", got)
	}
	if got := tsgo.CallMethod(b, "indexOf", tsgo.Number(3)).ToNumber(); got != 2 {
		t.Errorf("indexOf = %v", got)
	}
	mapped := tsgo.CallMethod(b, "map", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		return tsgo.Multiply(tsgo.Arg(args, 0), tsgo.Number(2))
	}))
	if tsgo.Get(mapped, tsgo.Number(2)).ToNumber() != 6 || !tsgo.Get(mapped, tsgo.Number(1)).IsUndefined() {
		t.Fatal("map must preserve holes")
	}
	withNaN := tsgo.NewArray(tsgo.NaN)
	if !tsgo.Truthy(tsgo.CallMethod(withNaN, "includes", tsgo.NaN)) ||
		tsgo.CallMethod(withNaN, "indexOf", tsgo.NaN).ToNumber() != -1 {
		t.Fatal("includes uses SameValueZero while indexOf uses strict equality")
	}
	if !tsgo.IsArray(b) || tsgo.IsArray(tsgo.NewObject()) {
		t.Fatal("IsArray")
	}
}

func TestNewArrayFromLength(t *testing.T) {
	// A single numeric argument sets the length; every index is a hole.
	a := tsgo.NewArrayFromLength(tsgo.Number(3))
	if !tsgo.IsArray(a) || tsgo.Get(a, tsgo.String("length")).ToNumber() != 3 {
		t.Fatalf("new Array(3) length = %v", tsgo.Get(a, tsgo.String("length")).ToNumber())
	}
	for i := 0; i < 3; i++ {
		if v := tsgo.Get(a, tsgo.Number(float64(i))); !v.IsUndefined() {
			t.Fatalf("new Array(3)[%d] = %v, want hole", i, v)
		}
	}
	// Multiple or non-numeric arguments behave like an array literal.
	b := tsgo.NewArrayFromLength(tsgo.Number(1), tsgo.Number(2))
	if tsgo.Get(b, tsgo.String("length")).ToNumber() != 2 || tsgo.Get(b, tsgo.Number(0)).ToNumber() != 1 {
		t.Fatalf("new Array(1,2) = %v", b)
	}
	c := tsgo.NewArrayFromLength(tsgo.String("x"))
	if tsgo.Get(c, tsgo.String("length")).ToNumber() != 1 || tsgo.Get(c, tsgo.Number(0)).GoString() != "x" {
		t.Fatalf("new Array('x') = %v", c)
	}
	// Invalid lengths fall back to literal semantics rather than panicking.
	d := tsgo.NewArrayFromLength(tsgo.Number(-1))
	if tsgo.Get(d, tsgo.String("length")).ToNumber() != 1 {
		t.Fatalf("new Array(-1) = %v", d)
	}
	// fill on a length-built array works like JS.
	e := tsgo.NewArrayFromLength(tsgo.Number(2))
	filled := tsgo.CallMethod(e, "fill", tsgo.Number(7))
	if tsgo.Get(filled, tsgo.Number(1)).ToNumber() != 7 {
		t.Fatalf("fill = %v", filled)
	}
}

func TestObjectPropertyOrderAndMutation(t *testing.T) {
	o := tsgo.NewObject()
	tsgo.Set(o, tsgo.String("b"), tsgo.Number(1))
	tsgo.Set(o, tsgo.String("2"), tsgo.Number(2))
	tsgo.Set(o, tsgo.String("10"), tsgo.Number(10))
	tsgo.Set(o, tsgo.String("a"), tsgo.Number(4))
	tsgo.Set(o, tsgo.String("01"), tsgo.Number(5))
	wantKeys := []string{"2", "10", "b", "a", "01"}
	keys := o.Object().Keys()
	if len(keys) != len(wantKeys) {
		t.Fatalf("keys = %v", keys)
	}
	for i, k := range wantKeys {
		if keys[i].GoString() != k {
			t.Errorf("key %d = %q, want %q", i, keys[i].GoString(), k)
		}
	}
	tsgo.Set(o, tsgo.String("b"), tsgo.Bool(true))
	if got := o.Object().Keys()[2].GoString(); got != "b" || !tsgo.Truthy(tsgo.Get(o, tsgo.String("b"))) {
		t.Fatal("updating an existing key must preserve its position")
	}
	if !tsgo.Delete(o, tsgo.String("10")) || tsgo.Delete(o, tsgo.String("missing")) {
		t.Fatal("Delete return values")
	}
	if !tsgo.Get(o, tsgo.String("missing")).IsUndefined() || o.Object().Len() != 4 {
		t.Fatal("Delete effects")
	}
	if !tsgo.Truthy(tsgo.CallMethod(o, "hasOwnProperty", tsgo.String("b"))) ||
		tsgo.Truthy(tsgo.CallMethod(o, "hasOwnProperty", tsgo.String("missing"))) {
		t.Fatal("hasOwnProperty")
	}
	if got := tsgo.Get(o, tsgo.String("toString")).Kind(); got != tsgo.KindFunction {
		t.Fatal("builtin method lookup")
	}
}

func TestBooleanGlobalFunctionValue(t *testing.T) {
	if !tsgo.Truthy(tsgo.Call(tsgo.Boolean, tsgo.String("x"))) {
		t.Fatal("Boolean('x') should be truthy")
	}
	if tsgo.Truthy(tsgo.Call(tsgo.Boolean, tsgo.String(""))) {
		t.Fatal("Boolean('') should be falsy")
	}
}

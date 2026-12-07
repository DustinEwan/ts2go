package tsgo_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// builtinJSPrelude renders values in a form the Go runtime can reproduce
// exactly: arrays keep a marker for holes, and strings are shown as UTF-16
// code-unit lists where surrogate identity matters.
const builtinJSPrelude = `
const U = (s) => {
  const out = [];
  for (let i = 0; i < s.length; i++) out.push(s.charCodeAt(i));
  return out.join(",");
};
const A = (v) => {
  if (Array.isArray(v)) {
    const parts = [];
    for (let i = 0; i < v.length; i++) {
      parts.push(Object.prototype.hasOwnProperty.call(v, i) ? A(v[i]) : "<hole>");
    }
    return "[" + parts.join(",") + "]";
  }
  if (typeof v === "string") return JSON.stringify(v);
  return String(v);
};
const AH = (v) => {
  if (!Array.isArray(v)) return A(v);
  const parts = [];
  for (let i = 0; i < v.length; i++) {
    parts.push(Object.prototype.hasOwnProperty.call(v, i) && v[i] !== undefined ? A(v[i]) : "<hole>");
  }
  return "[" + parts.join(",") + "]";
};
const AU = (v) => {
  if (!Array.isArray(v)) return A(v);
  const parts = [];
  for (let i = 0; i < v.length; i++) {
    parts.push(Object.prototype.hasOwnProperty.call(v, i) && v[i] !== undefined ? A(v[i]) : "undefined");
  }
  return "[" + parts.join(",") + "]";
};
`

func num(v float64) tsgo.Value { return tsgo.Number(v) }
func str(v string) tsgo.Value  { return tsgo.String(v) }
func utf16(units ...uint16) tsgo.Value {
	return tsgo.StringFromUTF16(units)
}

func method(v tsgo.Value, name string, args ...tsgo.Value) tsgo.Value {
	return tsgo.CallMethod(v, name, args...)
}

func unitList(v tsgo.Value) string {
	parts := make([]string, 0, len(v.UTF16()))
	for _, u := range v.UTF16() {
		parts = append(parts, strconv.Itoa(int(u)))
	}
	return strings.Join(parts, ",")
}

func unitListValue(v tsgo.Value) tsgo.Value { return str(unitList(v)) }

func renderGoValue(v tsgo.Value) string {
	switch v.Kind() {
	case tsgo.KindArray:
		return renderGoArray(v)
	case tsgo.KindString:
		return tsgo.JSONStringify(v).GoString()
	default:
		return v.ToStringValue().GoString()
	}
}

func renderGoArray(v tsgo.Value) string { return renderGoArrayAs(v, "<hole>") }

func renderGoArrayAs(v tsgo.Value, missing string) string {
	a := v.Array()
	parts := make([]string, a.Len())
	for i := 0; i < a.Len(); i++ {
		if a.Has(i) {
			parts[i] = renderGoValue(a.Get(i))
		} else {
			parts[i] = missing
		}
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func goLines(values ...string) string {
	return strings.Join(values, "\n") + "\n"
}

func tagCallback(f func(tag string, args []tsgo.Value) tsgo.Value) tsgo.Value {
	return tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return f(tsgo.Get(this, str("tag")).GoString(), args)
	})
}

func TestBuiltinsDifferentialAgainstNode(t *testing.T) {
	tests := []struct {
		name   string
		script string
		goOut  func() string
	}{
		{
			name: "string-at-code-point-surrogates",
			script: `
const s = "a\u{1f4a9}b";
for (const i of [-1, -2, -3, 0, 1, NaN, Infinity, -Infinity, 1.7]) console.log(s.at(i) === undefined ? "undefined" : U(s.at(i)));
for (const i of [1, 2, 3, -1, Infinity]) console.log(String(s.codePointAt(i)));
console.log(String("\ud800a".codePointAt(0)));
console.log(String("\udc00a".codePointAt(0)));
console.log(String("\ud800\udc00".codePointAt(0)));
`,
			goOut: func() string {
				s := utf16('a', 0xd83d, 0xdca9, 'b')
				out := []string{}
				for _, i := range []float64{-1, -2, -3, 0, 1, mathNaN, mathInf, -mathInf, 1.7} {
					got := method(s, "at", num(i))
					if got.IsUndefined() {
						out = append(out, "undefined")
					} else {
						out = append(out, unitList(got))
					}
				}
				for _, i := range []float64{1, 2, 3, -1, mathInf} {
					out = append(out, method(s, "codePointAt", num(i)).ToStringValue().GoString())
				}
				out = append(out,
					method(utf16(0xd800, 'a'), "codePointAt", num(0)).ToStringValue().GoString(),
					method(utf16(0xdc00, 'a'), "codePointAt", num(0)).ToStringValue().GoString(),
					method(utf16(0xd800, 0xdc00), "codePointAt", num(0)).ToStringValue().GoString(),
				)
				return goLines(out...)
			},
		},
		{
			name: "string-replace-expansions",
			script: "const source = \"\\ud800a\\u{1f4a9}b\";\n" +
				"console.log(U(source.replace(\"a\", \"[$&|$`|$'|$|$1|$<x>]\")));\n" +
				"console.log(U(source.replace(\"a\", (m, i, all) => U(m) + \":\" + i + \":\" + U(all))));\n" +
				"console.log(U(\"\\ud800\".replace(\"\\ud800\", \"$\\udc00&\")));\n" +
				"console.log(U(\"aaa\".replace(\"a\", \"$&$&\")));\n" +
				"console.log(U(\"abc\".replace(\"z\", \"Q\")));\n",
			goOut: func() string {
				source := utf16(0xd800, 'a', 0xd83d, 0xdca9, 'b')
				replCallback := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Add(
						tsgo.Add(
							tsgo.Add(unitListValue(tsgo.Arg(args, 0)), str(":")),
							tsgo.Arg(args, 1).ToStringValue(),
						),
						tsgo.Add(str(":"), unitListValue(tsgo.Arg(args, 2))),
					)
				})
				return goLines(
					unitList(method(source, "replace", str("a"), str("[$&|$`|$'|$|$1|$<x>]"))),
					unitList(method(source, "replace", str("a"), replCallback)),
					unitList(method(utf16(0xd800), "replace", utf16(0xd800), utf16('$', 0xdc00, '&'))),
					unitList(method(str("aaa"), "replace", str("a"), str("$&$&"))),
					unitList(method(str("abc"), "replace", str("z"), str("Q"))),
				)
			},
		},
		{
			name: "string-pad-start-end",
			script: `
console.log(U("abc".padStart(8, "\ud800\udc00x")));
console.log(U("abc".padEnd(8, "\ud800\udc00x")));
console.log(U("abc".padStart(3, "0")));
console.log(U("abc".padStart(5, "")));
console.log(U("abc".padStart(NaN, "0")));
console.log(U("abc".padEnd(-4, "0")));
console.log(U("abc".padStart(5.9, "0")));
console.log(U("abc".padEnd(5)));
`,
			goOut: func() string {
				s := str("abc")
				pad := utf16(0xd800, 0xdc00, 'x')
				return goLines(
					unitList(method(s, "padStart", num(8), pad)),
					unitList(method(s, "padEnd", num(8), pad)),
					unitList(method(s, "padStart", num(3), str("0"))),
					unitList(method(s, "padStart", num(5), str(""))),
					unitList(method(s, "padStart", num(mathNaN), str("0"))),
					unitList(method(s, "padEnd", num(-4), str("0"))),
					unitList(method(s, "padStart", num(5.9), str("0"))),
					unitList(method(s, "padEnd", num(5))),
				)
			},
		},
		{
			name: "string-clamping-nan-infinity",
			script: `
console.log("abcd".substring(1, undefined));
console.log("abcd".substring(undefined, 2));
console.log("abcd".substring(-1, 3));
console.log("abcd".substring(Infinity, -Infinity));
console.log("abcd".slice(-Infinity, Infinity));
console.log("abcd".slice(Infinity, -Infinity));
console.log("abcd".substr(-2, NaN));
console.log("abcd".substr(2, Infinity));
console.log(String("abc".lastIndexOf("", -4)));
console.log(String("abc".lastIndexOf("", 5)));
console.log(String("abc".lastIndexOf("b", Infinity)));
console.log(String("abc".indexOf("", Infinity)));
console.log(String("abc".indexOf("b", -Infinity)));
console.log(String("ab".repeat(NaN)));
console.log(String("ab".repeat(2.9)));
console.log(U("ab".repeat(0)));
console.log(String("abc".includes("b", -Infinity)));
console.log(String("abc".startsWith("a", NaN)));
console.log(String("abc".endsWith("c", Infinity)));
`,
			goOut: func() string {
				s := str("abcd")
				abc := str("abc")
				return goLines(
					method(s, "substring", num(1), tsgo.Undefined).GoString(),
					method(s, "substring", tsgo.Undefined, num(2)).GoString(),
					method(s, "substring", num(-1), num(3)).GoString(),
					method(s, "substring", num(mathInf), num(-mathInf)).GoString(),
					method(s, "slice", num(-mathInf), num(mathInf)).GoString(),
					method(s, "slice", num(mathInf), num(-mathInf)).GoString(),
					method(s, "substr", num(-2), num(mathNaN)).GoString(),
					method(s, "substr", num(2), num(mathInf)).GoString(),
					method(abc, "lastIndexOf", str(""), num(-4)).ToStringValue().GoString(),
					method(abc, "lastIndexOf", str(""), num(5)).ToStringValue().GoString(),
					method(abc, "lastIndexOf", str("b"), num(mathInf)).ToStringValue().GoString(),
					method(abc, "indexOf", str(""), num(mathInf)).ToStringValue().GoString(),
					method(abc, "indexOf", str("b"), num(-mathInf)).ToStringValue().GoString(),
					method(str("ab"), "repeat", num(mathNaN)).ToStringValue().GoString(),
					method(str("ab"), "repeat", num(2.9)).ToStringValue().GoString(),
					unitList(method(str("ab"), "repeat", num(0))),
					method(abc, "includes", str("b"), num(-mathInf)).ToStringValue().GoString(),
					method(abc, "startsWith", str("a"), num(mathNaN)).ToStringValue().GoString(),
					method(abc, "endsWith", str("c"), num(mathInf)).ToStringValue().GoString(),
				)
			},
		},
		{
			name: "string-other-methods",
			script: `
console.log(U("abc".charAt(-1)));
console.log(U("abc".charAt(1.9)));
console.log(String("abc".charCodeAt(Infinity)));
console.log(A("a,b,c".split(",", 2)));
console.log(A("a,b,c".split("")));
console.log(A("a,b,c".split()));
console.log(U("ab".concat("c", 1)));
console.log(U("  hi  ".trim()));
console.log(U("  hi  ".trimStart()));
console.log(U("  hi  ".trimEnd()));
console.log(U("AbC".toLowerCase()));
console.log(U("AbC".toUpperCase()));
console.log(U("AbC".toLocaleLowerCase()));
console.log(U("AbC".toLocaleUpperCase()));
console.log(U("abc".valueOf()));
console.log(U("abc".toString()));
console.log(U("aXa".replace("X", "y")));
`,
			goOut: func() string {
				return goLines(
					unitList(method(str("abc"), "charAt", num(-1))),
					unitList(method(str("abc"), "charAt", num(1.9))),
					method(str("abc"), "charCodeAt", num(mathInf)).ToStringValue().GoString(),
					renderGoValue(method(str("a,b,c"), "split", str(","), num(2))),
					renderGoValue(method(str("a,b,c"), "split", str(""))),
					renderGoValue(method(str("a,b,c"), "split")),
					unitList(method(str("ab"), "concat", str("c"), num(1))),
					unitList(method(str("  hi  "), "trim")),
					unitList(method(str("  hi  "), "trimStart")),
					unitList(method(str("  hi  "), "trimEnd")),
					unitList(method(str("AbC"), "toLowerCase")),
					unitList(method(str("AbC"), "toUpperCase")),
					unitList(method(str("AbC"), "toLocaleLowerCase")),
					unitList(method(str("AbC"), "toLocaleUpperCase")),
					unitList(method(str("abc"), "valueOf")),
					unitList(method(str("abc"), "toString")),
					unitList(method(str("aXa"), "replace", str("X"), str("y"))),
				)
			},
		},
		{
			name: "array-at-holes-and-basics",
			script: `
const a = [10, 20, 30];
for (const i of [-1, -4, NaN, Infinity, -Infinity, 1.7]) console.log(String(a.at(i)));
console.log(A([1,,3].at(1)));
console.log(A([1,,3].slice(-2)));
console.log(A([1,,3].concat([4,,5])));
console.log(A([1,,3].reverse()));
console.log(String([1,,3].join("-")));
console.log(String([1,,3].indexOf(3, -Infinity)));
console.log(String([1,,3].lastIndexOf(3, Infinity)));
console.log(String([1,,3].includes(undefined)));
console.log(String([1,,3].indexOf(undefined)));
console.log(A([1,,3].map((v) => v * 2)));
console.log(A([1,,3].filter(() => true)));
console.log(String([1,,3].some((v) => v === 3)));
console.log(String([1,,3].every((v) => v < 4)));
console.log(String([1,,3].find((v) => v > 1)));
console.log(String([1,,3].findIndex((v) => v > 1)));
`,
			goOut: func() string {
				a := tsgo.NewArray(num(10), num(20), num(30))
				sparse := func() tsgo.Value {
					return tsgo.NewArray(num(1), tsgo.Undefined, num(3))
				}
				times2 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Multiply(tsgo.Arg(args, 0), num(2))
				})
				always := tsgo.Func(func(_ tsgo.Value, _ ...tsgo.Value) tsgo.Value { return tsgo.Bool(true) })
				eq3 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(tsgo.Arg(args, 0), num(3)))
				})
				lt4 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.Less(tsgo.Arg(args, 0), num(4)))
				})
				gt1 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.Greater(tsgo.Arg(args, 0), num(1)))
				})
				out := []string{}
				for _, i := range []float64{-1, -4, mathNaN, mathInf, -mathInf, 1.7} {
					out = append(out, method(a, "at", num(i)).ToStringValue().GoString())
				}
				out = append(out,
					renderGoValue(method(sparse(), "at", num(1))),
					renderGoValue(method(sparse(), "slice", num(-2))),
					renderGoValue(method(sparse(), "concat", tsgo.NewArray(num(4), tsgo.Undefined, num(5)))),
					renderGoValue(method(sparse(), "reverse")),
					method(sparse(), "join", str("-")).GoString(),
					method(sparse(), "indexOf", num(3), num(-mathInf)).ToStringValue().GoString(),
					method(sparse(), "lastIndexOf", num(3), num(mathInf)).ToStringValue().GoString(),
					method(sparse(), "includes", tsgo.Undefined).ToStringValue().GoString(),
					method(sparse(), "indexOf", tsgo.Undefined).ToStringValue().GoString(),
					renderGoValue(method(sparse(), "map", times2)),
					renderGoValue(method(sparse(), "filter", always)),
					method(sparse(), "some", eq3).ToStringValue().GoString(),
					method(sparse(), "every", lt4).ToStringValue().GoString(),
					method(sparse(), "find", gt1).ToStringValue().GoString(),
					method(sparse(), "findIndex", gt1).ToStringValue().GoString(),
				)
				return goLines(out...)
			},
		},
		{
			name: "array-sort-holes-undefined",
			script: `
console.log(AH([3, undefined, 1,,2].sort()));
console.log(AH([,,3,1,,2].sort()));
console.log(AH([3, undefined, 1,,2].sort((x, y) => x - y)));
console.log(AH([NaN, Infinity, -Infinity, 0, -0, 1].sort()));
console.log(AH(["b", "a", "c"].sort()));
console.log(AH([10, 2, 1].sort()));
console.log(AH([2,,1].sort(() => 0)));
`,
			goOut: func() string {
				cmpNum := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Subtract(tsgo.Arg(args, 0), tsgo.Arg(args, 1))
				})
				cmpZero := tsgo.Func(func(_ tsgo.Value, _ ...tsgo.Value) tsgo.Value { return num(0) })
				return goLines(
					renderGoValue(method(tsgo.NewArray(num(3), tsgo.Undefined, num(1), tsgo.Undefined, num(2)), "sort")),
					renderGoValue(method(tsgo.NewArray(tsgo.Undefined, tsgo.Undefined, num(3), num(1), tsgo.Undefined, num(2)), "sort")),
					renderGoValue(method(tsgo.NewArray(num(3), tsgo.Undefined, num(1), tsgo.Undefined, num(2)), "sort", cmpNum)),
					renderGoValue(method(tsgo.NewArray(num(mathNaN), num(mathInf), num(-mathInf), num(0), num(-0), num(1)), "sort")),
					renderGoValue(method(tsgo.NewArray(str("b"), str("a"), str("c")), "sort")),
					renderGoValue(method(tsgo.NewArray(num(10), num(2), num(1)), "sort")),
					renderGoValue(method(tsgo.NewArray(num(2), tsgo.Undefined, num(1)), "sort", cmpZero)),
				)
			},
		},
		{
			name: "array-callbacks-hole-thisarg",
			script: `
const tag = { tag: "T" };
const a = [1,,3,4];
const seen = [];
a.forEach(function (v, i) { seen.push(this.tag + i + ":" + v); }, tag);
console.log(A(seen));
const skipped = [];
[,2,,4].forEach((v) => { skipped.push(v === undefined ? "undefined" : v); });
console.log(A(skipped));
console.log(A(a.map(function (v, i) { return this.tag + i + ":" + v; }, tag)));
console.log(A(a.filter(function (v) { return this.tag === "T" && v > 2; }, tag)));
console.log(String(a.some(function (v) { return this.tag === "T" && v === 3; }, tag)));
console.log(String(a.every(function (v) { return this.tag === "T" && v < 5; }, tag)));
console.log(String(a.find(function (v) { return this.tag === "T" && v > 2; }, tag)));
console.log(String(a.findIndex(function (v) { return this.tag === "T" && v > 2; }, tag)));
const b = [,2,,4];
console.log(String(b.reduce((acc, v) => acc + v, 0)));
console.log(String(b.reduce((acc, v) => acc + v)));
console.log(String(b.reduceRight((acc, v) => acc + v, "")));
`,
			goOut: func() string {
				tag := tsgo.NewObject()
				tsgo.Set(tag, str("tag"), str("T"))
				sparse := func() tsgo.Value { return tsgo.NewArray(num(1), tsgo.Undefined, num(3), num(4)) }
				sparse2 := func() tsgo.Value { return tsgo.NewArray(tsgo.Undefined, num(2), tsgo.Undefined, num(4)) }
				seen := tsgo.NewArray()
				skipped := tsgo.NewArray()
				skipCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					v := tsgo.Arg(args, 0)
					if v.IsUndefined() {
						method(skipped, "push", str("undefined"))
					} else {
						method(skipped, "push", v)
					}
					return tsgo.Undefined
				})
				forEach := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					method(seen, "push", tsgo.Add(
						tsgo.Add(tsgo.Add(str(tag), tsgo.Arg(args, 1).ToStringValue()), str(":")),
						tsgo.Arg(args, 0).ToStringValue(),
					))
					return tsgo.Undefined
				})
				mapCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Add(
						tsgo.Add(tsgo.Add(str(tag), tsgo.Arg(args, 1).ToStringValue()), str(":")),
						tsgo.Arg(args, 0).ToStringValue(),
					)
				})
				filterCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(str(tag), str("T")) && tsgo.Greater(tsgo.Arg(args, 0), num(2)))
				})
				someCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(str(tag), str("T")) && tsgo.StrictEqual(tsgo.Arg(args, 0), num(3)))
				})
				everyCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(str(tag), str("T")) && tsgo.Less(tsgo.Arg(args, 0), num(5)))
				})
				findCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(str(tag), str("T")) && tsgo.Greater(tsgo.Arg(args, 0), num(2)))
				})
				add := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Add(tsgo.Arg(args, 0), tsgo.Arg(args, 1))
				})
				return goLines(
					renderGoValue(func() tsgo.Value {
						method(sparse(), "forEach", forEach, tag)
						return seen
					}()),
					renderGoValue(func() tsgo.Value {
						method(sparse2(), "forEach", skipCB)
						return skipped
					}()),
					renderGoValue(method(sparse(), "map", mapCB, tag)),
					renderGoValue(method(sparse(), "filter", filterCB, tag)),
					method(sparse(), "some", someCB, tag).ToStringValue().GoString(),
					method(sparse(), "every", everyCB, tag).ToStringValue().GoString(),
					method(sparse(), "find", findCB, tag).ToStringValue().GoString(),
					method(sparse(), "findIndex", findCB, tag).ToStringValue().GoString(),
					method(sparse2(), "reduce", add, num(0)).ToStringValue().GoString(),
					method(sparse2(), "reduce", add).ToStringValue().GoString(),
					method(sparse2(), "reduceRight", add, str("")).ToStringValue().GoString(),
				)
			},
		},
		{
			name: "array-callbacks-snapshot-mutation",
			script: `
const a = [1,2,3];
const seen = [];
a.forEach(function (v, i) { seen.push(i + ":" + v); if (i === 0) a.push(4); });
console.log(A(seen));
console.log(A(a));
const m = [1,2,3];
console.log(A(m.map(function (v, i) { if (i === 0) m.push(9); return v * 10; })));
console.log(A(m));
const f = [1,2,3];
console.log(A(f.filter(function (v, i) { if (i === 0) f.push(9); return v > 1; })));
console.log(A(f));
const r = [1,2,3];
console.log(String(r.reduce(function (acc, v) { if (v === 1) r.push(9); return acc + v; }, 0)));
console.log(A(r));
`,
			goOut: func() string {
				a := tsgo.NewArray(num(1), num(2), num(3))
				seen := tsgo.NewArray()
				forEach := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					i := tsgo.Arg(args, 1)
					method(seen, "push", tsgo.Add(tsgo.Add(i.ToStringValue(), str(":")), tsgo.Arg(args, 0).ToStringValue()))
					if tsgo.StrictEqual(i, num(0)) {
						method(a, "push", num(4))
					}
					return tsgo.Undefined
				})
				m := tsgo.NewArray(num(1), num(2), num(3))
				mapCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					if tsgo.StrictEqual(tsgo.Arg(args, 1), num(0)) {
						method(m, "push", num(9))
					}
					return tsgo.Multiply(tsgo.Arg(args, 0), num(10))
				})
				f := tsgo.NewArray(num(1), num(2), num(3))
				filterCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					if tsgo.StrictEqual(tsgo.Arg(args, 1), num(0)) {
						method(f, "push", num(9))
					}
					return tsgo.Bool(tsgo.Greater(tsgo.Arg(args, 0), num(1)))
				})
				r := tsgo.NewArray(num(1), num(2), num(3))
				reduceCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					if tsgo.StrictEqual(tsgo.Arg(args, 1), num(1)) {
						method(r, "push", num(9))
					}
					return tsgo.Add(tsgo.Arg(args, 0), tsgo.Arg(args, 1))
				})
				return goLines(
					renderGoValue(func() tsgo.Value {
						method(a, "forEach", forEach)
						return seen
					}()),
					renderGoValue(a),
					renderGoValue(method(m, "map", mapCB)),
					renderGoValue(m),
					renderGoValue(method(f, "filter", filterCB)),
					renderGoValue(f),
					method(r, "reduce", reduceCB, num(0)).ToStringValue().GoString(),
					renderGoValue(r),
				)
			},
		},
		{
			name: "array-fill-copy-within",
			script: `
console.log(A([1,,3].fill(9)));
console.log(A([1,,3].fill(9, -2, -1)));
console.log(A([1,2,3,4].fill(9, Infinity)));
console.log(A([1,2,3,4].fill(9, NaN, 2)));
console.log(A([1,2,3,4].fill(9, -Infinity, -1)));
console.log(A([1,2,3,4,5].copyWithin(2, 0)));
console.log(A([1,,3,4,,].copyWithin(1, 0, 4)));
console.log(A([1,2,3,4,5].copyWithin(-2, -3, -1)));
console.log(A([1,2,3,4,5].copyWithin(1, 3, Infinity)));
console.log(A([1,2,3].copyWithin(0, Infinity)));
console.log(A([1,2,3].copyWithin(NaN, 1)));
`,
			goOut: func() string {
				sparse := func() tsgo.Value { return tsgo.NewArray(num(1), tsgo.Undefined, num(3)) }
				withHoles := func() tsgo.Value {
					return tsgo.NewArray(num(1), tsgo.Undefined, num(3), num(4), tsgo.Undefined)
				}
				five := func() tsgo.Value { return tsgo.NewArray(num(1), num(2), num(3), num(4), num(5)) }
				return goLines(
					renderGoValue(method(sparse(), "fill", num(9))),
					renderGoValue(method(sparse(), "fill", num(9), num(-2), num(-1))),
					renderGoValue(method(tsgo.NewArray(num(1), num(2), num(3), num(4)), "fill", num(9), num(mathInf))),
					renderGoValue(method(tsgo.NewArray(num(1), num(2), num(3), num(4)), "fill", num(9), num(mathNaN), num(2))),
					renderGoValue(method(tsgo.NewArray(num(1), num(2), num(3), num(4)), "fill", num(9), num(-mathInf), num(-1))),
					renderGoValue(method(five(), "copyWithin", num(2), num(0))),
					renderGoValue(method(withHoles(), "copyWithin", num(1), num(0), num(4))),
					renderGoValue(method(five(), "copyWithin", num(-2), num(-3), num(-1))),
					renderGoValue(method(five(), "copyWithin", num(1), num(3), num(mathInf))),
					renderGoValue(method(tsgo.NewArray(num(1), num(2), num(3)), "copyWithin", num(0), num(mathInf))),
					renderGoValue(method(tsgo.NewArray(num(1), num(2), num(3)), "copyWithin", num(mathNaN), num(1))),
				)
			},
		},
		{
			name: "array-splice-mutation-order",
			script: `
let a = [1,,3,4];
console.log(A(a.splice(1, 2, "x")));
console.log(A(a));
a = [1,2,3];
console.log(A(a.splice(-1, 0, "a", "b")));
console.log(A(a));
a = [1,2,3];
console.log(A(a.splice(NaN, NaN, 4)));
console.log(A(a));
a = [1,2,3,4,5];
console.log(A(a.splice(1, 2, "a", "b", "c")));
console.log(A(a));
a = [1,2,3];
console.log(A(a.splice(1, 10)));
console.log(A(a));
a = [1,2,3];
console.log(A(a.splice(Infinity, 1, "z")));
console.log(A(a));
`,
			goOut: func() string {
				spliceCase := func(source tsgo.Value, args ...tsgo.Value) []string {
					removed := method(source, "splice", args...)
					return []string{renderGoValue(removed), renderGoValue(source)}
				}
				out := []string{}
				out = append(out, spliceCase(tsgo.NewArray(num(1), tsgo.Undefined, num(3), num(4)), num(1), num(2), str("x"))...)
				out = append(out, spliceCase(tsgo.NewArray(num(1), num(2), num(3)), num(-1), num(0), str("a"), str("b"))...)
				out = append(out, spliceCase(tsgo.NewArray(num(1), num(2), num(3)), num(mathNaN), num(mathNaN), num(4))...)
				out = append(out, spliceCase(tsgo.NewArray(num(1), num(2), num(3), num(4), num(5)), num(1), num(2), str("a"), str("b"), str("c"))...)
				out = append(out, spliceCase(tsgo.NewArray(num(1), num(2), num(3)), num(1), num(10))...)
				out = append(out, spliceCase(tsgo.NewArray(num(1), num(2), num(3)), num(mathInf), num(1), str("z"))...)
				return goLines(out...)
			},
		},
		{
			name: "array-flat-flat-map",
			script: `
console.log(A([1,,[2,,[3]]].flat()));
console.log(A([1,,[2,,[3]]].flat(0)));
console.log(A([1,,[2,,[3]]].flat(2)));
console.log(A([1,,[2,,[3]]].flat(-1)));
console.log(A([1,,[2,,[3]]].flat(Infinity)));
console.log(A([1,,3].flatMap(function (v, i) { return this.tag + i + ":" + v; }, { tag: "T" })));
console.log(A([1,2].flatMap((v) => [v, v * 10])));
console.log(A([1,,3].flatMap((v) => v === 1 ? [1, [2]] : v)));
`,
			goOut: func() string {
				nested := func() tsgo.Value {
					return tsgo.NewArray(num(1), tsgo.Undefined,
						tsgo.NewArray(num(2), tsgo.Undefined, tsgo.NewArray(num(3))))
				}
				tagCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Add(
						tsgo.Add(tsgo.Add(str(tag), tsgo.Arg(args, 1).ToStringValue()), str(":")),
						tsgo.Arg(args, 0).ToStringValue(),
					)
				})
				tag := tsgo.NewObject()
				tsgo.Set(tag, str("tag"), str("T"))
				pairs := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					v := tsgo.Arg(args, 0)
					return tsgo.NewArray(v, tsgo.Multiply(v, num(10)))
				})
				nestedCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					v := tsgo.Arg(args, 0)
					if tsgo.StrictEqual(v, num(1)) {
						return tsgo.NewArray(num(1), tsgo.NewArray(num(2)))
					}
					return v
				})
				return goLines(
					renderGoValue(method(nested(), "flat")),
					renderGoValue(method(nested(), "flat", num(0))),
					renderGoValue(method(nested(), "flat", num(2))),
					renderGoValue(method(nested(), "flat", num(-1))),
					renderGoValue(method(nested(), "flat", num(mathInf))),
					renderGoValue(method(tsgo.NewArray(num(1), tsgo.Undefined, num(3)), "flatMap", tagCB, tag)),
					renderGoValue(method(tsgo.NewArray(num(1), num(2)), "flatMap", pairs)),
					renderGoValue(method(tsgo.NewArray(num(1), tsgo.Undefined, num(3)), "flatMap", nestedCB)),
				)
			},
		},
		{
			name: "array-find-last",
			script: `
const a = [1,,3,5];
console.log(String(a.findLast((v) => v > 2)));
console.log(String(a.findLastIndex((v) => v > 2)));
console.log(String(a.findLast((v) => v > 9)));
console.log(String(a.findLastIndex((v) => v > 9)));
console.log(String(a.findLast(function (v) { return this.tag === "T" && v < 5; }, { tag: "T" })));
console.log(String(a.findLastIndex(function (v) { return this.tag === "T" && v < 5; }, { tag: "T" })));
const seen = [];
console.log(String(a.findLast((v) => { seen.push(v === undefined ? "undefined" : v); return v === 1; })));
console.log(AU(seen));
`,
			goOut: func() string {
				sparse := func() tsgo.Value { return tsgo.NewArray(num(1), tsgo.Undefined, num(3), num(5)) }
				gt2 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.Greater(tsgo.Arg(args, 0), num(2)))
				})
				gt9 := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.Greater(tsgo.Arg(args, 0), num(9)))
				})
				tagCB := tagCallback(func(tag string, args []tsgo.Value) tsgo.Value {
					return tsgo.Bool(tsgo.StrictEqual(str(tag), str("T")) && tsgo.Less(tsgo.Arg(args, 0), num(5)))
				})
				tag := tsgo.NewObject()
				tsgo.Set(tag, str("tag"), str("T"))
				seen := tsgo.NewArray()
				seenCB := tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
					v := tsgo.Arg(args, 0)
					if v.IsUndefined() {
						method(seen, "push", str("undefined"))
					} else {
						method(seen, "push", v)
					}
					return tsgo.Bool(tsgo.StrictEqual(v, num(1)))
				})
				return goLines(
					method(sparse(), "findLast", gt2).ToStringValue().GoString(),
					method(sparse(), "findLastIndex", gt2).ToStringValue().GoString(),
					method(sparse(), "findLast", gt9).ToStringValue().GoString(),
					method(sparse(), "findLastIndex", gt9).ToStringValue().GoString(),
					method(sparse(), "findLast", tagCB, tag).ToStringValue().GoString(),
					method(sparse(), "findLastIndex", tagCB, tag).ToStringValue().GoString(),
					method(sparse(), "findLast", seenCB).ToStringValue().GoString(),
					renderGoArrayAs(seen, "undefined"),
				)
			},
		},
		{
			name: "array-mutators",
			script: `
const a = [1,2];
console.log(String(a.push(3)));
console.log(A(a));
console.log(String(a.pop()));
console.log(A(a));
console.log(String(a.shift()));
console.log(A(a));
console.log(String(a.unshift(0, 9)));
console.log(A(a));
console.log(A(a.slice(1, 3)));
console.log(String(a.toString()));
console.log(String(a.valueOf() === a));
`,
			goOut: func() string {
				a := tsgo.NewArray(num(1), num(2))
				return goLines(
					method(a, "push", num(3)).ToStringValue().GoString(),
					renderGoValue(a),
					method(a, "pop").ToStringValue().GoString(),
					renderGoValue(a),
					method(a, "shift").ToStringValue().GoString(),
					renderGoValue(a),
					method(a, "unshift", num(0), num(9)).ToStringValue().GoString(),
					renderGoValue(a),
					renderGoValue(method(a, "slice", num(1), num(3))),
					method(a, "toString").GoString(),
					tsgo.Bool(tsgo.StrictEqual(method(a, "valueOf"), a)).ToStringValue().GoString(),
				)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oracle := nodeoracle.RunScript(t, builtinJSPrelude+tc.script)
			if oracle.ExitCode != 0 {
				t.Fatalf("Node oracle exited %d\nstdout:\n%s\nstderr:\n%s", oracle.ExitCode, oracle.Stdout, oracle.Stderr)
			}
			want := string(oracle.Stdout)
			got := tc.goOut()
			if got != want {
				t.Fatalf("stdout mismatch\nnode:\n%s\nGo:\n%s", want, got)
			}
		})
	}
}

var (
	mathNaN = math.NaN()
	mathInf = math.Inf(1)
)

package prim_test

import (
	"strconv"
	"strings"
	"testing"

	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
	"github.com/DustinEwan/ts2go/runtime/prim"
)

// diffCorpus is the adversarial differential corpus: ASCII, accents, CJK,
// emoji (surrogate pairs), mixed scripts, and lone surrogates.
var diffCorpus = []string{
	"",
	"a",
	"hello",
	"héllo",
	"日本語",
	"🎉🎊",
	"a🎉b",
	"日本語abc123",
	// WTF-8 encodings of lone surrogates (Go literals cannot hold lone
	// surrogates directly; prim.FromGo recognizes WTF-8).
	"\xed\xa0\x80",               // lone high surrogate U+D800
	"\xef\xbf\xbf",               // lone low surrogate U+DFFF
	"a\xed\xa0\x80b\xef\xbf\xbf", // surrogates interleaved
	"𝔄",                          // astral plane
	"ﬁn",                         // ligature (case mapping)
	"STRASSE",
	"  spaced  ",
	"\t\nx\r",
	"abcabcabc",
}

var diffNumbers = []float64{
	0, 1, -1, 0.5, -0.5, 100, 1e6, 1e20, 1e21, 1e-7, 0.000001,
	3.14, 123.456, 1e15, 5e-324, 1.7976931348623157e308,
}

var diffNumberStrings = []string{
	"42", "3.14", "  17  ", "-8", "+2.5", "0x1f", "0b101", "0o17",
	"1e3", "1E-3", ".5", "5.", "Infinity", "-Infinity", "",
	"abc", "1abc", "0x", "1e", "  42px  ", "-0", "1_000",
}

// TestDifferentialStrings compares prim string operations against the pinned
// Node oracle over the adversarial corpus.
func TestDifferentialStrings(t *testing.T) {
	nodeoracle.RequirePinned(t)

	// Build the oracle script: for each corpus string and each operation,
	// print "op<TAB>result" where string results are rendered as code-unit
	// dumps (exact representation, lone surrogates included) and numeric
	// results as JS strings.
	var script strings.Builder
	script.WriteString(`
const U = (s) => { const out = []; for (let i = 0; i < s.length; i++) out.push(s.charCodeAt(i)); return out.join(","); };
const cases = ` + jsArray(diffCorpus) + `;
const ops = [
  ["len", s => s.length],
  ["charCodeAt1", s => { const c = s.charCodeAt(1); return Number.isNaN(c) ? -999 : c; }],
  ["codePointAt1", s => { const c = s.codePointAt(1); return c === undefined ? -999 : c; }],
  ["slice13", s => s.slice(1, 3)],
  ["substring2", s => s.substring(2)],
  ["substr12", s => s.substr(1, 2)],
  ["indexOf", s => s.indexOf("b")],
  ["lastIndexOf", s => s.lastIndexOf("a")],
  ["includes", s => s.includes("a")],
  ["startsWith", s => s.startsWith("a")],
  ["endsWith", s => s.endsWith("a")],
  ["toUpperCase", s => s.toUpperCase()],
  ["toLowerCase", s => s.toLowerCase()],
  ["trim", s => s.trim()],
  ["trimStart", s => s.trimStart()],
  ["repeat2", s => s.repeat(2)],
  ["padStart6", s => s.padStart(6, "x")],
  ["padEnd6", s => s.padEnd(6, "y")],
  ["concat", s => s.concat("Z")],
  ["splitComma", s => s.split(",").join("|")],
];
for (const s of cases) {
  for (const [name, fn] of ops) {
    let result;
    try { result = fn(s); } catch (e) { result = "THROW:" + e.name; }
    if (typeof result === "string") console.log(name + "\t" + U(result));
    else console.log(name + "\t" + result);
  }
}
`)
	result := nodeoracle.RunScript(t, script.String())
	if result.ExitCode != 0 {
		t.Fatalf("oracle failed: %s", result.Stderr)
	}

	lines := strings.Split(strings.TrimSpace(string(result.Stdout)), "\n")
	idx := 0
	for _, str := range diffCorpus {
		gs := prim.FromGo(str)
		// Operation expectations computed with prim.
		type kv struct{ name, val string }
		var expect []kv
		dump := func(v prim.JSString) string { return dumpUnits([]uint16(v)) }
		expect = append(expect, kv{"len", strconv.Itoa(gs.Len())})
		charCodeAt1 := "-999"
		if gs.Len() > 1 {
			charCodeAt1 = strconv.Itoa(gs.CharCodeAt(1))
		}
		expect = append(expect, kv{"charCodeAt1", charCodeAt1})
		codePointAt1 := "-999"
		if gs.Len() > 1 {
			codePointAt1 = strconv.Itoa(gs.CodePointAt(1))
		}
		expect = append(expect, kv{"codePointAt1", codePointAt1})
		expect = append(expect, kv{"slice13", dump(gs.Slice(1, 3))})
		expect = append(expect, kv{"substring2", dump(gs.Substring(2, 0, false))})
		expect = append(expect, kv{"substr12", dump(substrUnits(gs, 1, 2))})
		expect = append(expect, kv{"indexOf", strconv.Itoa(gs.IndexOf(prim.FromGo("b"), 0))})
		expect = append(expect, kv{"lastIndexOf", strconv.Itoa(gs.LastIndexOf(prim.FromGo("a"), gs.Len()))})
		expect = append(expect, kv{"includes", strconv.FormatBool(gs.Includes(prim.FromGo("a"), 0))})
		expect = append(expect, kv{"startsWith", strconv.FormatBool(gs.StartsWith(prim.FromGo("a"), 0))})
		expect = append(expect, kv{"endsWith", strconv.FormatBool(gs.EndsWith(prim.FromGo("a"), gs.Len()))})
		expect = append(expect, kv{"toUpperCase", dump(gs.ToUpper())})
		expect = append(expect, kv{"toLowerCase", dump(gs.ToLower())})
		expect = append(expect, kv{"trim", dump(gs.Trim())})
		expect = append(expect, kv{"trimStart", dump(gs.TrimStart())})
		rep, _ := gs.Repeat(2)
		expect = append(expect, kv{"repeat2", dump(rep)})
		pad, _ := gs.PadStart(6, prim.FromGo("x"))
		expect = append(expect, kv{"padStart6", dump(pad)})
		pade, _ := gs.PadEnd(6, prim.FromGo("y"))
		expect = append(expect, kv{"padEnd6", dump(pade)})
		expect = append(expect, kv{"concat", dump(gs.Concat(prim.FromGo("Z")))})
		sep := prim.FromGo(",")
		parts := gs.Split(&sep, 0)
		var joined prim.JSString
		for i, p := range parts {
			if i > 0 {
				joined = append(joined, '|')
			}
			joined = append(joined, p...)
		}
		expect = append(expect, kv{"splitComma", dump(joined)})

		for _, e := range expect {
			if idx >= len(lines) {
				t.Fatalf("oracle output truncated at %s(%q)", e.name, str)
			}
			name, got, _ := strings.Cut(lines[idx], "\t")
			idx++
			if name != e.name {
				t.Fatalf("line %d: oracle op %q, want %q", idx, name, e.name)
			}
			if got != e.val {
				t.Fatalf("%q.%s: oracle=%q prim=%q", str, e.name, got, e.val)
			}
		}
	}
	if idx != len(lines) {
		t.Fatalf("consumed %d of %d oracle lines", idx, len(lines))
	}
}

func dumpUnits(units []uint16) string {
	parts := make([]string, len(units))
	for i, u := range units {
		parts[i] = strconv.Itoa(int(u))
	}
	return strings.Join(parts, ",")
}

// substrUnits implements String.prototype.substr(start, count) on units.
func substrUnits(s prim.JSString, start, count int) prim.JSString {
	lo := prim.RelativeIndex(float64(start), s.Len())
	if count < 0 {
		count = 0
	}
	hi := prim.ClampIndexFloat(float64(count), s.Len())
	if lo+hi > s.Len() {
		hi = s.Len() - lo
	}
	return s.Slice(lo, lo+hi)
}

func jsArray(items []string) string {
	parts := make([]string, len(items))
	for i, s := range items {
		parts[i] = jsQuote(s)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// jsQuote renders a Go string as a JS string literal. Everything outside
// printable ASCII becomes a \uXXXX escape of its UTF-16 code unit, so lone
// surrogates and astral characters survive the round trip through the oracle
// (WTF-8 bytes do not survive JS string literals).
func jsQuote(s string) string {
	units := []uint16(prim.FromGo(s))
	var b strings.Builder
	b.WriteByte('"')
	for _, u := range units {
		switch {
		case u == '"':
			b.WriteString("\\\"")
		case u == '\\':
			b.WriteString("\\\\")
		case u >= 0x20 && u < 0x7f:
			b.WriteRune(rune(u))
		case u == '\n':
			b.WriteString("\\n")
		case u == '\r':
			b.WriteString("\\r")
		case u == '\t':
			b.WriteString("\\t")
		default:
			b.WriteString("\\u" + pad4(int(u)))
		}
	}
	b.WriteByte('"')
	return b.String()
}

func pad4(n int) string {
	s := strconv.FormatInt(int64(n), 16)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}

// TestDifferentialNumbers compares prim number formatting and parsing
// against the pinned Node oracle.
func TestDifferentialNumbers(t *testing.T) {
	nodeoracle.RequirePinned(t)

	var script strings.Builder
	script.WriteString("const nums = " + jsNumberArray(diffNumbers) + ";\n")
	script.WriteString("for (const n of nums) console.log('fmt\\t' + String(n));\n")
	script.WriteString("const strs = " + jsArray(diffNumberStrings) + ";\n")
	script.WriteString("for (const s of strs) {\n")
	script.WriteString("  let a, b;\n")
	script.WriteString("  try { a = String(Number(s)); } catch (e) { a = 'THROW'; }\n")
	script.WriteString("  try { b = String(parseInt(s, 10)); } catch (e) { b = 'THROW'; }\n")
	script.WriteString("  console.log('num\\t' + a + '\\t' + b);\n")
	script.WriteString("  console.log('float\\t' + String(parseFloat(s)));\n")
	script.WriteString("}\n")

	result := nodeoracle.RunScript(t, script.String())
	if result.ExitCode != 0 {
		t.Fatalf("oracle failed: %s", result.Stderr)
	}
	lines := strings.Split(strings.TrimSpace(string(result.Stdout)), "\n")
	idx := 0
	for _, n := range diffNumbers {
		name, got, _ := strings.Cut(lines[idx], "\t")
		idx++
		if name != "fmt" {
			t.Fatalf("expected fmt line, got %q", name)
		}
		if prim.FormatNumber(n) != got {
			t.Fatalf("FormatNumber(%v): oracle=%q prim=%q", n, got, prim.FormatNumber(n))
		}
	}
	for _, s := range diffNumberStrings {
		numGot, intGot, _ := strings.Cut(strings.TrimPrefix(lines[idx], "num\t"), "\t")
		idx++
		if prim.FormatNumber(prim.StringToNumber(prim.FromGo(s))) != numGot {
			t.Fatalf("Number(%q): oracle=%q prim=%q", s, numGot, prim.FormatNumber(prim.StringToNumber(prim.FromGo(s))))
		}
		if prim.FormatNumber(prim.ParseIntJS(s, 10)) != intGot {
			t.Fatalf("parseInt(%q,10): oracle=%q prim=%q", s, intGot, prim.FormatNumber(prim.ParseIntJS(s, 10)))
		}
		_, floatGot, _ := strings.Cut(lines[idx], "\t")
		idx++
		if prim.FormatNumber(prim.ParseFloatJS(s)) != floatGot {
			t.Fatalf("parseFloat(%q): oracle=%q prim=%q", s, floatGot, prim.FormatNumber(prim.ParseFloatJS(s)))
		}
	}
	if idx != len(lines) {
		t.Fatalf("consumed %d of %d oracle lines", idx, len(lines))
	}
}

func jsNumberArray(items []float64) string {
	parts := make([]string, len(items))
	for i, n := range items {
		parts[i] = strconv.FormatFloat(n, 'g', -1, 64)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

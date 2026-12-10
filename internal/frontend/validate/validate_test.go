package validate_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/frontend/validate"
	"github.com/DustinEwan/ts2go/internal/source"
)

func snapshot(t *testing.T, src string) *frontendast.Snapshot {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "main.ts")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), []source.Input{{Path: "main.ts", Text: src}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func codes(r validate.Result) string {
	var out []string
	for _, d := range r.Diagnostics {
		out = append(out, d.Code)
	}
	return strings.Join(out, ",")
}

func TestSpreadArgumentsAndElementsAreSupported(t *testing.T) {
	src := `
declare function print(value: string): void;
const values: number[] = [2, 3];
const merged: number[] = [1, ...values, 4];
let calls = 0;
function source(): number[] { calls += 1; return values; }
function join(values: number[]): string { return values.join(","); }
print(join([1, ...source(), 4]));
print(String(calls));
print(JSON.stringify(merged));
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestValidUtilitiesSubset(t *testing.T) {
	r := validate.Validate(snapshot(t, `
declare function print(value: string): void;
interface Point { x: number; y: number; }
function add(a: number, b: number): number { return a + b; }
const p: Point = { x: 1, y: 2 };
print(String(add(p.x, p.y)));
`), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
	if _, ok := r.Declarations[""]; ok {
		t.Fatal("unexpected empty symbol")
	}
}

func TestValidAsyncSubset(t *testing.T) {
	r := validate.Validate(snapshot(t, `
declare function print(value: string): void;
async function step(n: number): Promise<number> {
  await Promise.resolve(0);
  return n + 1;
}
const run = async (x: number): Promise<number> => await step(x);
class Counter {
  value = 0;
  async tick(): Promise<number> {
    this.value = this.value + 1;
    await Promise.resolve(0);
    return this.value;
  }
}
async function loop(): Promise<void> {
  for (let i = 0; i < 3; i = i + 1) {
    await run(i);
    if (i === 1) break;
  }
}
export {};
const top = await run(1);
print(String(top));
`), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestNamespaceMembersFailClosed(t *testing.T) {
	tests := []struct {
		name string
		src  string
		code string
	}{
		{"Array.prototype read", "const x = Array.prototype;", "TSG3002"},
		{"Array.prototype call", "const x = Array.prototype();", "TSG3002"},
		{"Math.nonexistent read", "const x = Math.nonexistent;", "TSG3002"},
		{"Math.nonexistent call", "const x = Math.nonexistent(1);", "TSG3002"},
		{"JSON.parseExtra read", "const x = JSON.parseExtra;", "TSG3002"},
		{"JSON.parseExtra call", "const x = JSON.parseExtra('{}');", "TSG3002"},
		{"String.prototype", "const x = String.prototype;", "TSG3002"},
		{"Promise.prototype", "const x = Promise.prototype;", "TSG3002"},
		{"console.table", "console.table(1);", "TSG3002"},
		{"Number.nonexistent", "const x = Number.nonexistent;", "TSG3002"},
		{"constructor", "const x = JSON.constructor;", "TSG3002"},
		{"__proto__", "const x = Math.__proto__;", "TSG3002"},
		{"computed unsafe member", "const o: any = {}; const x = o['__proto__'];", "TSG3002"},
		{"computed namespace read", "const x = Math['PI'];", "TSG1001"},
		{"computed namespace call", "const x = JSON['parse']('{}');", "TSG1001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), tt.code) {
				t.Fatalf("want %s, got %s: %s", tt.code, codes(r), r.Diagnostics.Render(nil))
			}
		})
	}
}

func TestSupportedMemberReads(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"Math.PI", "const x: number = Math.PI;"},
		{"Math constants", `const a: number = Math.E;
const b: number = Math.LN10;
const c: number = Math.LN2;
const d: number = Math.LOG10E;
const e: number = Math.LOG2E;
const f: number = Math.SQRT1_2;
const g: number = Math.SQRT2;`},
		{"Math methods", "const x: number = Math.sqrt(4) + Math.abs(-1);"},
		{"JSON.stringify", "const x: string = JSON.stringify({ a: 1 });"},
		{"JSON.parse", "const x = JSON.parse('{}');"},
		{"JSON.parse with reviver", "const x = JSON.parse('{\"a\":1}', (key: string, value: any) => value);"},
		{"String.raw call", "const x = String.raw({ raw: ['a', 'b'] }, 1);"},
		{"Array.isArray", "const x: boolean = Array.isArray([1]);"},
		{"String statics", "const a: string = String.fromCharCode(65); const b = String.raw;"},
		{"console methods", `console.log('a'); console.error('b'); console.warn('c'); console.info('d');`},
		{"Promise.resolve", "const p = Promise.resolve(1);"},
		{"Promise.reject", "const p = Promise.reject(1);"},
		{"then on arbitrary values", "function f(p: any): any { return p.then((x: any) => x); }"},
		{"Promise chain", `Promise.resolve(1).then((x: number) => x + 1);`},
		{"user member reads", `const o: any = { a: 1 };
const k = 'a';
const x = o[k];
const y = o.a;`},
		{"this and literals", `class C { v: number = 1; get(): number { return this.v; } }
const s = 'hi';
const a = [1, 2];
const x = s.length + a[0];`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			got := codes(r)
			if strings.Contains(got, "TSG1001") || strings.Contains(got, "TSG3001") || strings.Contains(got, "TSG3002") {
				t.Fatalf("unexpected diagnostics: %s: %s", got, r.Diagnostics.Render(nil))
			}
		})
	}
}

func TestTemplatesAndCompoundAssignmentAccepted(t *testing.T) {
	r := validate.Validate(snapshot(t, "declare function print(value: string): void;\n"+
		"const x = 1;\n"+
		"const s = `a${x}b`;\n"+
		"let result = \"start\";\n"+
		"const text = \"!\";\n"+
		"result += text;\n"+
		"const obj = { key: 2 };\n"+
		"obj.key += 3;\n"+
		"const items = [1];\n"+
		"items[0] += 4;\n"+
		"function wrap(v: string): string { return `outer ${`inner ${v}`} tail`; }\n"+
		"print(s + result + wrap(\"v\") + String(obj.key));\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestDateNowAccepted(t *testing.T) {
	r := validate.Validate(snapshot(t, "declare function print(value: string): void;\nconst now: number = Date.now();\nprint(String(now));\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestDateMembersFailClosed(t *testing.T) {
	for _, src := range []string{"const x = Date.parse('2020-01-01');", "const x = Date.now.call(null);"} {
		r := validate.Validate(snapshot(t, src), "main.ts")
		if !strings.Contains(codes(r), "TSG3002") {
			t.Fatalf("want TSG3002 for %q, got %s: %s", src, codes(r), r.Diagnostics.Render(nil))
		}
	}
}

// TestFunctionPrototypeMethodsOnUserValuesAccepted locks in that call/apply/bind
// are legal on user values (pi extensions use theme.fg.bind(theme) heavily) while
// TestDateMembersFailClosed keeps them fail-closed on ambient-namespace receivers.
func TestFunctionPrototypeMethodsOnUserValuesAccepted(t *testing.T) {
	for _, src := range []string{
		"function add(a: number, b: number): number { return a + b; }\nconst bound = add.bind(null);\nconst x: number = bound(1, 2);\n",
		"function id(v: string): string { return v; }\nconst y: string = id.call(null, \"s\");\n",
	} {
		r := validate.Validate(snapshot(t, src), "main.ts")
		if r.Diagnostics.HasErrors() {
			t.Fatalf("unexpected diagnostics for %q: %s", src, r.Diagnostics.Render(nil))
		}
	}
}

func TestNumericUpdateExpressionsAccepted(t *testing.T) {
	r := validate.Validate(snapshot(t, `
declare function print(value: string): void;
let i = 1;
const obj = { n: 2 };
const items = [3];
i++; i--; ++i; --i;
const before = i++;
const after = ++i;
obj.n++; --obj.n;
items[0]++; ++items[0];
print(String(before + after + obj.n + items[0]));
`), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestUnsupportedUpdateTargetsFailClosed(t *testing.T) {
	for _, src := range []string{
		"function f() { return { n: 1 }; } f().n++;",
		"let i = 0; const k = 'x'; ++({ x: 1 }[k]);",
		"let i = 0; (i + 1)++;",
	} {
		r := validate.Validate(snapshot(t, src), "main.ts")
		if !strings.Contains(codes(r), "TSG1002") {
			t.Fatalf("want TSG1002 for %q, got %s: %s", src, codes(r), r.Diagnostics.Render(nil))
		}
	}
}

func TestUnsupportedCompoundAssignmentsFailClosed(t *testing.T) {
	for _, src := range []string{
		"let n = 1; n -= 1;",
		"let n = 1; n *= 2;",
		"function f() { return { k: 1 }; } f().k += 1;",
	} {
		r := validate.Validate(snapshot(t, src), "main.ts")
		if !strings.Contains(codes(r), "TSG1002") {
			t.Fatalf("want TSG1002 for %q, got %s: %s", src, codes(r), r.Diagnostics.Render(nil))
		}
	}
}

func TestObjectDestructuringAccepted(t *testing.T) {
	src := `
declare function print(value: string): void;
const value = { text: "ok", sources: [{ key: "a", label: "A" }] };
const { text, sources } = value;
for (const { key, label } of sources) { print(key + label); }
print(text);
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
	for _, name := range []string{"text", "sources", "key", "label"} {
		if r.Declarations[nameOfSymbol(t, r, name)].Name != name {
			t.Fatalf("missing declaration for %q: %v", name, r.Declarations)
		}
	}
}

func nameOfSymbol(t *testing.T, r validate.Result, name string) string {
	t.Helper()
	for symbol, decl := range r.Declarations {
		if decl.Name == name {
			return symbol
		}
	}
	t.Fatalf("no declaration for %q: %v", name, r.Declarations)
	return ""
}

func TestUnsupportedObjectBindingsFailClosed(t *testing.T) {
	for _, tt := range []struct{ name, src, code string }{
		{"default declaration", "const value: any = {}; const { a = 1 } = value;", "TSG1001"},
		{"default for-of", "const value: any = {}; for (const { a = 1 } of [value]) {}", "TSG1002"},
		{"computed declaration", "declare const key: string; const value: any = {}; const { [key]: a } = value;", "TSG1001"},
		{"computed for-of", "declare const key: string; const value: any = {}; for (const { [key]: a } of [value]) {}", "TSG1002"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), tt.code) {
				t.Fatalf("want %s, got %s: %s", tt.code, codes(r), r.Diagnostics.Render(nil))
			}
		})
	}
}

func TestUnsupportedFeaturesFailClosed(t *testing.T) {
	tests := []struct {
		name string
		src  string
		code string
	}{
		{"async generator", "async function* f(): AsyncGenerator<number> {}", "TSG4001"},
		{"await in sync function", "function f() { return await Promise.resolve(1); }", "TSG4001"},
		{"unknown method", "const s = \"x\"; s.myCustomMethod();", "TSG3002"},
		{"await in parameter default", "async function f(x: number = await Promise.resolve(1)) {}", "TSG4001"},
		{"await in class field", "class C { v = await Promise.resolve(1); } export {};", "TSG4001"},
		{"eval", "const x = eval(\"1\");", "TSG3001"},
		{"dynamic import", "import(\"x\");", "TSG1004"},
		{"JSON.parse non-function reviver", "const x = JSON.parse('{}', 1);", "TSG0001"},
		{"JSON.parse extra argument", "const x = JSON.parse('{}', (key: string, value: any) => value, 3);", "TSG0001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), tt.code) {
				t.Fatalf("want %s, got %s: %s", tt.code, codes(r), r.Diagnostics.Render(nil))
			}
		})
	}
}

func TestObjectRestDestructuringSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const value: any = { a: 1, b: 2 }; const { a, ...rest } = value; const c = rest.b;"), "main.ts")
	if strings.Contains(codes(r), "TSG1001") {
		t.Fatalf("object rest destructuring should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestObjectRestDestructuringForOfSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const value: any = { a: 1, b: 2 }; for (const { a, ...rest } of [value]) { const c = rest.b; }"), "main.ts")
	if strings.Contains(codes(r), "TSG1002") {
		t.Fatalf("object rest destructuring for-of should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestArrayDestructuringSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const [a, b] = [1, 2]; const c = a + b;"), "main.ts")
	if strings.Contains(codes(r), "TSG1001") {
		t.Fatalf("array destructuring should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestArrayDestructuringDefaultsSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const [a, b = 5] = [1]; const c = a + b;"), "main.ts")
	if strings.Contains(codes(r), "TSG1001") {
		t.Fatalf("array destructuring with defaults should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestArrayDestructuringForOfSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "for (const [a, b] of [[1, 2]]) { const c = a + b; }"), "main.ts")
	if strings.Contains(codes(r), "TSG1002") {
		t.Fatalf("array destructuring for-of should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestArrayDestructuringForOfDefaultsSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "for (const [a, b = 9] of [[1]]) { const c = a + b; }"), "main.ts")
	if strings.Contains(codes(r), "TSG1002") {
		t.Fatalf("array destructuring for-of with defaults should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestArrayDestructuredParametersSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "function first([a, b]: [number, number]): number { return a + b; }\nfunction withDefault([a, b = 1]: [number, (number | undefined)?]): number { return a + b; }\nfunction withRest([a, ...rest]: [number, ...number[]]): number { return a + rest.length; }\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("array destructured parameters should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestMathLogExpRandomAccepted(t *testing.T) {
	r := validate.Validate(snapshot(t, "declare function print(value: number): void;\nprint(Math.log(1));\nprint(Math.exp(0));\nprint(Math.random());\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("Math.log/exp/random should be accepted: %s", r.Diagnostics.Render(nil))
	}
}

func TestInOperatorSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "declare function print(value: boolean): void;\nconst obj: Record<string, number> = { a: 1, b: 2 };\nprint(\"a\" in obj);\nprint(\"zz\" in obj);\nprint(1 in [10, 20]);\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("in operator should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestComputedKeyCompoundAssignmentSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const usage: Record<string, number> = {};\nconst key = \"a\";\nusage[key] = 0;\nusage[key]! += 1;\nusage[key]!++;\nusage[\"literal\"] += 2;\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("computed-key compound assignment should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestObjectSpreadSupported(t *testing.T) {
	r := validate.Validate(snapshot(t, "const b = { a: 1 };\nconst o = { ...b, c: 2 };\nconst d = { b: 3 };\nconst m = { ...b, ...d };\nconst arr = { ...[1, 2] };\nconst nested = { x: { ...{}, y: 1 } };\n"), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("object spread should be supported: %s", r.Diagnostics.Render(nil))
	}
}

func TestModuleFormsFailClosedWithPreciseDiagnostics(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"dynamic import", `const p = import("pkg");`, "TSG1004"},
		{"require call", `const p = require("pkg");`, "TSG1004"},
		{"dirname", `const dir = __dirname;`, "TSG1004"},
		{"filename", `const file = __filename;`, "TSG1004"},
		{"default export", `const v = 1; export default v;`, "TSG1004"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), tt.want) {
				t.Fatalf("want %s, got %s: %s", tt.want, codes(r), r.Diagnostics.Render(nil))
			}
		})
	}
}

func TestDynamicModuleDiagnosticsNameFormAndSpecifier(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"dynamic import", `const p = import("pkg-a");`, `import("pkg-a")`},
		{"require", `const p = require("pkg-b");`, `require("pkg-b")`},
		{"native addon require", `const p = require("binding.node");`, `native addon`},
		{"import.meta property", `const u = import.meta.url;`, `import.meta.url`},
		{"dirname", `const d = __dirname;`, `__dirname`},
		{"filename", `const f = __filename;`, `__filename`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), "TSG1004") {
				t.Fatalf("want TSG1004, got %s: %s", codes(r), r.Diagnostics.Render(nil))
			}
			if !strings.Contains(r.Diagnostics.Render(nil), tt.want) {
				t.Fatalf("diagnostic %q does not name %q", r.Diagnostics.Render(nil), tt.want)
			}
		})
	}
}

func TestRuntimeHelperNamespaceMembersFailClosed(t *testing.T) {
	src := `
declare const TS2GO_CONFORMANCE: { match(pattern: string, flags: string, text: string): boolean };
const ok: boolean = TS2GO_CONFORMANCE.match("a", "", "a");
const bad = TS2GO_CONFORMANCE.exec("a");
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if !strings.Contains(codes(r), "TSG3002") {
		t.Fatalf("want TSG3002, got %s: %s", codes(r), r.Diagnostics.Render(nil))
	}
	if !strings.Contains(r.Diagnostics.Render(nil), "TS2GO_CONFORMANCE.exec") {
		t.Fatalf("diagnostic does not name rejected member: %s", r.Diagnostics.Render(nil))
	}
}

func TestHostDeclarationsCollected(t *testing.T) {
	src := "declare function __ts2goHost_registerCommand(name: string): number;\n"
	r := validate.Validate(snapshot(t, src), "main.ts")
	sig, ok := r.HostDeclarations["registerCommand"]
	if !ok {
		t.Fatalf("missing host signature: %v", r.HostDeclarations)
	}
	if len(sig.Params) != 1 || sig.Params[0] != "string" || sig.Return != "number" {
		t.Fatalf("signature=%+v", sig)
	}
	if sig.Span.File != "main.ts" || sig.Span.Line != 1 {
		t.Fatalf("span=%+v", sig.Span)
	}
	if strings.Contains(codes(r), "TSG1003") {
		t.Fatalf("unexpected diagnostics %s", codes(r))
	}
}

func TestImportMetaFailClosed(t *testing.T) {
	r := validate.Validate(snapshot(t, `const url = import.meta.url;`), "main.ts")
	if !strings.Contains(codes(r), "TSG1004") {
		t.Fatalf("want TSG1004, got %s: %s", codes(r), r.Diagnostics.Render(nil))
	}
}

func TestStructuralThenableAndForAwaitAccepted(t *testing.T) {
	src := `
type Result = PromiseLike<number>;
const p: Result = Promise.resolve(1);
async function f() {
  await p;
  for await (const x of [Promise.resolve(1)]) { if (x > 0) { } }
}
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if got := codes(r); got != "" {
		t.Fatalf("unexpected diagnostics: %s: %s", got, r.Diagnostics.Render(nil))
	}
}

func TestStructuralThenableClassification(t *testing.T) {
	snap := snapshot(t, `
const p: PromiseLike<number> = Promise.resolve(1);
const n: number = 1;
`)
	found := map[string]bool{}
	var thenable map[string]bool
	var walk func(*frontendast.Node)
	walk = func(n *frontendast.Node) {
		if n == nil {
			return
		}
		name := n.Name
		if name == "" {
			name = n.Text
		}
		if name == "" && n.NameNode != nil {
			name = n.NameNode.Name
			if name == "" {
				name = n.NameNode.Text
			}
		}
		if name == "p" || name == "n" {
			found[name] = true
			if n.Thenable {
				if thenable == nil {
					thenable = map[string]bool{}
				}
				thenable[name] = true
			}
		}
		for _, child := range []*frontendast.Node{
			n.DeclarationList, n.NameNode, n.Initializer, n.Expression, n.Body, n.Left, n.Right,
			n.Operand, n.Callee, n.Object, n.ComputedExpr, n.Condition, n.Then, n.Else,
			n.Incrementor, n.WhenTrue, n.WhenFalse, n.Head, n.Literal, n.Block,
			n.Catch, n.Finally, n.Variable, n.DefaultName,
		} {
			walk(child)
		}
		for _, list := range [][]*frontendast.Node{
			n.Statements, n.Parameters, n.Arguments, n.Elements, n.Properties,
			n.Declarations, n.Named, n.Members, n.Heritage, n.Clauses, n.Spans,
		} {
			for _, child := range list {
				walk(child)
			}
		}
	}
	for _, file := range snap.Files {
		walk(file.AST)
	}
	if !found["p"] || !found["n"] {
		t.Fatalf("missing declarations: %v", found)
	}
	if !thenable["p"] || thenable["n"] {
		t.Fatalf("thenable classification: %v", thenable)
	}
}

func TestRegexNullishAndOptionalSyntaxAccepted(t *testing.T) {
	src := `
declare function print(value: string): void;
declare const a: any;
declare const b: any;
declare const key: string;
const pattern = /^[0-9a-fA-F]{20,}$/;
const flagged = /pattern/im;
const global = /pattern/g;
print(String(pattern.test("01234567890123456789")));
print(String(flagged.test("PATTERN")));
print(String(global.test("pattern")));
print(String("pattern".match(/pattern/i) !== null));
const coalesced = a ?? b;
const property = a?.b;
const indexed = a?.[key];
const called = a?.(1, 2);
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
}

func TestUnsupportedRegexAndOptionalVariantsFailClosed(t *testing.T) {
	for _, tt := range []struct{ name, src, code string }{
		{"regex test on string", `const x = "abc".test("a");`, "TSG0001"},
		{"regex exec", `const x = /abc/.exec("abc");`, "TSG3002"},
		{"regex replace on regex", `const x = /abc/.replace("a", "b");`, "TSG0001"},
		{"optional assignment", `const o: any = {}; o?.a = 1;`, "TSG0001"},
		{"optional computed method", `const o: any = {}; o?.["a"]();`, "TSG1001"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if !strings.Contains(codes(r), tt.code) {
				t.Fatalf("want %s, got %s: %s", tt.code, codes(r), r.Diagnostics.Render(nil))
			}
		})
	}
}

// A method is visible across the whole class body, so resolving a call must not
// depend on the order members are declared in. Each case below calls a method
// that is declared after the member making the call.
func TestClassMethodCallsResolveRegardlessOfMemberOrder(t *testing.T) {
	for _, tt := range []struct{ name, src string }{
		{"constructor calls a later method", `
export class C {
  constructor() { this.later(); }
  later(): void {}
}`},
		{"earlier method calls a later method", `
export class C {
  first(): void { this.second(); }
  second(): void {}
}`},
		{"private later method", `
export class C {
  constructor() { this.later(); }
  private later(): void {}
}`},
		{"chained later methods", `
export class C {
  run(): void { this.a(); }
  a(): void { this.b(); }
  b(): void {}
}`},
		{"async later method", `
export class C {
  run(): void { this.later(); }
  async later(): Promise<void> {}
}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if r.Diagnostics.HasErrors() {
				t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
			}
		})
	}
}

// The pre-pass must not make an undeclared method look declared: a call to a
// name no member provides still fails closed.
func TestUndeclaredClassMethodStillFailsClosed(t *testing.T) {
	src := `
export class C {
  run(): void { this.missing(); }
}`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if !strings.Contains(codes(r), "TSG3002") {
		t.Fatalf("want TSG3002, got %s: %s", codes(r), r.Diagnostics.Render(nil))
	}
}

// An object-literal method shorthand is a property whose value is a function,
// so it must be accepted in the same positions as a function-valued property.
func TestObjectLiteralMethodShorthandAccepted(t *testing.T) {
	for _, tt := range []struct{ name, src string }{
		{"plain shorthand", `
export const widget = {
  render(width: number): string[] { return [String(width)]; },
};`},
		{"empty body", `
export const widget = {
  invalidate() {},
};`},
		{"return type annotation", `
export const widget = {
  render(width: number): string[] { return []; },
};`},
		{"async shorthand", `
export const widget = {
  async load(count: number): Promise<string> { return String(count); },
};`},
		{"mixed with other property forms", `
export const widget = {
  label: "title",
  other: 1,
  render(width: number): string[] { return []; },
};`},
		{"nested object literal", `
export const outer = {
  inner: {
    render(width: number): string[] { return []; },
  },
};`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := validate.Validate(snapshot(t, tt.src), "main.ts")
			if r.Diagnostics.HasErrors() {
				t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
			}
		})
	}
}

// Object spread is supported, including spread of an object literal followed
// by named properties; it must not regress to a fail-closed diagnostic.
func TestObjectLiteralSpreadWithNamedPropertySupported(t *testing.T) {
	src := `
export const widget = { ...{}, label: "title" };`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if strings.Contains(codes(r), "TSG1001") {
		t.Fatalf("object spread with named property should be supported: %s", r.Diagnostics.Render(nil))
	}
}

// Computed property keys (`{ [expr]: value }`) are supported; the key
// expression is evaluated at runtime and must not regress to TSG2001.
func TestComputedPropertyKeySupported(t *testing.T) {
	src := `
declare function print(value: string): void;
const KEY = "depth";
const env = { [KEY]: "3" };
print(env[KEY]);
const dyn = "myKey";
const obj = { [dyn]: 42, literal: 7 };
print(String(obj[dyn]));
print(String(obj["literal"]));
`
	r := validate.Validate(snapshot(t, src), "main.ts")
	if r.Diagnostics.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", r.Diagnostics.Render(nil))
	}
	if strings.Contains(codes(r), "TSG2001") {
		t.Fatalf("computed property key should be supported: %s", r.Diagnostics.Render(nil))
	}
}

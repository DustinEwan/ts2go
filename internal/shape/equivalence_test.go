package shape_test

// TestLegacyDetectorEquivalence pins the Phase A behavior-preservation gate:
// shape.Compute must reproduce the exact outputs of the legacy detectors that
// lived in internal/back/golang/numeric.go (verbatim copies in legacy_test.go)
// for every example program and every adversarial quirk snippet.
import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/shape"
	"github.com/DustinEwan/ts2go/internal/source"
)

func buildHIR(t *testing.T, path, src string) *hir.Program {
	t.Helper()
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), []source.Input{{Path: path, Text: src}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return hir.Build(snap, path)
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for k, v := range set {
		if v {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysInt(set map[string]int) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func compareSet(t *testing.T, label string, legacy, actual map[string]bool) {
	t.Helper()
	if !reflect.DeepEqual(sortedKeys(legacy), sortedKeys(actual)) {
		t.Errorf("%s mismatch:\n  legacy: %v\n  shape:  %v", label, sortedKeys(legacy), sortedKeys(actual))
	}
}

func compareIntMap(t *testing.T, label string, legacy, actual map[string]int) {
	t.Helper()
	if !reflect.DeepEqual(legacy, actual) {
		t.Errorf("%s mismatch:\n  legacy: %v\n  shape:  %v", label, legacy, actual)
	}
}

func checkProgram(t *testing.T, name string, p *hir.Program) {
	t.Helper()
	got := shape.Compute(p)

	compareSet(t, name+": numeric", legacyDetectNumericSymbols(p), got.Numeric)
	compareSet(t, name+": string", legacyDetectStringSymbols(p), got.String)
	compareSet(t, name+": array", legacyDetectArraySymbols(p), got.Array)
	compareSet(t, name+": numericMethods", legacyDetectNumericMethods(p), shape.DetectNumericMethods(p))
	compareSet(t, name+": numericFunctions", legacyDetectNumericFunctions(p), shape.DetectNumericFunctions(p))
	compareIntMap(t, name+": propertySlots", legacyDetectPropertySlots(p), shape.DetectPropertySlots(p))
}

func TestLegacyDetectorEquivalenceExamples(t *testing.T) {
	examplesDir := filepath.Join("..", "..", "examples")
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatalf("read examples dir: %v", err)
	}
	ran := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(examplesDir, e.Name(), "main.ts")
		src, err := os.ReadFile(path)
		if err != nil {
			continue // example without main.ts
		}
		t.Run(e.Name(), func(t *testing.T) {
			checkProgram(t, "examples/"+e.Name(), buildHIR(t, "main.ts", string(src)))
			ran++
		})
	}
	if ran == 0 {
		t.Skip("no example programs found")
	}
}

// quirk corpus: every snippet targets a specific legacy quirk so any drift in
// the consolidated walker is caught.
var quirkCorpus = map[string]string{
	"async-decl-kill": `
async function load(n: number): Promise<number> { return n + 1; }
let count = [1, 2, 3];
let name = "hello";
async function go(): Promise<void> { const x = await load(count.length); }
`,
	"async-class-method-no-kill": `
class Calc {
  async fetchAll(): Promise<number[]> { return [1, 2]; }
  total(n: number): number { return n * 2; }
}
let items = [10, 20];
let label = "calc";
`,
	"async-expr-in-member-body": `
class Holder {
  run(): void {
    const f = async (n: number): Promise<number> => { return n; };
    f(1);
  }
}
let nums = [1, 2, 3];
`,
	"array-in-closure-blind": `
function make(): number[] {
  const inner = () => { const hidden = [1, 2]; return hidden; };
  return inner();
}
let visible = [3, 4];
`,
	"array-reassigned-top": `
let data = [1, 2, 3];
data = [4, 5];
let kept = [6, 7];
`,
	"array-reassigned-in-closure": `
let data = [1, 2, 3];
const reassign = (): void => { data = [4]; };
reassign();
`,
	"array-reassigned-in-try": `
let data = [1, 2, 3];
try { data = [4]; } catch (e) { }
`,
	"split-init": `
declare function joinWords(parts: string[], sep: string): string;
let words = "a,b,c".split(",");
let joined = joinWords(words, "-");
`,
	"numeric-class-surface": `
class Counter {
  total: number;
  label: string;
  constructor(start: number) { this.total = start; this.label = "c"; }
  bump(step: number): number { this.total = this.total + step; return this.total; }
  async refresh(): Promise<number> { return this.total; }
}
`,
	"numeric-functions": `
function double(n: number): number { return n * 2; }
function addThree(a: number, b: number, c: number): number { return a + b + c; }
function unsafe(n: number): string { return String(n); }
function loop(n: number): number { let sum = 0; for (let i = 0; i < n; i++) { sum = sum + i; } return sum; }
`,
	"strings-in-async": `
async function greet(): Promise<string> { return "hi"; }
let msg = "waiting";
async function run(): Promise<void> { msg = await greet(); }
`,
	"destructuring": `
let point: { x: number; y: number };
const [first, second] = [1, 2];
const nums = [first, second];
`,
	"for-of-and-indexed": `
let grid = [[1, 2], [3, 4]];
let row = grid[0];
for (const cell of row) { }
`,
	"top-level-await": `
declare function fetchData(): Promise<string>;
let payload = await fetchData();
let size = [1, 2, 3];
`,
}

func TestLegacyDetectorEquivalenceQuirks(t *testing.T) {
	names := make([]string, 0, len(quirkCorpus))
	for name := range quirkCorpus {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			checkProgram(t, "quirk/"+name, buildHIR(t, "main.ts", quirkCorpus[name]))
		})
	}
}

func TestAsyncFlagsExplicit(t *testing.T) {
	cases := []struct {
		src          string
		numericAsync bool
		arrayAsync   bool
	}{
		{"async function f(): Promise<void> { }", true, true},
		{"class C { async m(): Promise<void> { } }", false, false},
		// Variable initializers are not walked by the legacy detectors (the
		// async arrow is invisible), so neither flag fires.
		{"class C { m(): void { const f = async (): Promise<void> => {}; } }", false, false},
		// Legacy numeric walks Try/Finally but the array walker does not: a
		// top-level await inside try is observed by numeric only.
		{"declare function fetchData(): Promise<number>; try { await fetchData(); } catch (e) { }", true, false},
		{"let a = 1;", false, false},
	}
	for i, c := range cases {
		p := buildHIR(t, "main.ts", c.src)
		got := shape.Compute(p)
		if got.NumericAsync != c.numericAsync || got.ArrayAsync != c.arrayAsync {
			t.Errorf("case %d: numericAsync=%v arrayAsync=%v, want %v/%v",
				i, got.NumericAsync, got.ArrayAsync, c.numericAsync, c.arrayAsync)
		}
		if got.Async != (c.numericAsync || c.arrayAsync) {
			t.Errorf("case %d: Async=%v inconsistent with per-family flags", i, got.Async)
		}
	}
}

func TestShapeStringer(t *testing.T) {
	cases := map[shape.Shape]string{
		shape.ShapeUnknown:  "unknown",
		shape.ShapeNumber:   "number",
		shape.ShapeString:   "string",
		shape.ShapeBoolean:  "boolean",
		shape.ShapeArray:    "array",
		shape.ShapeObject:   "object",
		shape.ShapeFunction: "function",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("Shape(%d).String() = %q, want %q", int(s), got, want)
		}
	}
}

func TestHelpers(t *testing.T) {
	if !shape.IsNumericType("number") || shape.IsNumericType("string") || !shape.IsNumericType("3.5") {
		t.Error("IsNumericType mismatch")
	}
	if !shape.ReturnsNumber("number") || !shape.ReturnsNumber("() => number") || shape.ReturnsNumber("string") {
		t.Error("ReturnsNumber mismatch")
	}
	if shape.IsStaticStringReceiver(nil) {
		t.Error("IsStaticStringReceiver(nil) must be false")
	}
	if !strings.Contains(shape.ShapeUnknown.String(), "unknown") {
		t.Error("unknown shape stringer")
	}
}

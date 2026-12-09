package hir_test

import (
	"context"
	"testing"

	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/source"
)

func build(t *testing.T, src string) *hir.Program {
	t.Helper()
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), []source.Input{{Path: "main.ts", Text: src}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return hir.Build(snap, "main.ts")
}

func TestHIRUsesExplicitJSOperations(t *testing.T) {
	p := build(t, `
declare function print(value: string): void;
function add(a: number, b: number): number { return a + b; }
print(String(add(1, 2) == "3"));
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) < 3 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	fn := p.Files[0].Statements[1]
	if fn.Kind != hir.StmtFunction || fn.Decl.Body == nil {
		t.Fatalf("function statement missing")
	}
	ret := fn.Decl.Body.Statements[0]
	if ret.Kind != hir.StmtReturn || ret.Expr.Kind != hir.JSAdd {
		t.Fatalf("want explicit JS.Add, got %+v", ret.Expr)
	}
	if ret.Expr.TypeID <= 0 || p.TypeByID(ret.Expr.TypeID) == nil {
		t.Fatalf("expression has no resolved TypeID")
	}
}

func TestHIRLowersInOperator(t *testing.T) {
	p := build(t, `
function hasA(): boolean { return "a" in { x: 1 }; }
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) != 1 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	fn := p.Files[0].Statements[0]
	if fn.Kind != hir.StmtFunction || fn.Decl.Body == nil {
		t.Fatalf("function statement missing")
	}
	ret := fn.Decl.Body.Statements[0]
	if ret.Kind != hir.StmtReturn || ret.Expr == nil || ret.Expr.Kind != hir.JSIn {
		t.Fatalf("want JS.In for 'in' operator, got %+v", ret.Expr)
	}
	if ret.Expr.Operator != "in" {
		t.Fatalf("JS.In should carry the 'in' operator, got %q", ret.Expr.Operator)
	}
}

func TestHIRMarksAsyncFunctionsAndAwait(t *testing.T) {
	p := build(t, `
async function f(): Promise<number> { await Promise.resolve(0); return 1; }
const g = async (): Promise<number> => await f();
class C { async m(): Promise<number> { return await g(); } }
export {};
const top = await g();
`)
	var fn, method, arrow bool
	var awaits int
	var walkExpr func(*hir.Expr)
	walkExpr = func(e *hir.Expr) {
		if e == nil {
			return
		}
		if e.Kind == hir.ExprAwait {
			awaits++
		}
		if e.Kind == hir.ExprFunction && e.Async {
			arrow = true
		}
		walkExpr(e.Operand)
		walkExpr(e.Left)
		walkExpr(e.Right)
		walkExpr(e.Callee)
	}
	var walkBlock func(*hir.Block)
	walkBlock = func(b *hir.Block) {
		if b == nil {
			return
		}
		for _, s := range b.Statements {
			walkExpr(s.Expr)
			if s.Decl != nil && s.Decl.Async {
				method = true
			}
			walkBlock(s.Body)
		}
	}
	for _, s := range p.Files[0].Statements {
		if s.Kind == hir.StmtFunction && s.Decl != nil && s.Decl.Async {
			fn = true
		}
		if s.Kind == hir.StmtClass {
			for _, m := range s.Decl.Members {
				if m.Async {
					method = true
				}
				walkBlock(m.Body)
			}
		}
		walkExpr(s.Expr)
		if s.Decl != nil {
			walkExpr(s.Decl.Init)
			walkBlock(s.Decl.Body)
			for _, m := range s.Decl.Members {
				walkBlock(m.Body)
			}
		}
		for _, d := range s.Decls {
			walkExpr(d.Init)
		}
		walkBlock(s.Body)
	}
	if !fn || !arrow || !method {
		t.Fatalf("missing async flags: function=%v arrow=%v method=%v", fn, arrow, method)
	}
	if awaits < 4 {
		t.Fatalf("want at least 4 await expressions, got %d", awaits)
	}
}

func TestHIRLowersTemplateLiteralsAndCompoundAdd(t *testing.T) {
	p := build(t, "const x = 1;\n"+
		"const s = `a${x}b`;\n"+
		"let result = \"start\";\n"+
		"const text = \"!\";\n"+
		"result += text;\n"+
		"function wrap(v: string): string { return `outer ${`inner ${v}`} tail`; }\n")
	var init, compound *hir.Expr
	var ret *hir.Stmt
	for _, s := range p.Files[0].Statements {
		for _, d := range s.Decls {
			if d.Name == "s" {
				init = d.Init
			}
		}
		if s.Kind == hir.StmtExpression && s.Expr != nil && s.Expr.Kind == hir.JSAssign {
			compound = s.Expr
		}
		if s.Kind == hir.StmtFunction && s.Decl != nil && s.Decl.Body != nil && len(s.Decl.Body.Statements) > 0 {
			ret = s.Decl.Body.Statements[0]
		}
	}
	// `a${x}b` becomes (("a" + x) + "b").
	if init == nil || init.Kind != hir.JSAdd || init.Left == nil || init.Left.Kind != hir.JSAdd {
		t.Fatalf("template was not lowered to a JS.Add chain: %+v", init)
	}
	inner := init.Left
	if inner.Left == nil || inner.Left.Kind != hir.ExprString || inner.Left.Text != "a" {
		t.Fatalf("template head missing: %+v", inner.Left)
	}
	if inner.Right == nil || inner.Right.Kind != hir.ExprIdentifier || inner.Right.Text != "x" {
		t.Fatalf("template substitution missing: %+v", inner.Right)
	}
	if init.Right == nil || init.Right.Kind != hir.ExprString || init.Right.Text != "b" {
		t.Fatalf("template tail missing: %+v", init.Right)
	}
	// result += text becomes result = result + text.
	if compound == nil || compound.Left == nil || compound.Left.Kind != hir.ExprIdentifier || compound.Left.Text != "result" {
		t.Fatalf("compound assignment target missing: %+v", compound)
	}
	sum := compound.Right
	if sum == nil || sum.Kind != hir.JSAdd || sum.Left == nil || sum.Left.Kind != hir.ExprIdentifier || sum.Left.Text != "result" {
		t.Fatalf("compound assignment read missing: %+v", sum)
	}
	if sum.Right == nil || sum.Right.Kind != hir.ExprIdentifier || sum.Right.Text != "text" {
		t.Fatalf("compound assignment operand missing: %+v", sum.Right)
	}
	if compound.Left == sum.Left {
		t.Fatal("compound assignment read and write share one expression node")
	}
	if ret == nil || ret.Kind != hir.StmtReturn || ret.Expr == nil || ret.Expr.Kind != hir.JSAdd {
		t.Fatalf("nested template return missing: %+v", ret)
	}
	if ret.Expr.Left == nil || ret.Expr.Left.Kind != hir.JSAdd || ret.Expr.Right == nil || ret.Expr.Right.Kind != hir.ExprString {
		t.Fatalf("nested template chain is flat: %+v", ret.Expr)
	}
}

func TestHIRLowersDateNowAndNumericUpdates(t *testing.T) {
	p := build(t, `
let i = 1;
const obj = { n: 2 };
i++;
--i;
const post = i++;
const pre = ++i;
const now = Date.now();
obj.n++;
`)
	var updates []*hir.Expr
	var now, post, pre *hir.Expr
	for _, s := range p.Files[0].Statements {
		if s.Kind == hir.StmtExpression && s.Expr != nil && s.Expr.Kind == hir.JSUpdate {
			updates = append(updates, s.Expr)
		}
		for _, d := range s.Decls {
			switch d.Name {
			case "post":
				post = d.Init
			case "pre":
				pre = d.Init
			case "now":
				now = d.Init
			}
		}
	}
	if len(updates) != 3 {
		t.Fatalf("want 3 update expressions, got %d", len(updates))
	}
	want := []string{hir.JSPostIncrement, hir.JSPreDecrement, hir.JSPostIncrement}
	for i, expr := range updates {
		if expr.Operator != want[i] || expr.Left == nil || expr.Left.Kind != hir.JSAssign || expr.Right == nil {
			t.Fatalf("update %d has wrong shape: %+v", i, expr)
		}
		assign := expr.Left
		add := assign.Right
		if add == nil || add.Right == nil || add.Right.Kind != hir.ExprNumber || add.Right.Text != "1" {
			t.Fatalf("update %d is not an increment/decrement: %+v", i, assign)
		}
		wantKind := hir.JSSubtract
		if expr.Operator == hir.JSPostIncrement || expr.Operator == hir.JSPreIncrement {
			wantKind = hir.JSAdd
		}
		if add.Kind != wantKind {
			t.Fatalf("update %d has kind %q, want %q", i, add.Kind, wantKind)
		}
		op := "+"
		if expr.Operator == hir.JSPreDecrement || expr.Operator == hir.JSPostDecrement {
			op = "-"
		}
		if add.Operator != op {
			t.Fatalf("update %d has operator %q, want %q", i, add.Operator, op)
		}
		if add.Left != expr.Operand {
			t.Fatalf("update %d read operand is not shared with the assignment", i)
		}
		source := add.Left
		if source == nil || source.Kind != hir.JSUpdateSource || source.Operand == nil {
			t.Fatalf("update %d source missing: %+v", i, source)
		}
		target := source.Operand
		if i < 2 {
			if target.Kind != hir.ExprIdentifier || target.Text != "i" {
				t.Fatalf("update %d identifier target missing: %+v", i, target)
			}
		} else if target.Kind != hir.ExprMember || target.Name != "n" {
			t.Fatalf("update %d member target missing: %+v", i, target)
		}
		if assign.Left == nil || assign.Left.Kind != target.Kind {
			t.Fatalf("update %d write target missing: %+v", i, assign.Left)
		}
	}
	if post == nil || post.Kind != hir.JSUpdate || post.Operator != hir.JSPostIncrement ||
		post.Right == nil || post.Right.Kind != hir.JSUpdateSource {
		t.Fatalf("postfix value expression is wrong: %+v", post)
	}
	if pre == nil || pre.Kind != hir.JSUpdate || pre.Operator != hir.JSPreIncrement ||
		pre.Right == nil || pre.Right.Kind != hir.JSAssign {
		t.Fatalf("prefix value expression is wrong: %+v", pre)
	}
	if now == nil || now.Kind != hir.JSDateNow {
		t.Fatalf("Date.now() did not lower to JS.DateNow: %+v", now)
	}
}

func TestHIRLowersObjectDestructuring(t *testing.T) {
	p := build(t, `
declare function next(): { text: string; sources: { key: string; label: string }[] };
const { text, sources: items } = next();
for (const { key: id, label } of items) { }
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) < 3 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	decl := p.Files[0].Statements[1]
	if decl.Kind != hir.StmtVariable || len(decl.Decls) != 2 || len(decl.Assignments) != 2 {
		t.Fatalf("object pattern did not lower to one variable statement: %+v", decl)
	}
	for i, want := range []struct{ name, key string }{{"text", "text"}, {"items", "sources"}} {
		d := decl.Decls[i]
		if d.Name != want.name || d.Init != nil {
			t.Fatalf("declaration %d: want %s without initializer, got %+v", i, want.name, d)
		}
		assignment := decl.Assignments[i]
		if assignment.Kind != hir.JSAssign || assignment.Left == nil || assignment.Left.Text != want.name ||
			assignment.Right == nil || assignment.Right.Kind != hir.ExprMember || assignment.Right.Name != want.key {
			t.Fatalf("assignment %d: want %s reading %s, got %+v", i, want.name, want.key, assignment)
		}
		if assignment.Right.Object == nil || assignment.Right.Object.Kind != hir.ExprCall {
			t.Fatalf("assignment %d does not read from the source expression: %+v", i, assignment.Right)
		}
		if i > 0 && decl.Assignments[0].Right.Object != assignment.Right.Object {
			t.Fatal("source expression was built twice for one declaration statement")
		}
	}
	loop := p.Files[0].Statements[2]
	if loop.Kind != hir.StmtForOf || loop.ForOfInit == nil || loop.ForOfInit.Kind != hir.StmtVariable {
		t.Fatalf("for-of object pattern missing variable initializer: %+v", loop)
	}
	decls := loop.ForOfInit.Decls
	if len(decls) != 3 || decls[0].Name != "__ts2goLoopValue" || decls[0].Init != nil ||
		decls[1].Name != "id" || decls[2].Name != "label" {
		t.Fatalf("for-of declarations missing: %+v", decls)
	}
	assignments := loop.ForOfInit.Assignments
	if len(assignments) != 2 {
		t.Fatalf("for-of assignments missing: %+v", loop.ForOfInit)
	}
	for i, want := range []struct{ name, key string }{{"id", "key"}, {"label", "label"}} {
		assignment := assignments[i]
		if assignment.Kind != hir.JSAssign || assignment.Left == nil || assignment.Left.Text != want.name ||
			assignment.Right == nil || assignment.Right.Kind != hir.ExprMember || assignment.Right.Name != want.key {
			t.Fatalf("for-of assignment %d: want %s reading %s, got %+v", i, want.name, want.key, assignment)
		}
		obj := assignment.Right.Object
		if obj == nil || obj.Kind != hir.ExprIdentifier || obj.Text != "__ts2goLoopValue" {
			t.Fatalf("for-of member does not read the loop temporary: %+v", assignment.Right)
		}
	}
}

func TestHIRLowersObjectRestDestructuring(t *testing.T) {
	p := build(t, `
declare const source: { a: number; b: number; c: number };
const { a, ...rest } = source;
`)
	decl := p.Files[0].Statements[1]
	if decl.Kind != hir.StmtVariable || len(decl.Decls) != 2 || len(decl.Assignments) != 2 {
		t.Fatalf("object rest pattern did not lower to one variable statement: %+v", decl)
	}
	if decl.Decls[0].Name != "a" || decl.Decls[1].Name != "rest" {
		t.Fatalf("declarations want [a, rest], got %+v", decl.Decls)
	}
	// First assignment reads source.a.
	first := decl.Assignments[0]
	if first.Kind != hir.JSAssign || first.Right == nil || first.Right.Kind != hir.ExprMember || first.Right.Name != "a" {
		t.Fatalf("first assignment should read source.a, got %+v", first)
	}
	// Second assignment builds the rest object, excluding the named key "a".
	rest := decl.Assignments[1]
	if rest.Kind != hir.JSAssign || rest.Right == nil || rest.Right.Kind != hir.JSObjectRest {
		t.Fatalf("rest assignment should use JSObjectRest, got %+v", rest)
	}
	if rest.Right.Operand == nil || rest.Right.Operand.Kind != hir.ExprIdentifier || rest.Right.Operand.Text != "source" {
		t.Fatalf("rest operand should read source, got %+v", rest.Right.Operand)
	}
	if len(rest.Right.Args) != 1 || rest.Right.Args[0].Kind != hir.ExprString || rest.Right.Args[0].Text != "a" {
		t.Fatalf("rest should exclude exactly the named key 'a', got %+v", rest.Right.Args)
	}
}

func TestHIRLowersArrayDestructuringForOf(t *testing.T) {
	p := build(t, `
for (const [a, b] of [[1, 2]]) { }
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) < 1 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	loop := p.Files[0].Statements[0]
	if loop.Kind != hir.StmtForOf || loop.ForOfInit == nil || loop.ForOfInit.Kind != hir.StmtVariable {
		t.Fatalf("array for-of missing variable initializer: %+v", loop)
	}
	decls := loop.ForOfInit.Decls
	if len(decls) != 3 || decls[0].Name != "__ts2goLoopValue" || decls[1].Name != "a" || decls[2].Name != "b" {
		t.Fatalf("array for-of declarations missing: %+v", decls)
	}
	assignments := loop.ForOfInit.Assignments
	if len(assignments) != 2 {
		t.Fatalf("array for-of assignments missing: %+v", loop.ForOfInit)
	}
	for i, want := range []struct{ name, index string }{{"a", "0"}, {"b", "1"}} {
		assignment := assignments[i]
		if assignment.Kind != hir.JSAssign || assignment.Left == nil || assignment.Left.Text != want.name {
			t.Fatalf("assignment %d: want %s, got %+v", i, want.name, assignment)
		}
		right := assignment.Right
		if right.Kind != hir.ExprMember || right.Object == nil || right.Object.Kind != hir.ExprIdentifier || right.Object.Text != "__ts2goLoopValue" {
			t.Fatalf("assignment %d does not read the loop temporary: %+v", i, right)
		}
		if right.Computed == nil || right.Computed.Kind != hir.ExprNumber || right.Computed.Text != want.index {
			t.Fatalf("assignment %d: want index %s, got %+v", i, want.index, right.Computed)
		}
	}
}

func TestHIRLowersDestructuredParameters(t *testing.T) {
	p := build(t, `
declare function use(fn: (value: { expanded: boolean; width?: number }) => string): void;
use(({ expanded, width }) => String(expanded) + String(width));
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) != 2 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	stmt := p.Files[0].Statements[1]
	if stmt.Kind != hir.StmtExpression || stmt.Expr == nil || stmt.Expr.Kind != hir.ExprCall || len(stmt.Expr.Args) != 1 {
		t.Fatalf("expected a call with one function argument: %+v", stmt)
	}
	fn := stmt.Expr.Args[0]
	if fn.Kind != hir.ExprFunction || fn.Body == nil {
		t.Fatalf("expected a function expression: %+v", fn)
	}
	if len(fn.Params) != 1 || fn.Params[0].Name != "__ts2goDestructuredParam0" {
		t.Fatalf("pattern parameter was not bound to a temporary: %+v", fn.Params)
	}
	if len(fn.Body.Statements) != 2 || fn.Body.Statements[0].Kind != hir.StmtVariable {
		t.Fatalf("body is missing the destructuring prelude: %+v", fn.Body.Statements)
	}
	prelude := fn.Body.Statements[0]
	if len(prelude.Decls) != 2 || prelude.Decls[0].Name != "expanded" || prelude.Decls[1].Name != "width" {
		t.Fatalf("prelude declarations missing: %+v", prelude.Decls)
	}
	for i, want := range []struct{ name, key string }{{"expanded", "expanded"}, {"width", "width"}} {
		assignment := prelude.Assignments[i]
		if assignment.Kind != hir.JSAssign || assignment.Left == nil || assignment.Left.Text != want.name ||
			assignment.Right == nil || assignment.Right.Kind != hir.ExprMember || assignment.Right.Name != want.key {
			t.Fatalf("prelude assignment %d: want %s reading %s, got %+v", i, want.name, want.key, assignment)
		}
		obj := assignment.Right.Object
		if obj == nil || obj.Kind != hir.ExprIdentifier || obj.Text != "__ts2goDestructuredParam0" {
			t.Fatalf("prelude member does not read the temporary parameter: %+v", assignment.Right)
		}
	}
}

func TestHIRLowersArrayDestructuredParameters(t *testing.T) {
	p := build(t, `
declare function use(fn: (v: [number, number]) => number): void;
use(([a, b]) => a + b);
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) != 2 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	call := p.Files[0].Statements[1].Expr
	if call == nil || call.Kind != hir.ExprCall || len(call.Args) != 1 {
		t.Fatalf("call was not preserved: %+v", p.Files[0].Statements[1])
	}
	fn := call.Args[0]
	if fn == nil || fn.Kind != hir.ExprFunction {
		t.Fatalf("want function expression, got %+v", fn)
	}
	if len(fn.Params) != 1 || fn.Params[0].Name != "__ts2goDestructuredParam0" {
		t.Fatalf("array parameter was not rewritten to a temporary: %+v", fn.Params)
	}
	if len(fn.Body.Statements) < 2 {
		t.Fatalf("prelude was not inserted: %+v", fn.Body)
	}
	prelude := fn.Body.Statements[0]
	if prelude.Kind != hir.StmtVariable || len(prelude.Decls) != 2 {
		t.Fatalf("prelude is not a 2-name declaration: %+v", prelude)
	}
	if prelude.Decls[0].Name != "a" || prelude.Decls[1].Name != "b" {
		t.Fatalf("unexpected declared names: %+v", prelude.Decls)
	}
	if len(prelude.Assignments) != 2 {
		t.Fatalf("unexpected assignments: %+v", prelude.Assignments)
	}
	for i, want := range []struct{ name, index string }{{"a", "0"}, {"b", "1"}} {
		assignment := prelude.Assignments[i]
		if assignment.Kind != hir.JSAssign || assignment.Left == nil || assignment.Left.Text != want.name {
			t.Fatalf("assignment %d: want %s, got %+v", i, want.name, assignment)
		}
		right := assignment.Right
		if right.Kind != hir.ExprMember || right.Object == nil || right.Object.Kind != hir.ExprIdentifier || right.Object.Text != "__ts2goDestructuredParam0" {
			t.Fatalf("assignment %d does not read the temporary parameter: %+v", i, right)
		}
		if right.Computed == nil || right.Computed.Kind != hir.ExprNumber || right.Computed.Text != want.index {
			t.Fatalf("assignment %d: want index %s, got %+v", i, want.index, right.Computed)
		}
	}
}

func TestHIRLowersSpreadArgumentsAndElements(t *testing.T) {
	p := build(t, `
declare function print(value: string): void;
const values: number[] = [2];
function record(a: number, b: number, c: number): string { return ""; }
record(1, ...values, 3);
const merged: number[] = [0, ...values, 4];
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) < 5 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	call := p.Files[0].Statements[3].Expr
	if call == nil || call.Kind != hir.ExprCall || len(call.Args) != 3 {
		t.Fatalf("call spread was not preserved: %+v", p.Files[0].Statements[3])
	}
	if call.Args[0].Kind != hir.ExprNumber || call.Args[0].Text != "1" ||
		call.Args[2].Kind != hir.ExprNumber || call.Args[2].Text != "3" {
		t.Fatalf("argument order changed: %+v", call.Args)
	}
	spread := call.Args[1]
	if spread.Kind != hir.JSSpread || spread.Operand == nil ||
		spread.Operand.Kind != hir.ExprIdentifier || spread.Operand.Text != "values" {
		t.Fatalf("argument spread source is wrong: %+v", spread)
	}
	array := p.Files[0].Statements[4].Decls[0].Init
	if array == nil || array.Kind != hir.ExprArray || len(array.Elements) != 3 {
		t.Fatalf("array spread was not preserved: %+v", p.Files[0].Statements[4])
	}
	item := array.Elements[1]
	if item.Kind != hir.JSSpread || item.Operand == nil ||
		item.Operand.Kind != hir.ExprIdentifier || item.Operand.Text != "values" {
		t.Fatalf("array spread source is wrong: %+v", item)
	}
}

func TestHIRLowersObjectSpread(t *testing.T) {
	p := build(t, `
const base = { a: 1 };
const merged = { ...base, c: 2 };
`)
	if len(p.Files) != 1 || len(p.Files[0].Statements) < 2 {
		t.Fatalf("unexpected HIR shape: %+v", p.Files)
	}
	obj := p.Files[0].Statements[1].Decls[0].Init
	if obj == nil || obj.Kind != hir.ExprObject {
		t.Fatalf("object spread was not lowered to an object: %+v", p.Files[0].Statements[1])
	}
	if len(obj.Props) != 2 {
		t.Fatalf("object spread should have 2 entries (spread + named): %+v", obj.Props)
	}
	if obj.Props[0].Spread == nil {
		t.Fatalf("first entry should be a spread: %+v", obj.Props[0])
	}
	if obj.Props[0].Spread.Kind != hir.ExprIdentifier || obj.Props[0].Spread.Text != "base" {
		t.Fatalf("spread source is wrong: %+v", obj.Props[0].Spread)
	}
	if obj.Props[1].Spread != nil || obj.Props[1].Name != "c" {
		t.Fatalf("second entry should be the named property c: %+v", obj.Props[1])
	}
}

func TestHIRLowersRegexNullishAndOptionalSyntax(t *testing.T) {
	p := build(t, `
declare function print(value: string): void;
declare const a: any;
declare const b: any;
declare const key: string;
const pattern = /^[0-9a-fA-F]{20,}$/;
const ok = pattern.test("01234567890123456789");
const inline = /pattern/im.test("PATTERN");
const matched = "pattern".match(/pattern/i);
const coalesced = a ?? b;
const property = a?.b;
const indexed = a?.[key];
const called = a?.(1);
`)
	find := func(kind string) *hir.Expr {
		t.Helper()
		var found *hir.Expr
		var walk func(*hir.Expr)
		walk = func(e *hir.Expr) {
			if e == nil || found != nil {
				return
			}
			if e.Kind == kind {
				found = e
				return
			}
			for _, child := range []*hir.Expr{e.Left, e.Right, e.Operand, e.Object, e.Computed,
				e.Callee, e.Condition, e.WhenTrue, e.WhenFalse} {
				walk(child)
			}
			for _, list := range [][]*hir.Expr{e.Args, e.Elements} {
				for _, item := range list {
					walk(item)
				}
			}
		}
		for _, f := range p.Files {
			for _, s := range f.Statements {
				walk(s.Expr)
				if s.Decl != nil {
					walk(s.Decl.Init)
				}
			}
		}
		if found == nil {
			t.Fatalf("no %s expression in HIR", kind)
		}
		return found
	}
	literal := find(hir.JSRegExpLiteral)
	if literal.Text != `^[0-9a-fA-F]{20,}$` || literal.RegexFlags != "" {
		t.Fatalf("regex literal was not normalized: %+v", literal)
	}
	if test := find(hir.JSRegExpTest); test.Object == nil || len(test.Args) != 1 {
		t.Fatalf("regex test was not lowered: %+v", test)
	}
	if nullish := find(hir.JSNullish); nullish.Left == nil || nullish.Right == nil {
		t.Fatalf("nullish coalesce was not lowered: %+v", nullish)
	}
	if get := find(hir.JSOptionalGet); get.Object == nil {
		t.Fatalf("optional access was not lowered: %+v", get)
	}
	if call := find(hir.JSOptionalCall); call.Callee == nil || len(call.Args) != 1 {
		t.Fatalf("optional call was not lowered: %+v", call)
	}
}

func TestParseNumber(t *testing.T) {
	for text, want := range map[string]float64{"10": 10, "0x10": 16, "1e3": 1000, ".5": 0.5} {
		got, err := hir.ParseNumber(text)
		if err != nil || got != want {
			t.Fatalf("ParseNumber(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
}

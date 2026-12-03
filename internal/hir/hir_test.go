package hir_test

import (
	"context"
	"testing"

	"github.com/dusti/ts2go/internal/frontend/tsapi"
	"github.com/dusti/ts2go/internal/hir"
	"github.com/dusti/ts2go/internal/source"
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

func TestParseNumber(t *testing.T) {
	for text, want := range map[string]float64{"10": 10, "0x10": 16, "1e3": 1000, ".5": 0.5} {
		got, err := hir.ParseNumber(text)
		if err != nil || got != want {
			t.Fatalf("ParseNumber(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
}

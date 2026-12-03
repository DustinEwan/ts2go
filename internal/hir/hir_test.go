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

func TestParseNumber(t *testing.T) {
	for text, want := range map[string]float64{"10": 10, "0x10": 16, "1e3": 1000, ".5": 0.5} {
		got, err := hir.ParseNumber(text)
		if err != nil || got != want {
			t.Fatalf("ParseNumber(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
}

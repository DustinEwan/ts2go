package lower_test

import (
	"context"
	"testing"

	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/mir"
	"github.com/DustinEwan/ts2go/internal/source"
)

func lowerSource(t *testing.T, src string) *mir.Program {
	t.Helper()
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), []source.Input{{Path: "main.ts", Text: src}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return lower.Lower(hir.Build(snap, "main.ts"))
}

func TestLowerDetectsTopLevelAwait(t *testing.T) {
	if lowerSource(t, `async function f(): Promise<number> { await Promise.resolve(1); return 1; } f();`).AsyncEntry {
		t.Fatal("awaits inside a function must not force an async program entry")
	}
	if !lowerSource(t, `async function f(): Promise<number> { return 1; } export {}; const v = await f();`).AsyncEntry {
		t.Fatal("top-level await must force an async program entry")
	}
	if !lowerSource(t, `declare function print(value: string): void; const obj = { a: await Promise.resolve(1) }; print(String(obj.a));`).AsyncEntry {
		t.Fatal("top-level await inside an object literal must force an async program entry")
	}
}

func TestLowerIsDeterministic(t *testing.T) {
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), []source.Input{{Path: "main.ts", Text: "function f(a: number): number { return a + 1; } f(2);"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := hir.Build(snap, "main.ts")
	first := lower.Lower(p)
	second := lower.Lower(p)
	if len(first.Names) != len(second.Names) {
		t.Fatal("name counts differ")
	}
	for k, v := range first.Names {
		if second.Names[k] != v {
			t.Fatalf("non-deterministic name for %s: %q vs %q", k, v, second.Names[k])
		}
	}
	op, ok := first.Op(hir.JSAdd)
	if !ok || op != "Add" {
		t.Fatalf("JS.Add must lower to runtime Add, got %q, %v", op, ok)
	}
}

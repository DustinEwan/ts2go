package ts2go_test

// Library consumer round-trip (Phase D4 / criterion c17): the typed-wrapper ABI
// extends beyond scalars to the opaque value types `any`/`unknown`, which map
// losslessly to tsgo.Value. This test compiles a TypeScript library exporting
// `any`/`unknown`/`number` functions, generates the importable Go package, and
// runs a Go consumer that calls each typed wrapper — proving the opaque-value
// mapping round-trips losslessly at runtime (not merely by construction) and
// that a library consumer works end-to-end.
//
// Mirrors the dual-run harness: direct tsapi snapshot (build-cache bypassing),
// skipped when tsapi or the go toolchain is unavailable.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/frontend/validate"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
)

const d4LibSource = `export function passthrough(value: any): any {
  return value;
}
export function identity(value: unknown): unknown {
  return value;
}
export function add(a: number, b: number): number {
  return a + b;
}
`

const d4ConsumerMain = `package main

import (
	"fmt"
	"os"

	"example.com/d4roundtrip/generated"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func main() {
	// Opaque-value typed wrappers (any/unknown -> tsgo.Value) must round-trip
	// losslessly (identity mapping, no coercion).
	num := tsgo.Number(42)
	gotNum := generated.PassthroughTyped(num)
	if !tsgo.StrictEqual(gotNum, num) || tsgo.Num(gotNum) != 42 {
		fmt.Println("FAIL: number round-trip through PassthroughTyped")
		os.Exit(1)
	}
	str := tsgo.String("héllo 🎌 wörld")
	gotStr := generated.PassthroughTyped(str)
	if !tsgo.StrictEqual(gotStr, str) || tsgo.UTF16ToGo(gotStr) != tsgo.UTF16ToGo(str) {
		fmt.Println("FAIL: string round-trip through PassthroughTyped")
		os.Exit(1)
	}
	b := tsgo.Bool(true)
	if !tsgo.StrictEqual(generated.IdentityTyped(b), b) {
		fmt.Println("FAIL: bool round-trip through IdentityTyped")
		os.Exit(1)
	}
	// Scalar typed wrapper (number) still works — existing behavior preserved.
	if generated.AddTyped(1, 2) != 3 {
		fmt.Println("FAIL: AddTyped scalar")
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`

func TestLibraryTypedWrapperRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("library round-trip requires tsapi + go build")
	}
	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	// Throwaway TypeScript library project exporting any/unknown/number functions.
	projDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, "index.ts"), []byte(d4LibSource), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgJSON := "{\n  \"entry\": \"index.ts\",\n  \"outDir\": \"build\",\n  \"module\": \"example.com/d4roundtrip\",\n  \"strict\": true\n}\n"
	if err := os.WriteFile(filepath.Join(projDir, "ts2go.json"), []byte(cfgJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(projDir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	inputs, err := config.DiscoverInputs(cfg)
	if err != nil {
		t.Fatalf("discover inputs: %v", err)
	}
	if err := config.ResolvePackageAliases(&cfg, &inputs); err != nil {
		t.Fatalf("resolve aliases: %v", err)
	}
	snap, err := client.Snapshot(context.Background(), inputs, cfg.CompilerOptions)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	entry := config.EntryPath(cfg, inputs)
	result := validate.Validate(snap, entry, config.ModuleAliasNames(cfg)...)
	if result.Diagnostics.HasErrors() {
		t.Fatalf("validation errors: %v", result.Diagnostics)
	}
	program := hir.Build(snap, entry)

	lowered := lower.LowerWithOptions(program, lower.LowerOptions{
		Library: true,
		Package: "generated",
	})
	generatedCode, _, err := golang.EmitWithMap(lowered)
	if err != nil {
		t.Fatalf("emit library: %v", err)
	}
	// The opaque-value mapping must produce typed wrappers over tsgo.Value while
	// the scalar wrapper keeps its float64 signature.
	for _, want := range []string{
		"func PassthroughTyped(arg0 tsgo.Value) tsgo.Value",
		"func IdentityTyped(arg0 tsgo.Value) tsgo.Value",
		"func AddTyped(arg0 float64, arg1 float64) float64",
	} {
		if !strings.Contains(string(generatedCode), want) {
			t.Errorf("generated library missing %q", want)
		}
	}

	// Consumer module: generated library + a Go consumer exercising the wrappers.
	consumerDir := t.TempDir()
	genDir := filepath.Join(consumerDir, "generated")
	if err := os.MkdirAll(genDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(genDir, "generated.go"), generatedCode, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(consumerDir, "main.go"), []byte(d4ConsumerMain), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod := "module example.com/d4roundtrip\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => " + filepath.ToSlash(repoRoot) + "\n"
	if err := os.WriteFile(filepath.Join(consumerDir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}

	build := exec.Command("go", "build", "-o", filepath.Join(consumerDir, "consumer"), ".")
	build.Dir = consumerDir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build consumer: %v\n%s", err, out)
	}
	cmd := exec.Command(filepath.Join(consumerDir, "consumer"))
	var gotOut strings.Builder
	cmd.Stdout = &gotOut
	cmd.Stderr = &gotOut
	runErr := cmd.Run()
	if runErr != nil {
		t.Fatalf("run consumer: %v\n%s", runErr, gotOut.String())
	}
	if !strings.Contains(gotOut.String(), "PASS") {
		t.Errorf("consumer did not report PASS:\n%s", gotOut.String())
	}
}

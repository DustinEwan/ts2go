package golang

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/mir"
)

func TestExportedGoNameRule(t *testing.T) {
	cases := map[string]string{
		"add":        "Add",
		"HTTPServer": "HTTPServer",
		"loadURL":    "LoadURL",
		"default":    "Default",
		"type":       "Type_",
		"2fa":        "_2fa",
		"foo-bar":    "Foo_bar",
		"__private":  "Private",
	}
	for input, want := range cases {
		if got := exportedGoName(input); got != want {
			t.Errorf("exportedGoName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestEmitLibraryABIShape(t *testing.T) {
	p := &hir.Program{
		Files: []*hir.File{{
			Path: "index.ts",
			Statements: []*hir.Stmt{{
				Kind: hir.StmtFunction,
				Decl: &hir.Decl{
					Kind:     hir.DeclFunction,
					Name:     "HTTPServer",
					Symbol:   "s1",
					Type:     "number",
					Exported: true,
					Params:   []*hir.Param{{Name: "port", Symbol: "p1", Type: "number"}},
				},
			}},
		}},
	}
	program := &mir.Program{
		HIR:         p,
		Library:     true,
		Package:     "generated",
		HostImport:  "example.com/app/hostcalls",
		HostPackage: "hostcalls",
		HostABI:     "example/v1",
		SourceHash:  "abc123",
	}
	generated, _, err := EmitWithMap(program)
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, want := range []string{
		`const HostABI = "example/v1"`,
		"const HostABIVersion uint64 = ",
		`hostcalls "example.com/app/hostcalls"`,
		"hostcalls.TS2GO_HOST_ABI_VERSION",
		"func HTTPServer(args ...tsgo.Value) tsgo.Value",
		"func HTTPServerTyped(arg0 float64) float64",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated Go missing %q:\n%s", want, text)
		}
	}
}

func TestEmitLibraryTypedWrapperOpaqueValue(t *testing.T) {
	// D4 (c17): the typed wrapper ABI extends beyond scalars to the opaque value
	// types `any`/`unknown`, which map losslessly to tsgo.Value. The mapping must
	// be identity: no scalar coercion may be introduced (that would make the
	// losslessness claim false).
	p := &hir.Program{
		Files: []*hir.File{{
			Path: "index.ts",
			Statements: []*hir.Stmt{
				{
					Kind: hir.StmtFunction,
					Decl: &hir.Decl{
						Kind:     hir.DeclFunction,
						Name:     "passthrough",
						Symbol:   "s1",
						Type:     "any",
						Exported: true,
						Params:   []*hir.Param{{Name: "value", Symbol: "p1", Type: "any"}},
					},
				},
				{
					Kind: hir.StmtFunction,
					Decl: &hir.Decl{
						Kind:     hir.DeclFunction,
						Name:     "identity",
						Symbol:   "s2",
						Type:     "unknown",
						Exported: true,
						Params:   []*hir.Param{{Name: "value", Symbol: "p2", Type: "unknown"}},
					},
				},
			},
		}},
	}
	program := &mir.Program{
		HIR:         p,
		Library:     true,
		Package:     "generated",
		HostImport:  "example.com/app/hostcalls",
		HostPackage: "hostcalls",
		HostABI:     "example/v1",
		SourceHash:  "abc123",
	}
	generated, _, err := EmitWithMap(program)
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	for _, want := range []string{
		"func PassthroughTyped(arg0 tsgo.Value) tsgo.Value",
		"func IdentityTyped(arg0 tsgo.Value) tsgo.Value",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("generated Go missing %q:\n%s", want, text)
		}
	}
	// Losslessness: the opaque-value mapping is identity, so no scalar coercion
	// may appear anywhere in the generated library for an any/unknown-only program.
	for _, coerce := range []string{".ToNumber()", ".GoString()", ".ToBoolean()", "tsgo.Number(", "tsgo.String(", "tsgo.Bool("} {
		if strings.Contains(text, coerce) {
			t.Errorf("opaque-value mapping must be identity but found coercion %q:\n%s", coerce, text)
		}
	}
}

func TestABIHashIsStable(t *testing.T) {
	if ABIHash("example/v1") != ABIHash("example/v1") {
		t.Fatal("ABI hash is not stable")
	}
	if ABIHash("example/v1") == ABIHash("example/v2") {
		t.Fatal("different ABIs produced the same fingerprint")
	}
}

func TestGeneratedHostABIAssertionCompiles(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain unavailable")
	}
	repoRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module probe\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => %s\n", filepath.ToSlash(repoRoot))
	const abi = "contract/v1"
	program := &mir.Program{
		HIR:         &hir.Program{Files: []*hir.File{{Path: "index.ts"}}},
		Library:     true,
		Package:     "generated",
		HostImport:  "probe/host",
		HostPackage: "host",
		HostABI:     abi,
	}
	generated, _, err := EmitWithMap(program)
	if err != nil {
		t.Fatal(err)
	}
	text := string(generated)
	if !strings.Contains(text, "host \"probe/host\"") {
		t.Fatalf("generated import alias is not stable:\n%s", text)
	}
	for _, tc := range []struct {
		name    string
		version uint64
		wantOK  bool
	}{
		{"matching", ABIHash(abi), true},
		{"mismatched", ABIHash(abi) + 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProbeFile(t, dir, "go.mod", goMod)
			writeProbeFile(t, dir, "host/host.go", fmt.Sprintf("package host\n\nconst TS2GO_HOST_ABI_VERSION uint64 = %d\n", tc.version))
			writeProbeFile(t, filepath.Join(dir, "generated"), "generated.go", text)
			cmd := exec.Command(goBin, "build", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
			out, err := cmd.CombinedOutput()
			if tc.wantOK && err != nil {
				t.Fatalf("matching ABI failed to compile: %v\n%s", err, out)
			}
			if !tc.wantOK && err == nil {
				t.Fatalf("mismatched ABI version %d compiled", tc.version)
			}
		})
	}
}

func writeProbeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

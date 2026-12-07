package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/source"
)

func TestLibraryConfigHashIncludesHostABI(t *testing.T) {
	t.Parallel()
	cfg := config.Config{Package: "generated", HostImport: "example.com/app/host", Strict: true}
	before := libraryConfigHash(cfg)
	cfg.HostABI = "example/v1"
	after := libraryConfigHash(cfg)
	if before == after {
		t.Fatal("config hash did not change when host ABI changed")
	}
}

func TestCheckLibraryArtifact(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	c := &compiled{
		cfg: config.Config{
			Root:        dir,
			OutDir:      "build",
			Package:     "generated",
			HostImport:  "example.com/app/host",
			HostPackage: "host",
			HostABI:     "example/v1",
			Strict:      true,
		},
		inputs: []source.Input{{Path: "main.ts", Text: "export function add(a: number, b: number): number { return a + b; }"}},
	}
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := newLibraryManifest(c, sourceHash(c.inputs))
	hash := manifest.SourceHash
	generated := fmt.Sprintf("package generated\n\nconst SourceHash = %q\nconst RuntimeVersion = %q\nconst HostABI = %q\nconst HostABIVersion uint64 = %d\n",
		hash, pinnedTSGoRuntime, c.cfg.HostABI, golang.ABIHash(c.cfg.HostABI))
	if err := os.WriteFile(filepath.Join(dir, "build", "generated.go"), []byte(generated), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLibraryManifest(c, manifest); err != nil {
		t.Fatal(err)
	}
	if code := checkLibraryArtifact(c, false); code != 0 {
		t.Fatalf("fresh library failed check with code %d", code)
	}

	manifestPath := filepath.Join(dir, "build", "manifest.json")
	if err := os.WriteFile(manifestPath, []byte(`{"schemaVersion":1,"hostABI":"wrong"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := checkLibraryArtifact(c, false); code == 0 {
		t.Fatal("stale manifest passed check")
	}
}

func TestManifestSourceHashCoversFullIdentity(t *testing.T) {
	t.Parallel()
	c := &compiled{
		cfg: config.Config{
			Root:               t.TempDir(),
			OutDir:             "build",
			Package:            "generated",
			HostABI:            "example/v1",
			Strict:             true,
			AutoPackageAliases: true,
			ModuleAliases:      map[string]string{"api": "api.ts"},
		},
		inputs: []source.Input{{Path: "main.ts", Text: "export function f(): void {}"}},
	}
	m := newLibraryManifest(c, sourceHash(c.inputs))
	if len(m.DependencyLocks) != 1 {
		t.Fatalf("dependency locks = %d, want 1", len(m.DependencyLocks))
	}
	if m.ModuleResolution != "node+aliases" {
		t.Fatalf("moduleResolution = %q", m.ModuleResolution)
	}
	if m.SourceHash != canonicalSourceHash(m) {
		t.Fatal("sourceHash is not the canonical identity hash")
	}

	changed := *c
	changed.cfg.ModuleAliases = map[string]string{"api": "api2.ts"}
	changed.inputs = append([]source.Input(nil), c.inputs...)
	if newLibraryManifest(&changed, sourceHash(changed.inputs)).SourceHash == m.SourceHash {
		t.Fatal("identity hash did not change on alias target drift")
	}
	changed = *c
	changed.cfg.Strict = false
	if newLibraryManifest(&changed, sourceHash(changed.inputs)).SourceHash == m.SourceHash {
		t.Fatal("identity hash did not change on config drift")
	}
	changed = *c
	changed.cfg.HostABI = "example/v2"
	if newLibraryManifest(&changed, sourceHash(changed.inputs)).SourceHash == m.SourceHash {
		t.Fatal("identity hash did not change on ABI drift")
	}
}

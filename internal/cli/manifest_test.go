package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/dusti/ts2go/internal/config"
	"github.com/dusti/ts2go/internal/source"
)

func TestLibraryConfigHashIncludesHostABI(t *testing.T) {
	t.Parallel()
	cfg := config.Config{Package: "generated", HostImport: "example.com/app/host", Strict: true}
	before := libraryConfigHash(cfg)
	cfg.HostABI = "micropi/v1"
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
			HostABI:     "micropi/v1",
			Strict:      true,
		},
		inputs: []source.Input{{Path: "main.ts", Text: "export function add(a: number, b: number): number { return a + b; }"}},
	}
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	hash := sourceHash(c.inputs)
	generated := fmt.Sprintf("package generated\n\nconst SourceHash = %q\nconst HostABI = %q\n", hash, c.cfg.HostABI)
	if err := os.WriteFile(filepath.Join(dir, "build", "generated.go"), []byte(generated), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLibraryManifest(c, newLibraryManifest(c, hash)); err != nil {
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

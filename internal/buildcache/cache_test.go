package buildcache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/source"
)

func testContext() Context {
	return Context{
		TypeScriptVersion: "5.9.3",
		SchemaVersion:     frontendast.SchemaVersion,
		BridgeHash:        "bridge-hash",
		GoVersion:         "go1.26.8",
		CompilerVersion:   "1",
	}
}

func testSnapshot() *frontendast.Snapshot {
	return &frontendast.Snapshot{
		SchemaVersion:     frontendast.SchemaVersion,
		TypeScriptVersion: "5.9.3",
	}
}

func TestKeyCoversAllInputsAndContext(t *testing.T) {
	ctx := testContext()
	inputs := []source.Input{{Path: "main.ts", Text: "print(1);"}}
	options := map[string]any{"strict": true}
	base := Key(inputs, options, ctx)
	if again := Key(inputs, options, ctx); again != base {
		t.Fatal("key is not deterministic")
	}
	if got := Key([]source.Input{{Path: "main.ts", Text: "print(2);"}}, options, ctx); got == base {
		t.Fatal("source text does not affect key")
	}
	if got := Key(inputs, map[string]any{"strict": false}, ctx); got == base {
		t.Fatal("compiler options do not affect key")
	}
	other := ctx
	other.BridgeHash = "changed"
	if got := Key(inputs, options, other); got == base {
		t.Fatal("bridge fingerprint does not affect key")
	}
	other = ctx
	other.SchemaVersion++
	if got := Key(inputs, options, other); got == base {
		t.Fatal("schema version does not affect key")
	}
}

func TestSnapshotSharedAcrossProjectsAndProcesses(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	ctx := testContext()
	key := Key([]source.Input{{Path: "main.ts", Text: "print(1);"}}, nil, ctx)

	projectA := t.TempDir()
	projectB := t.TempDir()
	a := Load(projectA, ctx)
	if err := a.Put(key, testSnapshot()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(projectA, ".ts2go", "cache.json")); err != nil {
		t.Fatal(err)
	}
	if _, ok := Load(projectA, ctx).Snapshot(key); !ok {
		t.Fatal("snapshot not reused in source project")
	}
	b := Load(projectB, ctx)
	if got, ok := b.Snapshot(key); !ok || got.SchemaVersion != frontendast.SchemaVersion {
		t.Fatal("snapshot not reused across projects")
	}
	if err := b.Put(key, testSnapshot()); err != nil {
		t.Fatal(err)
	}
}

func TestStaleEntriesAreRejected(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	ctx := testContext()
	key := Key([]source.Input{{Path: "main.ts", Text: "print(1);"}}, nil, ctx)
	project := t.TempDir()
	if err := Load(project, ctx).Put(key, testSnapshot()); err != nil {
		t.Fatal(err)
	}

	stale := ctx
	stale.BridgeHash = "older-bridge"
	if _, ok := Load(project, stale).Snapshot(key); ok {
		t.Fatal("stale bridge fingerprint was reused")
	}
	stale = ctx
	stale.SchemaVersion--
	if _, ok := Load(project, stale).Snapshot(key); ok {
		t.Fatal("stale schema was reused")
	}

	// A matching index entry whose blob was written by an older schema is also
	// rejected, protecting against a partially migrated shared cache.
	blobFile := blobPath(key)
	data, err := json.Marshal(blob{
		Key:               key,
		SchemaVersion:     ctx.SchemaVersion,
		TypeScriptVersion: ctx.TypeScriptVersion,
		BridgeHash:        ctx.BridgeHash,
		GoVersion:         ctx.GoVersion,
		CompilerVersion:   ctx.CompilerVersion,
		Snapshot:          &frontendast.Snapshot{SchemaVersion: frontendast.SchemaVersion - 1, TypeScriptVersion: ctx.TypeScriptVersion},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blobFile, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := Load(project, ctx).Snapshot(key); ok {
		t.Fatal("stale blob schema was reused")
	}
}

func TestConcurrentWriters(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	ctx := testContext()
	key := Key([]source.Input{{Path: "main.ts", Text: "print(1);"}}, nil, ctx)
	project := t.TempDir()

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Load(project, ctx).Put(key, testSnapshot())
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := Load(project, ctx).Snapshot(key); !ok {
		t.Fatal("snapshot lost after concurrent writes")
	}
	matches, err := filepath.Glob(filepath.Join(SharedDir(), "*", "*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v", matches)
	}
}

func TestIndexVersionMismatchDiscardsCache(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".ts2go", "cache.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"entries":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c := Load(root, testContext())
	if len(c.Entries) != 0 {
		t.Fatalf("stale index was loaded: %v", c.Entries)
	}
}

// Package buildcache stores frontend snapshots between builds.
//
// Snapshots are content-addressed and shared across projects and processes.
// The project-local .ts2go/cache.json is a small index that points at blobs in
// the shared cache directory.
package buildcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/source"
)

// FormatVersion is the on-disk index format version. It is kept in lockstep
// with the AST schema version so a format change can never reuse stale data.
const FormatVersion = 3

// Context captures every toolchain input that affects a frontend snapshot.
type Context struct {
	TypeScriptVersion string
	SchemaVersion     int
	BridgeHash        string
	GoVersion         string
	CompilerVersion   string
}

// Entry is one content-addressed snapshot reference in a project index.
type Entry struct {
	Key               string `json:"key"`
	Blob              string `json:"blob"`
	SchemaVersion     int    `json:"schemaVersion"`
	TypeScriptVersion string `json:"typescriptVersion"`
	BridgeHash        string `json:"bridgeHash"`
	GoVersion         string `json:"goVersion"`
	CompilerVersion   string `json:"compilerVersion"`
}

// blob is the content-addressed cache payload. Metadata is stored alongside
// the snapshot so a stale blob cannot be accepted by key alone.
type blob struct {
	Key               string                `json:"key"`
	SchemaVersion     int                   `json:"schemaVersion"`
	TypeScriptVersion string                `json:"typescriptVersion"`
	BridgeHash        string                `json:"bridgeHash"`
	GoVersion         string                `json:"goVersion"`
	CompilerVersion   string                `json:"compilerVersion"`
	Snapshot          *frontendast.Snapshot `json:"snapshot"`
}

// Cache is the project-local snapshot index.
type Cache struct {
	Version int              `json:"version"`
	Entries map[string]Entry `json:"entries"`

	root string
	ctx  Context
}

// Load reads the project index, discarding entries that cannot match ctx.
func Load(root string, ctx Context) *Cache {
	c := &Cache{Version: FormatVersion, Entries: make(map[string]Entry), root: root, ctx: ctx}
	data, err := os.ReadFile(indexPath(root))
	if err != nil {
		return c
	}
	var stored Cache
	if err := json.Unmarshal(data, &stored); err != nil || stored.Version != FormatVersion {
		return c
	}
	for key, entry := range stored.Entries {
		if key != entry.Key || !entry.matches(ctx) || !filepath.IsAbs(entry.Blob) {
			continue
		}
		c.Entries[key] = entry
	}
	return c
}

// Snapshot returns the cached snapshot for key, if its blob and metadata are
// still valid. Legacy inline snapshots are intentionally ignored: the schema
// bump makes them unusable.
func (c *Cache) Snapshot(key string) (*frontendast.Snapshot, bool) {
	path := blobPath(key)
	if entry, ok := c.Entries[key]; ok {
		if !entry.matches(c.ctx) || !filepath.IsAbs(entry.Blob) {
			return nil, false
		}
		path = entry.Blob
	}
	// A blob found by key is valid in projects that never wrote a local index,
	// but its embedded metadata still has to match the current toolchain.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var stored blob
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, false
	}
	if stored.Key != key || !stored.matches(c.ctx) || stored.Snapshot == nil {
		return nil, false
	}
	snapshot := stored.Snapshot
	if snapshot.SchemaVersion != c.ctx.SchemaVersion || snapshot.TypeScriptVersion != c.ctx.TypeScriptVersion {
		return nil, false
	}
	for i := range snapshot.Files {
		snapshot.Files[i] = frontendast.AnnotateFile(snapshot.Files[i])
	}
	return snapshot, true
}

// Put writes snapshot to the shared cache and updates the project index.
func (c *Cache) Put(key string, snapshot *frontendast.Snapshot) error {
	if snapshot == nil {
		return errors.New("nil snapshot")
	}
	if snapshot.SchemaVersion != c.ctx.SchemaVersion || snapshot.TypeScriptVersion != c.ctx.TypeScriptVersion {
		return fmt.Errorf("snapshot metadata mismatch: schema=%d typescript=%s", snapshot.SchemaVersion, snapshot.TypeScriptVersion)
	}
	path := blobPath(key)
	data, err := json.Marshal(blob{
		Key:               key,
		SchemaVersion:     c.ctx.SchemaVersion,
		TypeScriptVersion: c.ctx.TypeScriptVersion,
		BridgeHash:        c.ctx.BridgeHash,
		GoVersion:         c.ctx.GoVersion,
		CompilerVersion:   c.ctx.CompilerVersion,
		Snapshot:          snapshot,
	})
	if err != nil {
		return err
	}
	if err := writeAtomic(path, data); err != nil {
		return err
	}
	c.Entries[key] = Entry{
		Key:               key,
		Blob:              path,
		SchemaVersion:     c.ctx.SchemaVersion,
		TypeScriptVersion: c.ctx.TypeScriptVersion,
		BridgeHash:        c.ctx.BridgeHash,
		GoVersion:         c.ctx.GoVersion,
		CompilerVersion:   c.ctx.CompilerVersion,
	}
	return c.save()
}

func (c *Cache) save() error {
	path := indexPath(c.root)
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

func (b blob) matches(ctx Context) bool {
	return b.SchemaVersion == ctx.SchemaVersion &&
		b.TypeScriptVersion == ctx.TypeScriptVersion &&
		b.BridgeHash == ctx.BridgeHash &&
		b.GoVersion == ctx.GoVersion &&
		b.CompilerVersion == ctx.CompilerVersion
}

func (e Entry) matches(ctx Context) bool {
	return e.SchemaVersion == ctx.SchemaVersion &&
		e.TypeScriptVersion == ctx.TypeScriptVersion &&
		e.BridgeHash == ctx.BridgeHash &&
		e.GoVersion == ctx.GoVersion &&
		e.CompilerVersion == ctx.CompilerVersion
}

// Key hashes all inputs and toolchain metadata that affect a frontend snapshot.
func Key(inputs []source.Input, compilerOptions map[string]any, ctx Context) string {
	h := sha256.New()
	fmt.Fprintf(h, "snapshot-v%d\x00", ctx.SchemaVersion)
	fmt.Fprintf(h, "typescript=%s\x00", ctx.TypeScriptVersion)
	fmt.Fprintf(h, "bridge=%s\x00", ctx.BridgeHash)
	fmt.Fprintf(h, "go=%s\x00", ctx.GoVersion)
	fmt.Fprintf(h, "compiler=%s\x00", ctx.CompilerVersion)
	paths := make([]string, 0, len(inputs))
	byPath := make(map[string]string, len(inputs))
	for _, in := range inputs {
		paths = append(paths, in.Path)
		byPath[in.Path] = in.Text
	}
	sort.Strings(paths)
	for _, path := range paths {
		fmt.Fprintf(h, "\x01%s\x00%s\x00", path, byPath[path])
	}
	keys := make([]string, 0, len(compilerOptions))
	for k := range compilerOptions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(h, "\x02%s=%s\x00", k, stringify(compilerOptions[k]))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SharedDir is the content-addressed snapshot store used by all projects.
func SharedDir() string {
	if dir := os.Getenv("TS2GO_CACHE_DIR"); dir != "" {
		return dir
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "ts2go", fmt.Sprintf("snapshots-v%d", FormatVersion))
}

func indexPath(root string) string {
	return filepath.Join(root, ".ts2go", "cache.json")
}

func blobPath(key string) string {
	prefix := key
	if len(prefix) > 2 {
		prefix = prefix[:2]
	}
	return filepath.Join(SharedDir(), prefix, key+".json")
}

func stringify(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// writeAtomic publishes data using a temp file and rename while holding a
// cross-process lock. A stale lock is reclaimed after 30 seconds.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := withLock(path, func() error {
		tmp, err := os.CreateTemp(dir, ".ts2go-*.tmp")
		if err != nil {
			return err
		}
		name := tmp.Name()
		defer os.Remove(name)
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Sync(); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		return os.Rename(name, path)
	}); err != nil {
		return err
	}
	return nil
}

func withLock(path string, fn func() error) error {
	lock := path + ".lock"
	deadline := time.Now().Add(5 * time.Second)
	for {
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = f.WriteString(strconv.Itoa(os.Getpid()))
			_ = f.Close()
			defer os.Remove(lock)
			return fn()
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if info, statErr := os.Stat(lock); statErr == nil && time.Since(info.ModTime()) > 30*time.Second {
			_ = os.Remove(lock)
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout acquiring cache lock %s", lock)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

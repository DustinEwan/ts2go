// Package buildcache stores frontend snapshots between builds.
package buildcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	frontendast "github.com/dusti/ts2go/internal/frontend/ast"
	"github.com/dusti/ts2go/internal/source"
)

const cacheVersion = 1

type Entry struct {
	Key      string                `json:"key"`
	Snapshot *frontendast.Snapshot `json:"snapshot"`
}

type Cache struct {
	Version int              `json:"version"`
	Entries map[string]Entry `json:"entries"`
}

func Load(root string) *Cache {
	path := filepath.Join(root, ".ts2go", "cache.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return &Cache{Version: cacheVersion, Entries: make(map[string]Entry)}
	}
	var c Cache
	if err := json.Unmarshal(data, &c); err != nil || c.Version != cacheVersion || c.Entries == nil {
		return &Cache{Version: cacheVersion, Entries: make(map[string]Entry)}
	}
	return &c
}

func (c *Cache) Save(root string) error {
	path := filepath.Join(root, ".ts2go", "cache.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Key hashes all inputs and compiler options that affect the frontend snapshot.
func Key(inputs []source.Input, compilerOptions map[string]any, expectedTypeScript string) string {
	h := sha256.New()
	h.Write([]byte(cacheVersionKey()))
	h.Write([]byte("\x00" + expectedTypeScript + "\x00"))
	paths := make([]string, 0, len(inputs))
	byPath := make(map[string]string, len(inputs))
	for _, in := range inputs {
		paths = append(paths, in.Path)
		byPath[in.Path] = in.Text
	}
	sort.Strings(paths)
	for _, path := range paths {
		h.Write([]byte("\x01" + path + "\x00" + byPath[path] + "\x00"))
	}
	keys := make([]string, 0, len(compilerOptions))
	for k := range compilerOptions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte("\x02" + k + "=" + stringify(compilerOptions[k]) + "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func cacheVersionKey() string {
	return "snapshot-v1"
}

func stringify(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

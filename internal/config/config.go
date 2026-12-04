// Package config loads ts2go configuration and discovers inputs deterministically.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dusti/ts2go/internal/source"
)

type Config struct {
	Entry              string            `json:"entry,omitempty"`
	Include            []string          `json:"include,omitempty"`
	Exclude            []string          `json:"exclude,omitempty"`
	OutDir             string            `json:"outDir,omitempty"`
	Module             string            `json:"module,omitempty"`
	Strict             bool              `json:"strict"`
	CompilerOptions    map[string]any    `json:"compilerOptions,omitempty"`
	Library            bool              `json:"library,omitempty"`
	Package            string            `json:"package,omitempty"`
	HostImport         string            `json:"hostImport,omitempty"`
	HostPackage        string            `json:"hostPackage,omitempty"`
	HostABI            string            `json:"hostABI,omitempty"`
	ModuleAliases      map[string]string `json:"moduleAliases,omitempty"`
	AutoPackageAliases bool              `json:"autoPackageAliases,omitempty"`

	Root string `json:"-"`
}

func Default(root string) Config {
	return Config{
		Root:               root,
		Strict:             true,
		OutDir:             "build",
		Module:             "example.com/ts2go/generated",
		AutoPackageAliases: true,
	}
}

func Load(root string) (Config, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Config{}, err
	}
	cfg := Default(root)
	path := filepath.Join(root, "ts2go.json")
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, err
	}
	cfg.Root = root

	tsconfig := filepath.Join(root, "tsconfig.json")
	if data, err := os.ReadFile(tsconfig); err == nil {
		var parsed struct {
			CompilerOptions map[string]any `json:"compilerOptions"`
		}
		if err := json.Unmarshal(data, &parsed); err != nil {
			return Config{}, fmt.Errorf("parse %s: %w", tsconfig, err)
		}
		if cfg.CompilerOptions == nil {
			cfg.CompilerOptions = make(map[string]any)
		}
		for k, v := range parsed.CompilerOptions {
			if _, exists := cfg.CompilerOptions[k]; !exists {
				cfg.CompilerOptions[k] = v
			}
		}
	}
	if cfg.Strict {
		if cfg.CompilerOptions == nil {
			cfg.CompilerOptions = make(map[string]any)
		}
		if _, exists := cfg.CompilerOptions["strict"]; !exists {
			cfg.CompilerOptions["strict"] = true
		}
	}
	if err := applyModuleAliases(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func isExcluded(rel string, excludes []string) bool {
	rel = filepath.ToSlash(rel)
	for _, ex := range excludes {
		ex = filepath.ToSlash(ex)
		if rel == ex || strings.HasPrefix(rel, strings.TrimSuffix(ex, "/")+"/") {
			return true
		}
	}
	return false
}

// DiscoverInputs reads all included TypeScript files in lexical order.
func DiscoverInputs(cfg Config) ([]source.Input, error) {
	roots := cfg.Include
	if len(roots) == 0 {
		roots = []string{"."}
	}
	defaultExcludes := []string{".git", "node_modules", "build", "dist", ".ts2go"}
	excludes := append(defaultExcludes, cfg.Exclude...)

	var paths []string
	seen := make(map[string]bool)
	for _, root := range roots {
		abs := root
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cfg.Root, root)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", root, err)
		}
		if info.Mode().IsRegular() {
			rel, err := filepath.Rel(cfg.Root, abs)
			if err != nil {
				return nil, err
			}
			paths = append(paths, filepath.ToSlash(rel))
			continue
		}
		err = filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(cfg.Root, path)
			if err != nil {
				return err
			}
			relSlash := filepath.ToSlash(rel)
			if d.IsDir() {
				if relSlash == "." {
					return nil
				}
				if isExcluded(relSlash, excludes) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(relSlash, ".ts") || strings.HasSuffix(relSlash, ".d.ts") {
				return nil
			}
			if isExcluded(relSlash, excludes) {
				return nil
			}
			paths = append(paths, relSlash)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	aliasPaths, err := moduleAliasPaths(cfg)
	if err != nil {
		return nil, err
	}
	paths = append(paths, aliasPaths...)

	sort.Strings(paths)
	var inputs []source.Input
	for _, rel := range paths {
		if seen[rel] {
			continue
		}
		seen[rel] = true
		data, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, source.Input{Path: rel, Text: string(data)})
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("no TypeScript inputs found under %s", cfg.Root)
	}
	if cfg.Entry != "" {
		entry := filepath.ToSlash(filepath.Clean(cfg.Entry))
		found := false
		for _, in := range inputs {
			if in.Path == entry {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("entry %q not found in discovered inputs", cfg.Entry)
		}
	}
	return inputs, nil
}

func EntryPath(cfg Config, inputs []source.Input) string {
	if cfg.Entry != "" {
		return filepath.ToSlash(filepath.Clean(cfg.Entry))
	}
	for _, candidate := range []string{"src/main.ts", "main.ts", "index.ts"} {
		for _, in := range inputs {
			if in.Path == candidate {
				return candidate
			}
		}
	}
	return inputs[0].Path
}

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// AddModuleAliases merges generated aliases into the configuration and
// refreshes TypeScript path mappings.
func AddModuleAliases(cfg *Config, aliases map[string]string) error {
	if cfg.ModuleAliases == nil {
		cfg.ModuleAliases = make(map[string]string)
	}
	for name, target := range aliases {
		cfg.ModuleAliases[name] = target
	}
	return applyModuleAliases(cfg)
}

// applyModuleAliases exposes configured aliases to the TypeScript compiler as
// path mappings. The virtual filesystem in tools/tsapi resolves those paths to
// the same source files DiscoverInputs passes to the compiler.
func applyModuleAliases(cfg *Config) error {
	for alias, target := range cfg.ModuleAliases {
		if alias == "" {
			return fmt.Errorf("moduleAliases contains an empty specifier")
		}
		if _, err := checkAliasTarget(cfg.Root, target); err != nil {
			return fmt.Errorf("moduleAliases[%q]: %w", alias, err)
		}
	}
	if len(cfg.ModuleAliases) == 0 {
		return nil
	}
	if cfg.CompilerOptions == nil {
		cfg.CompilerOptions = make(map[string]any)
	}
	if _, exists := cfg.CompilerOptions["baseUrl"]; !exists {
		cfg.CompilerOptions["baseUrl"] = "."
	}
	paths, ok := cfg.CompilerOptions["paths"].(map[string]any)
	if !ok {
		paths = make(map[string]any)
	}
	for alias, target := range cfg.ModuleAliases {
		paths[alias] = []any{filepath.ToSlash(filepath.Clean(target))}
	}
	cfg.CompilerOptions["paths"] = paths
	return nil
}

func moduleAliasPaths(cfg Config) ([]string, error) {
	paths := make([]string, 0, len(cfg.ModuleAliases))
	seen := make(map[string]bool)
	for alias, target := range cfg.ModuleAliases {
		rel, err := checkAliasTarget(cfg.Root, target)
		if err != nil {
			return nil, fmt.Errorf("moduleAliases[%q]: %w", alias, err)
		}
		if !seen[rel] {
			seen[rel] = true
			paths = append(paths, rel)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func checkAliasTarget(root, target string) (string, error) {
	if target == "" {
		return "", fmt.Errorf("empty target")
	}
	if filepath.IsAbs(target) {
		return "", fmt.Errorf("target must be relative to the project root")
	}
	rel := filepath.ToSlash(filepath.Clean(target))
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("target escapes the project root")
	}
	if !strings.HasSuffix(rel, ".ts") && !strings.HasSuffix(rel, ".cts") &&
		!strings.HasSuffix(rel, ".mts") && !isJavaScriptEntry(rel) {
		return "", fmt.Errorf("target must be a .ts, .cts, .mts, .js, .cjs, or .mjs file")
	}
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return rel, nil
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("target is not a regular file")
	}
	return rel, nil
}

// ModuleAliasNames returns configured bare specifiers in deterministic order.
func ModuleAliasNames(cfg Config) []string {
	names := make([]string, 0, len(cfg.ModuleAliases))
	for name := range cfg.ModuleAliases {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

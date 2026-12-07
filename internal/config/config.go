// Package config loads ts2go configuration and discovers inputs deterministically.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

// HostCallContext names the contexts in which a declared host function may be
// called. The empty set means every context is allowed; a declaration may list
// any combination of the values below.
const (
	HostContextAny        = ""
	HostContextSync       = "sync"
	HostContextAsync      = "async"
	HostContextCallback   = "callback"
	HostContextBackground = "background"
)

// HostCallbackOwnership describes who owns a callback passed to the host.
// Caller-owned callbacks (the only supported mode) may be invoked while the
// initiating call is active but must not be retained by the host afterwards.
const (
	HostCallbackCallerOwned = "caller"
	HostCallbackTransferred = "transferred"
)

// HostCancellation describes how a host call reacts to cancellation. "none"
// calls never observe a cancellation token; "token" calls accept a token as
// their last parameter and stop promptly when it is cancelled. "await" calls
// return a promise that settles promptly on cancellation.
const (
	HostCancellationNone  = "none"
	HostCancellationToken = "token"
	HostCancellationAwait = "await"
)

// HostDeclaration documents one entry of the generic host-call contract.
//
// TypeScript declaration shape:
//
//	declare function __ts2goHost_send(value: string, kind: string): void;
//
// Parameters and return type must be scalar (number, string, boolean, void,
// any, unknown, undefined, null), a cancellation token, or a callback of the
// form "(value: number) => void" / "() => void". A callback is passed as a
// tsgo.Value wrapping func(tsgo.Value) tsgo.Value; the caller owns it. The
// host must not return or retain callbacks, and may invoke them only until the
// initiating call completes. Cancellation is declared by Cancellation:
// "token" adds a final token parameter to the TS signature, while "await"
// requires a Promise<T> return type and an async call context.
//
// Go call shape (alias is the stable import alias derived from HostPackage):
//
//	alias.Send(args ...tsgo.Value) tsgo.Value
//
// Every host call is a direct call on that alias. Consumers provide a package
// exporting TS2GO_HOST_ABI_VERSION with the fingerprint of their ABI string;
// generated code asserts equality at compile time. Contexts restricts where
// the declaration may be used: sync, async, callback, background.
type HostDeclaration struct {
	TS            string   `json:"ts,omitempty"`
	Go            string   `json:"go,omitempty"`
	Params        []string `json:"params,omitempty"`
	Return        string   `json:"return,omitempty"`
	CallbackOwner string   `json:"callbackOwner,omitempty"`
	Cancellation  string   `json:"cancellation,omitempty"`
	Contexts      []string `json:"contexts,omitempty"`
}

// NormalizeHostDeclarations applies schema defaults (caller-owned callbacks,
// no cancellation, all contexts) and returns entries sorted by name. It does
// not rewrite signatures; the frontend owns TS signature parsing.
func NormalizeHostDeclarations(decls map[string]HostDeclaration) []HostDeclaration {
	names := make([]string, 0, len(decls))
	for name := range decls {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]HostDeclaration, 0, len(names))
	for _, name := range names {
		d := decls[name]
		d.CallbackOwner = normalizeChoice(d.CallbackOwner, HostCallbackCallerOwned)
		d.Cancellation = normalizeChoice(d.Cancellation, HostCancellationNone)
		if len(d.Contexts) == 0 {
			d.Contexts = []string{HostContextAny}
		} else {
			d.Contexts = append([]string(nil), d.Contexts...)
			sort.Strings(d.Contexts)
		}
		out = append(out, d)
	}
	return out
}

func normalizeChoice(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

type Config struct {
	Entry              string                    `json:"entry,omitempty"`
	Include            []string                  `json:"include,omitempty"`
	Exclude            []string                  `json:"exclude,omitempty"`
	OutDir             string                    `json:"outDir,omitempty"`
	Module             string                    `json:"module,omitempty"`
	Strict             bool                      `json:"strict"`
	CompilerOptions    map[string]any            `json:"compilerOptions,omitempty"`
	Library            bool                      `json:"library,omitempty"`
	Package            string                    `json:"package,omitempty"`
	HostImport         string                    `json:"hostImport,omitempty"`
	HostPackage        string                    `json:"hostPackage,omitempty"`
	HostABI            string                    `json:"hostABI,omitempty"`
	ModuleAliases      map[string]string         `json:"moduleAliases,omitempty"`
	AutoPackageAliases bool                      `json:"autoPackageAliases,omitempty"`
	DependencyLocks    map[string]DependencyLock `json:"dependencyLocks,omitempty"`
	// HostDeclarations documents the ambient host-call contract for this
	// configuration. It never changes generated call names; validation uses it
	// to report malformed or disallowed declarations with stable TSG codes.
	HostDeclarations map[string]HostDeclaration `json:"hostDeclarations,omitempty"`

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

// isTypeScriptSource reports whether a walked path is a TypeScript input.
// JavaScript sources count only when the project opts in through allowJs:
// plain Pi extensions ship as .mjs/.cjs, and ts2go compiles them like
// TypeScript. Without the opt-in, sibling .js files such as Node oracle
// scripts stay out of the program.
func isTypeScriptSource(rel string, allowJs bool) bool {
	if strings.HasSuffix(rel, ".d.ts") {
		return false
	}
	switch {
	case strings.HasSuffix(rel, ".ts"), strings.HasSuffix(rel, ".mts"), strings.HasSuffix(rel, ".tsx"):
		return true
	case allowJs && (strings.HasSuffix(rel, ".js") || strings.HasSuffix(rel, ".mjs") || strings.HasSuffix(rel, ".cjs")):
		return true
	}
	return false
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
	allowJs, _ := cfg.CompilerOptions["allowJs"].(bool)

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
			if !isTypeScriptSource(relSlash, allowJs) {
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
	return inputs, nil
}

func EntryPath(cfg Config, inputs []source.Input) string {
	if cfg.Entry != "" {
		entry := filepath.ToSlash(filepath.Clean(cfg.Entry))
		for _, in := range inputs {
			if in.Path == entry {
				return entry
			}
		}
		// A configured entry that was not discovered (wrong path, excluded
		// directory) falls back to discovery instead of failing the compile:
		// projects without a ts2go.json never set Entry, and a stale one
		// should not block a build.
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

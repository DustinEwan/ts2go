package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/source"
)

const libraryManifestVersion = 3

// canonicalIdentity is a canonical JSON representation of every compiler
// input that affects a library artifact. SourceHash is derived from this
// value, so it never depends on Go map iteration order or file names alone.
// HostABI is included as a string; its numeric fingerprint is derived by the
// emitter and does not add independent identity information.
type canonicalIdentity struct {
	CompilerVersion   string             `json:"compilerVersion"`
	TypeScriptVersion string             `json:"typescriptVersion"`
	NodeOracle        string             `json:"nodeOracle"`
	GoVersion         string             `json:"goVersion"`
	RuntimeVersion    string             `json:"runtimeVersion"`
	ConfigHash        string             `json:"configHash"`
	ModuleResolution  string             `json:"moduleResolution"`
	HostABI           string             `json:"hostABI,omitempty"`
	Inputs            []libraryInputHash `json:"inputs"`
	DependencyLocks   []dependencyLock   `json:"dependencyLocks,omitempty"`
}

// dependencyLock pins a configured module alias to its resolved local target
// and digest. It records the alias policy and module-resolution mode that
// produced the target so drift is visible without recomputing resolution.
type dependencyLock struct {
	Specifier          string `json:"specifier"`
	Target             string `json:"target"`
	Digest             string `json:"digest"`
	AutoPackageAliases bool   `json:"autoPackageAliases"`
	ModuleResolution   string `json:"moduleResolution"`
}

// moduleResolutionMode reports the active module-resolution policy. Aliases
// configured explicitly and aliases auto-discovered from node_modules are
// deliberately distinct: changing either policy changes the artifact hash.
func moduleResolutionMode(cfg config.Config) string {
	if cfg.AutoPackageAliases {
		return "node+aliases"
	}
	if len(cfg.ModuleAliases) > 0 {
		return "aliases"
	}
	return "local"
}

type libraryManifest struct {
	SchemaVersion     int                `json:"schemaVersion"`
	CompilerVersion   string             `json:"compilerVersion"`
	TypeScriptVersion string             `json:"typescriptVersion"`
	NodeOracle        string             `json:"nodeOracle"`
	GoVersion         string             `json:"goVersion"`
	RuntimeVersion    string             `json:"runtimeVersion"`
	Package           string             `json:"package"`
	HostImport        string             `json:"hostImport,omitempty"`
	HostPackage       string             `json:"hostPackage,omitempty"`
	HostABI           string             `json:"hostABI,omitempty"`
	ModuleAliases     map[string]string  `json:"moduleAliases,omitempty"`
	ModuleResolution  string             `json:"moduleResolution"`
	DependencyLocks   []dependencyLock   `json:"dependencyLocks,omitempty"`
	SourceHash        string             `json:"sourceHash"`
	ConfigHash        string             `json:"configHash"`
	Inputs            []libraryInputHash `json:"inputs"`
}

type libraryInputHash struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

type libraryCheckResult struct {
	OK           bool     `json:"ok"`
	SourceHash   string   `json:"sourceHash"`
	ConfigHash   string   `json:"configHash"`
	IdentityHash string   `json:"identityHash,omitempty"`
	Errors       []string `json:"errors,omitempty"`
}

// dependencyLocks merges configured aliases with the package locks produced
// by module resolution. Package locks carry their own deterministic digest,
// resolved entry, and contributing input paths.
func dependencyLocks(c *compiled) []dependencyLock {
	specifiers := config.ModuleAliasNames(c.cfg)
	out := make([]dependencyLock, 0, len(specifiers)+len(c.cfg.DependencyLocks))
	inputs := make(map[string]string, len(c.inputs))
	for _, in := range c.inputs {
		inputs[filepath.ToSlash(in.Path)] = in.Text
	}
	mode := moduleResolutionMode(c.cfg)
	seen := make(map[string]bool, len(specifiers))
	for _, spec := range specifiers {
		target := filepath.ToSlash(filepath.Clean(c.cfg.ModuleAliases[spec]))
		text, ok := inputs[target]
		if !ok {
			if data, err := os.ReadFile(filepath.Join(c.cfg.Root, target)); err == nil {
				text = string(data)
				ok = true
			}
		}
		if !ok {
			text = "<missing>"
		}
		out = append(out, dependencyLock{
			Specifier:          spec,
			Target:             target,
			Digest:             digest([]byte(text)),
			AutoPackageAliases: c.cfg.AutoPackageAliases,
			ModuleResolution:   mode,
		})
		seen[spec] = true
	}
	names := make([]string, 0, len(c.cfg.DependencyLocks))
	for name := range c.cfg.DependencyLocks {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		lock := c.cfg.DependencyLocks[name]
		out = append(out, dependencyLock{
			Specifier:          name,
			Target:             filepath.ToSlash(lock.Resolved),
			Digest:             lock.Digest,
			AutoPackageAliases: c.cfg.AutoPackageAliases,
			ModuleResolution:   mode,
		})
		seen[name] = true
	}
	// Satisfy deterministic ordering regardless of map iteration order.
	sort.Slice(out, func(i, j int) bool { return out[i].Specifier < out[j].Specifier })
	return out
}

// canonicalSourceHash hashes the complete manifest identity. It replaces the
// earlier source-only hash while keeping its input-digest semantics: inputs,
// config, compiler/TypeScript/Node/Go pins, aliases, dependency locks,
// module-resolution mode, and the host ABI all contribute.
func canonicalSourceHash(m libraryManifest) string {
	if m.DependencyLocks == nil {
		m.DependencyLocks = []dependencyLock{}
	}
	if m.Inputs == nil {
		m.Inputs = []libraryInputHash{}
	}
	identity := canonicalIdentity{
		CompilerVersion:   m.CompilerVersion,
		TypeScriptVersion: m.TypeScriptVersion,
		NodeOracle:        m.NodeOracle,
		GoVersion:         m.GoVersion,
		RuntimeVersion:    m.RuntimeVersion,
		ConfigHash:        m.ConfigHash,
		ModuleResolution:  m.ModuleResolution,
		HostABI:           m.HostABI,
		Inputs:            m.Inputs,
		DependencyLocks:   m.DependencyLocks,
	}
	data, err := json.Marshal(identity)
	if err != nil {
		return ""
	}
	return digest(data)
}

func newLibraryManifest(c *compiled, sourceHash string) libraryManifest {
	m := libraryManifest{
		SchemaVersion:     libraryManifestVersion,
		CompilerVersion:   compilerVersion,
		TypeScriptVersion: pinnedTypeScript,
		NodeOracle:        pinnedNodeOracle,
		GoVersion:         runtime.Version(),
		RuntimeVersion:    pinnedTSGoRuntime,
		Package:           c.cfg.Package,
		HostImport:        c.cfg.HostImport,
		HostPackage:       c.cfg.HostPackage,
		HostABI:           c.cfg.HostABI,
		SourceHash:        sourceHash,
		ModuleAliases:     c.cfg.ModuleAliases,
		ModuleResolution:  moduleResolutionMode(c.cfg),
		DependencyLocks:   dependencyLocks(c),

		ConfigHash: libraryConfigHash(c.cfg),
		Inputs:     libraryInputHashes(c.inputs),
	}
	if m.DependencyLocks == nil {
		m.DependencyLocks = []dependencyLock{}
	}
	if m.ModuleAliases == nil {
		m.ModuleAliases = map[string]string{}
	}
	if canonical := canonicalSourceHash(m); canonical != "" {
		m.SourceHash = canonical
	}
	return m
}

func libraryConfigHash(cfg config.Config) string {
	shape := struct {
		Entry              string                           `json:"entry,omitempty"`
		Include            []string                         `json:"include,omitempty"`
		Exclude            []string                         `json:"exclude,omitempty"`
		Strict             bool                             `json:"strict"`
		CompilerOptions    map[string]any                   `json:"compilerOptions,omitempty"`
		Library            bool                             `json:"library,omitempty"`
		Package            string                           `json:"package,omitempty"`
		HostImport         string                           `json:"hostImport,omitempty"`
		HostPackage        string                           `json:"hostPackage,omitempty"`
		HostABI            string                           `json:"hostABI,omitempty"`
		ModuleAliases      map[string]string                `json:"moduleAliases,omitempty"`
		AutoPackageAliases bool                             `json:"autoPackageAliases,omitempty"`
		DependencyLocks    map[string]config.DependencyLock `json:"dependencyLocks,omitempty"`
	}{
		Entry:              cfg.Entry,
		Include:            cfg.Include,
		Exclude:            cfg.Exclude,
		Strict:             cfg.Strict,
		CompilerOptions:    cfg.CompilerOptions,
		Library:            cfg.Library,
		Package:            cfg.Package,
		HostImport:         cfg.HostImport,
		HostPackage:        cfg.HostPackage,
		HostABI:            cfg.HostABI,
		ModuleAliases:      cfg.ModuleAliases,
		AutoPackageAliases: cfg.AutoPackageAliases,
		DependencyLocks:    cfg.DependencyLocks,
	}
	data, err := json.Marshal(shape)
	if err != nil {
		return ""
	}
	return digest(data)
}

func libraryInputHashes(inputs []source.Input) []libraryInputHash {
	out := make([]libraryInputHash, 0, len(inputs))
	for _, in := range inputs {
		out = append(out, libraryInputHash{
			Path:   filepath.ToSlash(in.Path),
			Digest: digest([]byte(in.Text)),
		})
	}
	return out
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func libraryOutDir(c *compiled) string {
	outDir := c.cfg.OutDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(c.cfg.Root, outDir)
	}
	return outDir
}

func writeLibraryManifest(c *compiled, manifest libraryManifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(libraryOutDir(c), "manifest.json"), data, 0o644)
}

func checkLibraryArtifact(c *compiled, jsonOut bool) int {
	want := newLibraryManifest(c, sourceHash(c.inputs))
	result := libraryCheckResult{SourceHash: want.SourceHash, ConfigHash: want.ConfigHash, IdentityHash: want.SourceHash, Errors: []string{}}
	outDir := libraryOutDir(c)

	manifestData, err := os.ReadFile(filepath.Join(outDir, "manifest.json"))
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("manifest.json: %v", err))
	} else {
		var got libraryManifest
		if err := json.Unmarshal(manifestData, &got); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("manifest.json: %v", err))
		} else {
			compareLibraryString("manifest schemaVersion", fmt.Sprint(got.SchemaVersion), fmt.Sprint(want.SchemaVersion), &result.Errors)
			compareLibraryString("manifest compilerVersion", got.CompilerVersion, want.CompilerVersion, &result.Errors)
			compareLibraryString("manifest typescriptVersion", got.TypeScriptVersion, want.TypeScriptVersion, &result.Errors)
			compareLibraryString("manifest nodeOracle", got.NodeOracle, want.NodeOracle, &result.Errors)
			compareLibraryString("manifest goVersion", got.GoVersion, want.GoVersion, &result.Errors)
			compareLibraryString("manifest runtimeVersion", got.RuntimeVersion, want.RuntimeVersion, &result.Errors)
			compareLibraryString("manifest package", got.Package, want.Package, &result.Errors)
			compareLibraryString("manifest hostImport", got.HostImport, want.HostImport, &result.Errors)
			compareLibraryString("manifest hostPackage", got.HostPackage, want.HostPackage, &result.Errors)
			compareLibraryString("manifest hostABI", got.HostABI, want.HostABI, &result.Errors)
			compareLibraryString("manifest moduleResolution", got.ModuleResolution, want.ModuleResolution, &result.Errors)
			compareJSONField("manifest moduleAliases", got.ModuleAliases, want.ModuleAliases, &result.Errors)
			compareJSONField("manifest dependencyLocks", got.DependencyLocks, want.DependencyLocks, &result.Errors)
			compareJSONField("manifest inputs", got.Inputs, want.Inputs, &result.Errors)
			compareLibraryString("manifest sourceHash", got.SourceHash, want.SourceHash, &result.Errors)
			if canonical := canonicalSourceHash(got); canonical != "" && canonical != got.SourceHash {
				result.Errors = append(result.Errors, fmt.Sprintf("manifest sourceHash: identity mismatch: have %q, want %q", got.SourceHash, canonical))
			}
			compareLibraryString("manifest configHash", got.ConfigHash, want.ConfigHash, &result.Errors)

		}
	}

	generated, err := os.ReadFile(filepath.Join(outDir, "generated.go"))
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("generated.go: %v", err))
	} else {
		compareGeneratedConst("generated.go SourceHash", generated, "SourceHash", want.SourceHash, &result.Errors)
		compareGeneratedConst("generated.go RuntimeVersion", generated, "RuntimeVersion", want.RuntimeVersion, &result.Errors)
		if want.HostABI != "" {
			compareGeneratedConst("generated.go HostABI", generated, "HostABI", want.HostABI, &result.Errors)
			version := strconv.FormatUint(uint64(golang.ABIHash(want.HostABI))&0x3fffffffffffffff, 10)
			compareGeneratedConst("generated.go HostABIVersion", generated, "HostABIVersion", version, &result.Errors)
		}
	}

	result.OK = len(result.Errors) == 0
	if jsonOut {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(data))
	} else if result.OK {
		fmt.Println("ok")
	} else {
		for _, errText := range result.Errors {
			fmt.Fprintln(os.Stderr, errText)
		}
	}
	if result.OK {
		return 0
	}
	return 1
}

func compareLibraryString(label, got, want string, errors *[]string) {
	if got != want {
		*errors = append(*errors, fmt.Sprintf("%s: have %q, want %q", label, got, want))
	}
}

func compareGeneratedConst(label string, source []byte, name, want string, errors *[]string) {
	pattern := regexp.MustCompile(`(?m)^const ` + regexp.QuoteMeta(name) + `(?: [A-Za-z0-9_]+)? = "?([^"\n]*)"?$`)
	match := pattern.FindSubmatch(source)
	if match == nil {
		*errors = append(*errors, label+": missing constant")
		return
	}
	compareLibraryString(label, string(match[1]), want, errors)
}

func compareJSONField(label string, got, want any, errors *[]string) {
	gotData, _ := json.Marshal(got)
	wantData, _ := json.Marshal(want)
	gotText, wantText := string(gotData), string(wantData)
	if (gotText == "null" && wantText == "{}") || (gotText == "{}" && wantText == "null") ||
		(gotText == "null" && wantText == "[]") || (gotText == "[]" && wantText == "null") {
		return
	}
	compareLibraryString(label, gotText, wantText, errors)
}

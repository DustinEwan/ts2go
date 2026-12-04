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

	"github.com/dusti/ts2go/internal/config"
	"github.com/dusti/ts2go/internal/source"
)

const libraryManifestVersion = 1

type libraryManifest struct {
	SchemaVersion     int                `json:"schemaVersion"`
	CompilerVersion   string             `json:"compilerVersion"`
	TypeScriptVersion string             `json:"typescriptVersion"`
	NodeOracle        string             `json:"nodeOracle"`
	GoVersion         string             `json:"goVersion"`
	Package           string             `json:"package"`
	HostImport        string             `json:"hostImport,omitempty"`
	HostPackage       string             `json:"hostPackage,omitempty"`
	HostABI           string             `json:"hostABI,omitempty"`
	ModuleAliases     map[string]string  `json:"moduleAliases,omitempty"`
	SourceHash        string             `json:"sourceHash"`
	ConfigHash        string             `json:"configHash"`
	Inputs            []libraryInputHash `json:"inputs"`
}

type libraryInputHash struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

type libraryCheckResult struct {
	OK         bool     `json:"ok"`
	SourceHash string   `json:"sourceHash"`
	ConfigHash string   `json:"configHash"`
	Errors     []string `json:"errors,omitempty"`
}

func newLibraryManifest(c *compiled, sourceHash string) libraryManifest {
	return libraryManifest{
		SchemaVersion:     libraryManifestVersion,
		CompilerVersion:   compilerVersion,
		TypeScriptVersion: pinnedTypeScript,
		NodeOracle:        pinnedNodeOracle,
		GoVersion:         runtime.Version(),
		Package:           c.cfg.Package,
		HostImport:        c.cfg.HostImport,
		HostPackage:       c.cfg.HostPackage,
		HostABI:           c.cfg.HostABI,
		SourceHash:        sourceHash,
		ModuleAliases:     c.cfg.ModuleAliases,

		ConfigHash: libraryConfigHash(c.cfg),
		Inputs:     libraryInputHashes(c.inputs),
	}
}

func libraryConfigHash(cfg config.Config) string {
	shape := struct {
		Entry              string            `json:"entry,omitempty"`
		Include            []string          `json:"include,omitempty"`
		Exclude            []string          `json:"exclude,omitempty"`
		Strict             bool              `json:"strict"`
		CompilerOptions    map[string]any    `json:"compilerOptions,omitempty"`
		Library            bool              `json:"library,omitempty"`
		Package            string            `json:"package,omitempty"`
		HostImport         string            `json:"hostImport,omitempty"`
		HostPackage        string            `json:"hostPackage,omitempty"`
		HostABI            string            `json:"hostABI,omitempty"`
		ModuleAliases      map[string]string `json:"moduleAliases,omitempty"`
		AutoPackageAliases bool              `json:"autoPackageAliases,omitempty"`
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
	result := libraryCheckResult{SourceHash: want.SourceHash, ConfigHash: want.ConfigHash, Errors: []string{}}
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
			compareLibraryString("manifest package", got.Package, want.Package, &result.Errors)
			compareLibraryString("manifest hostImport", got.HostImport, want.HostImport, &result.Errors)
			compareLibraryString("manifest hostPackage", got.HostPackage, want.HostPackage, &result.Errors)
			compareLibraryString("manifest hostABI", got.HostABI, want.HostABI, &result.Errors)
			compareLibraryString("manifest sourceHash", got.SourceHash, want.SourceHash, &result.Errors)
			compareLibraryString("manifest configHash", got.ConfigHash, want.ConfigHash, &result.Errors)

		}
	}

	generated, err := os.ReadFile(filepath.Join(outDir, "generated.go"))
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("generated.go: %v", err))
	} else {
		compareGeneratedConst("generated.go SourceHash", generated, "SourceHash", want.SourceHash, &result.Errors)
		if want.HostABI != "" {
			compareGeneratedConst("generated.go HostABI", generated, "HostABI", want.HostABI, &result.Errors)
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
	pattern := regexp.MustCompile(`(?m)^const ` + regexp.QuoteMeta(name) + ` = "([^"]*)"`)
	match := pattern.FindSubmatch(source)
	if match == nil {
		*errors = append(*errors, label+": missing constant")
		return
	}
	compareLibraryString(label, string(match[1]), want, errors)
}

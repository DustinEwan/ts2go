// Package ts2go provides TypeScript to Go compilation.
package ts2go

import (
	"context"
	"fmt"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/frontend/validate"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/source"
)

// Options configures the compilation.
type Options struct {
	// Entry is the entry point file (e.g., "main.ts"). If empty, auto-discovered.
	Entry string

	// OutDir is the output directory for generated Go code.
	OutDir string

	// Module is the Go module path for generated code.
	Module string

	// Package is the package name for generated code.
	Package string

	// HostImport is the import path for the host bridge package.
	HostImport string

	// HostABI is the host ABI version string.
	HostABI string

	// Library indicates this is a library compilation (vs executable).
	Library bool

	// Strict enables strict TypeScript checking.
	Strict bool
}

// Result contains the compilation output.
type Result struct {
	// GeneratedGo contains the generated Go source code.
	GeneratedGo []byte

	// Diagnostics contains any compilation errors or warnings.
	Diagnostics []Diagnostic

	// SourceHash is a hash of the input sources for caching.
	SourceHash string
}

// Diagnostic represents a compilation error or warning.
type Diagnostic struct {
	Code    string
	Message string
	Span    string
}

// Compile compiles TypeScript source files to Go.
func Compile(ctx context.Context, root string, opts Options) (*Result, error) {
	// Load configuration
	cfg, err := loadConfig(root, opts)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// Discover inputs
	inputs, err := config.DiscoverInputs(cfg)
	if err != nil {
		return nil, fmt.Errorf("discover inputs: %w", err)
	}

	// Resolve package aliases
	if err := config.ResolvePackageAliases(&cfg, &inputs); err != nil {
		return nil, fmt.Errorf("resolve aliases: %w", err)
	}

	// Build source set
	set := source.NewSet()
	for _, in := range inputs {
		set.Add(in.Path, in.Text)
	}

	// Create TypeScript API client
	client, err := tsapi.New()
	if err != nil {
		return nil, fmt.Errorf("create TypeScript API: %w", err)
	}

	// Parse TypeScript to AST
	snapshot, err := client.Snapshot(ctx, inputs, cfg.CompilerOptions)
	if err != nil {
		return nil, fmt.Errorf("parse TypeScript: %w", err)
	}

	// Determine entry point
	entry := config.EntryPath(cfg, inputs)

	// Validate and build HIR
	result := validate.Validate(snapshot, entry, config.ModuleAliasNames(cfg)...)
	program := hir.Build(snapshot, entry)

	// Check for validation errors
	if result.Diagnostics.HasErrors() {
		errDiags := result.Diagnostics.Errors()
		diags := make([]Diagnostic, len(errDiags))
		for i, d := range errDiags {
			diags[i] = Diagnostic{
				Code:    d.Code,
				Message: d.Message,
				Span:    fmt.Sprintf("%v", d.Span),
			}
		}
		return &Result{Diagnostics: diags}, nil
	}

	// Lower to Go
	lowered := lower.LowerWithOptions(program, lower.LowerOptions{
		Library:     opts.Library,
		Package:     opts.Package,
		HostImport:  opts.HostImport,
		HostPackage: opts.HostImport,
		HostABI:     opts.HostABI,
		SourceHash:  sourceHash(inputs),
	})

	// Emit Go code
	generated, _, err := golang.EmitWithMap(lowered)
	if err != nil {
		return nil, fmt.Errorf("emit Go: %w", err)
	}

	return &Result{
		GeneratedGo: generated,
		SourceHash:  sourceHash(inputs),
	}, nil
}

func loadConfig(root string, opts Options) (config.Config, error) {
	cfg := config.Default(root)

	if opts.Entry != "" {
		cfg.Entry = opts.Entry
	}
	if opts.OutDir != "" {
		cfg.OutDir = opts.OutDir
	}
	if opts.Module != "" {
		cfg.Module = opts.Module
	}
	if opts.Package != "" {
		cfg.Package = opts.Package
	}
	if opts.HostImport != "" {
		cfg.HostImport = opts.HostImport
	}
	if opts.HostABI != "" {
		cfg.HostABI = opts.HostABI
	}
	if opts.Library {
		cfg.Library = true
	}
	cfg.Strict = opts.Strict

	return cfg, nil
}

func sourceHash(inputs []source.Input) string {
	// Simple hash based on file paths and content lengths
	// TODO: Use proper hashing
	hash := ""
	for _, in := range inputs {
		hash += fmt.Sprintf("%s:%d;", in.Path, len(in.Text))
	}
	return hash
}

// Package cli implements the ts2go command line interface.
package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/buildcache"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/diag"
	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/frontend/validate"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/source"
)

const pinnedTypeScript = "5.9.3"

// compilerVersion is part of the cache key so a compiler change can never
// reuse snapshots produced by an older lowering/emitter.
const compilerVersion = "1"
const pinnedNodeOracle = "v24.22.2"
const pinnedTSGoRuntime = "1"

type options struct {
	out         string
	module      string
	entry       string
	json        bool
	sourcemap   bool
	library     bool
	libPackage  string
	hostImport  string
	hostPackage string
	baseline    string
	check       bool
	hostABI     string
}

type compiled struct {
	cfg     config.Config
	inputs  []source.Input
	result  validate.Result
	program *hir.Program
	set     *source.Set
}

func Run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage()
		return 0
	case "explain":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "explain requires a diagnostic code")
			return 2
		}
		fmt.Printf("%s: %s\n", args[1], diag.Explain(args[1]))
		return 0
	case "check":
		return runCheck(args[1:])
	case "coverage":
		return runCoverage(args[1:])
	case "emit-stats":
		return runEmitStats(args[1:])
	case "library":
		return runLibrary(args[1:])

	case "build":
		return runBuild(args[1:], false)
	case "run":
		return runBuild(args[1:], true)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		usage()
		return 2
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  ts2go check [path] [--entry file] [--json]
  ts2go coverage [path] [--baseline file] [--json]
  ts2go emit-stats [path] [--json]
  ts2go build [path] [-o outDir] [-m module] [--entry file] [--sourcemap]
  ts2go library [path] [-o outDir] [-m module] [--package name] [--host-import path] [--host-package name] [--host-abi id] [--entry file] [--check] [--json]


  ts2go run [path] [-o outDir] [-m module] [--sourcemap] [-- args...]
  ts2go explain TSG####`)

}

func newFlags(name string) (*flag.FlagSet, *options) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	opts := &options{}
	fs.StringVar(&opts.out, "o", "", "output directory")
	fs.StringVar(&opts.out, "out", "", "output directory")
	fs.StringVar(&opts.module, "m", "", "generated Go module path")
	fs.StringVar(&opts.module, "module", "", "generated Go module path")
	fs.StringVar(&opts.entry, "entry", "", "entry TypeScript file")
	fs.BoolVar(&opts.json, "json", false, "emit JSON diagnostics")
	fs.BoolVar(&opts.sourcemap, "sourcemap", false, "write a JSON source-map side-car")
	fs.BoolVar(&opts.library, "library", false, "emit an importable Go package instead of a main program")
	fs.StringVar(&opts.libPackage, "package", "", "generated Go package name for library mode")
	fs.StringVar(&opts.hostImport, "host-import", "", "Go import path of the host-call implementation")
	fs.StringVar(&opts.hostPackage, "host-package", "", "Go package name of the host-call implementation")
	fs.StringVar(&opts.baseline, "baseline", "", "fail on drift from this coverage baseline")
	fs.BoolVar(&opts.check, "check", false, "verify an existing generated Go library is current")
	fs.StringVar(&opts.hostABI, "host-abi", "", "host ABI identifier required by generated host calls")

	return fs, opts
}

func parsePath(fs *flag.FlagSet, args []string) (string, []string, error) {
	flags, positional := splitArgs(args)
	if err := fs.Parse(append(flags, positional...)); err != nil {
		return "", nil, err
	}
	rest := fs.Args()
	path := "."
	if len(rest) > 0 {
		path = rest[0]
		rest = rest[1:]
	}
	return path, rest, nil
}

func splitArgs(args []string) ([]string, []string) {
	var flags, positional []string
	boolFlags := map[string]bool{"json": true, "sourcemap": true, "library": true, "check": true, "h": true, "help": true}

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			name := strings.TrimLeft(strings.SplitN(a, "=", 2)[0], "-")
			if !strings.Contains(a, "=") && !boolFlags[name] && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	return flags, positional
}

func loadConfig(path string, opts *options) (config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return cfg, err
	}
	if opts.out != "" {
		abs, err := filepath.Abs(opts.out)
		if err != nil {
			return cfg, err
		}
		cfg.OutDir = abs
	}
	if opts.module != "" {
		cfg.Module = opts.module
	}
	if opts.library {
		cfg.Library = true
	}
	if opts.libPackage != "" {
		cfg.Package = opts.libPackage
	}
	if opts.hostImport != "" {
		cfg.HostImport = opts.hostImport
	}
	if opts.hostPackage != "" {
		cfg.HostPackage = opts.hostPackage
	}
	if opts.hostABI != "" {
		cfg.HostABI = opts.hostABI
	}
	return cfg, nil
}

func compile(path string, opts *options) (*compiled, error) {
	cfg, err := loadConfig(path, opts)
	if err != nil {
		return nil, err
	}
	inputs, err := config.DiscoverInputs(cfg)
	if err != nil {
		return nil, err
	}
	if err := config.ResolvePackageAliases(&cfg, &inputs); err != nil {
		return nil, err
	}

	set := source.NewSet()
	for _, in := range inputs {
		set.Add(in.Path, in.Text)
	}
	cacheCtx := buildcache.Context{
		TypeScriptVersion: pinnedTypeScript,
		SchemaVersion:     frontendast.SchemaVersion,
		BridgeHash:        tsapi.Fingerprint(),
		GoVersion:         runtime.Version(),
		CompilerVersion:   compilerVersion,
	}
	cache := buildcache.Load(cfg.Root, cacheCtx)
	key := buildcache.Key(inputs, cfg.CompilerOptions, cacheCtx)
	var snapshot *frontendast.Snapshot
	if cached, ok := cache.Snapshot(key); ok {
		snapshot = cached
	} else {
		client, err := tsapi.New()
		if err != nil {
			return nil, err
		}
		snapshot, err = client.Snapshot(context.Background(), inputs, cfg.CompilerOptions)
		if err != nil {
			return nil, err
		}
		if err := cache.Put(key, snapshot); err != nil {
			return nil, err
		}
	}
	entry := config.EntryPath(cfg, inputs)
	result := validate.Validate(snapshot, entry, config.ModuleAliasNames(cfg)...)

	program := hir.Build(snapshot, entry)
	for _, problem := range lower.ValidateHostDeclarationsWithOptions(program, result.HostDeclarations, lower.HostValidationFromConfig(cfg.HostDeclarations)) {
		result.Diagnostics.Add(problem.Code, problem.Span, "%s", problem.Message)
	}
	return &compiled{cfg: cfg, inputs: inputs, result: result, program: program, set: set}, nil
}

func report(c *compiled, jsonOut bool) int {
	problems := c.result.Diagnostics
	if len(problems) == 0 {
		if jsonOut {
			fmt.Println("[]")
		} else {
			fmt.Println("ok")
		}
		return 0
	}
	if jsonOut {
		data, err := problems.JSON()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(data))
	} else {
		fmt.Println(problems.Render(c.set))
	}
	if problems.HasErrors() {
		return 1
	}
	return 0
}

func runCheck(args []string) int {
	fs, opts := newFlags("check")
	path, _, err := parsePath(fs, args)
	if err != nil {
		return 2
	}
	c, err := compile(path, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return report(c, opts.json)
}
func runLibrary(args []string) int {
	fs, opts := newFlags("library")
	path, _, err := parsePath(fs, args)
	if err != nil {
		return 2
	}
	c, err := compile(path, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if hasHostDeclarations(c.inputs) && c.cfg.HostABI == "" {
		fmt.Fprintln(os.Stderr, "host ABI required: pass --host-abi or set hostABI in ts2go.json")
		return 1
	}
	if opts.check {
		if c.result.Diagnostics.HasErrors() {
			return report(c, false)
		}
		return checkLibraryArtifact(c, opts.json)
	}
	if code := report(c, false); code != 0 {
		return code
	}

	manifest := newLibraryManifest(c, sourceHash(c.inputs))
	hash := manifest.SourceHash

	lowered := lower.LowerWithOptions(c.program, lower.LowerOptions{
		Library:     true,
		Package:     c.cfg.Package,
		HostImport:  c.cfg.HostImport,
		HostPackage: c.cfg.HostPackage,
		HostABI:     c.cfg.HostABI,
		SourceHash:  hash,
	})

	generated, _, err := golang.EmitWithMap(lowered)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	outDir := libraryOutDir(c)

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(outDir, "generated.go"), generated, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := writeLibraryManifest(c, manifest); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	fmt.Fprintln(os.Stderr, "generated", filepath.Join(outDir, "generated.go"), "hash", hash)
	return 0
}

func runBuild(args []string, execute bool) int {
	fs, opts := newFlags("build")
	path, runArgs, err := parsePath(fs, args)
	if err != nil {
		return 2
	}
	c, err := compile(path, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if code := report(c, false); code != 0 {
		return code
	}

	lowered := lower.Lower(c.program)
	generated, spans, err := golang.EmitWithMap(lowered)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	outDir := c.cfg.OutDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(c.cfg.Root, outDir)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(outDir, "main.go"), generated, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if opts.sourcemap {
		sourceMap := golang.BuildSourceMap(generated, spans)
		data, err := json.MarshalIndent(sourceMap, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		data = append(data, '\n')
		if err := os.WriteFile(filepath.Join(outDir, "main.go.map"), data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	mod := fmt.Sprintf("module %s\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => %s\n", c.cfg.Module, filepath.ToSlash(root))
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(mod), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	binary := filepath.Join(outDir, "app")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = outDir
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "build generated program: %v\n", err)
		return 1
	}
	fmt.Fprintln(os.Stderr, "built", binary)
	if !execute {
		return 0
	}
	cmd := exec.Command(binary, runArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func sourceHash(inputs []source.Input) string {
	h := sha256.New()
	for _, in := range inputs {
		fmt.Fprintf(h, "%s\x00%s\x00", filepath.ToSlash(in.Path), in.Text)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from current directory")
		}
		dir = parent
	}
}

func marshalAny(v any) []byte {
	data, _ := json.Marshal(v)
	return data
}

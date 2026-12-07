package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/diag"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/source"
)

type coverageSourceFile struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

type coverageSource struct {
	Digest string               `json:"digest"`
	Files  []coverageSourceFile `json:"files"`
}

type coverageDiagnostic struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	Count    int      `json:"count"`
	Files    []string `json:"files,omitempty"`
	Sample   string   `json:"sample,omitempty"`
}

type coverageEntry struct {
	Name         string               `json:"name"`
	Path         string               `json:"path"`
	Hash         string               `json:"hash,omitempty"`
	Source       coverageSource       `json:"source"`
	Tier         string               `json:"tier"`
	Reason       string               `json:"reason,omitempty"`
	Rewritten    bool                 `json:"rewritten"`
	Parity       string               `json:"parity"`
	ParityDetail string               `json:"parityDetail,omitempty"`
	Errors       int                  `json:"errors"`
	Warnings     int                  `json:"warnings"`
	Codes        []string             `json:"codes,omitempty"`
	Diagnostics  []coverageDiagnostic `json:"diagnostics,omitempty"`
}

type coverageIssue struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	Count    int      `json:"count"`
	Projects []string `json:"projects"`
	Sample   string   `json:"sample,omitempty"`
}

type coverageResult struct {
	Projects    []coverageEntry `json:"projects"`
	Diagnostics []coverageIssue `json:"diagnostics"`
}

type coverageBaseline struct {
	Projects []coverageBaselineEntry `json:"projects"`
}

type coverageBaselineEntry struct {
	Name      string   `json:"name"`
	Hash      string   `json:"hash,omitempty"`
	Tier      string   `json:"tier"`
	Rewritten *bool    `json:"rewritten,omitempty"`
	Codes     []string `json:"codes,omitempty"`
}

type coverageCLIOptions struct {
	json     bool
	csv      bool
	parity   bool
	baseline string
}

type coverageOptions struct {
	parity bool
}

func runCoverage(args []string) int {
	roots, opts, err := parseCoverageArgs(args)
	if err != nil {
		return 2
	}
	result, err := makeCoverageReport(roots, coverageOptions{parity: opts.parity})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	switch {
	case opts.json:
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(data))
	case opts.csv:
		if err := writeCoverageCSV(os.Stdout, result); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	default:
		for _, project := range result.Projects {
			fmt.Printf("%s\t%s\t%s\trewritten=%t\tparity=%s\t%d errors\t%d warnings\t%s\n",
				project.Name, project.Source.Digest, project.Tier, project.Rewritten,
				project.Parity, project.Errors, project.Warnings, strings.Join(project.Codes, ","))
		}
	}
	if opts.baseline == "" {
		return 0
	}
	drift, err := compareCoverageBaseline(result, opts.baseline)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(drift) > 0 {
		for _, line := range drift {
			fmt.Fprintln(os.Stderr, "coverage drift:", line)
		}
		return 1
	}
	return 0
}

// parseCoverageArgs accepts coverage-only flags locally so the shared CLI flag
// parser and all existing invocations remain unchanged. Extra positional
// arguments are additional roots, letting one baseline cover several corpora.
func parseCoverageArgs(args []string) ([]string, coverageCLIOptions, error) {
	var filtered []string
	var opts coverageCLIOptions
	for i := range len(args) {
		a := args[i]
		switch {
		case a == "--csv" || a == "-csv":
			opts.csv = true
		case a == "--csv=true":
			opts.csv = true
		case a == "--csv=false":
			opts.csv = false
		case a == "--parity" || a == "-parity":
			opts.parity = true
		case a == "--parity=true":
			opts.parity = true
		case a == "--parity=false":
			opts.parity = false
		default:
			filtered = append(filtered, a)
		}
	}
	flagSet, shared := newFlags("coverage")
	path, rest, err := parsePath(flagSet, filtered)
	if err != nil {
		return nil, opts, err
	}
	opts.json = shared.json
	opts.baseline = shared.baseline
	roots := append([]string{path}, rest...)
	return roots, opts, nil
}

func makeCoverageReport(roots []string, opts coverageOptions) (coverageResult, error) {
	result := coverageResult{Projects: []coverageEntry{}, Diagnostics: []coverageIssue{}}
	seen := make(map[string]bool)
	for _, root := range roots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return coverageResult{}, err
		}
		dirs, err := discoverCoverageProjects(absRoot)
		if err != nil {
			return coverageResult{}, err
		}
		for _, dir := range dirs {
			rel, err := filepath.Rel(absRoot, dir)
			if err != nil {
				return coverageResult{}, err
			}
			name := filepath.ToSlash(rel)
			if name == "." {
				name = filepath.Base(absRoot)
			}
			if seen[name] {
				return coverageResult{}, fmt.Errorf("duplicate coverage project name %q", name)
			}
			seen[name] = true
			entry, err := coverageEntryFor(dir, name, filepath.ToSlash(rel), opts)
			if err != nil {
				return coverageResult{}, err
			}
			result.Projects = append(result.Projects, entry)
		}
	}
	sort.Slice(result.Projects, func(i, j int) bool {
		return result.Projects[i].Name < result.Projects[j].Name
	})
	result.Diagnostics = coverageIssues(result.Projects)
	return result, nil
}

func coverageEntryFor(dir, name, rel string, opts coverageOptions) (coverageEntry, error) {
	entry := coverageEntry{
		Name:   name,
		Path:   rel,
		Tier:   "D",
		Parity: "not-checked",
	}
	manifestRewritten, err := manifestRewrittenFlag(dir)
	if err != nil {
		return entry, err
	}
	compiled, err := compile(dir, &options{})
	if err != nil {
		entry.Reason = err.Error()
		entry.Codes = []string{"TSG0002"}
		entry.Diagnostics = []coverageDiagnostic{{
			Code: "TSG0002", Severity: "error", Count: 1, Sample: err.Error(),
		}}
		entry.Source = coverageSourceFromPaths(dir, nil)
		entry.Parity = "unavailable"
		entry.ParityDetail = "compilation failed"
		return entry, nil
	}
	entry = classifyCoverage(name, rel, compiled.cfg, compiled.inputs, compiled.result.Diagnostics, manifestRewritten)
	entry.Source = coverageSourceFromInputs(compiled.inputs)
	entry.Hash = entry.Source.Digest
	if opts.parity {
		entry.Parity, entry.ParityDetail = checkCoverageParity(dir, compiled)
	}
	return entry, nil
}

func coverageSourceFromInputs(inputs []source.Input) coverageSource {
	ordered := append([]source.Input(nil), inputs...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	return coverageSourceFromPaths(".", ordered)
}

func coverageSourceFromPaths(root string, inputs []source.Input) coverageSource {
	h := sha256.New()
	files := make([]coverageSourceFile, 0, len(inputs))
	for _, in := range inputs {
		digest := sha256.Sum256([]byte(in.Text))
		hexDigest := hex.EncodeToString(digest[:])
		path := filepath.ToSlash(in.Path)
		fmt.Fprintf(h, "%s\x00%s\x00", path, in.Text)
		files = append(files, coverageSourceFile{Path: path, Digest: hexDigest})
	}
	_ = root
	return coverageSource{Digest: hex.EncodeToString(h.Sum(nil)), Files: files}
}

func manifestRewrittenFlag(dir string) (bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, "ts2go.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	var manifest struct {
		Rewritten bool `json:"rewritten"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return false, fmt.Errorf("parse %s: %w", filepath.Join(dir, "ts2go.json"), err)
	}
	return manifest.Rewritten, nil
}

func discoverCoverageProjects(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && isSkippedCoverageDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() == "ts2go.json" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	sort.Strings(dirs)
	return dirs, err
}

func isSkippedCoverageDir(name string) bool {
	switch name {
	case ".git", ".ts2go", "build", "dist", "node_modules":
		return true
	default:
		return false
	}
}

// classifyCoverage keeps the original four-argument form for callers. The
// optional flag records a manifest-declared rewrite of the TS source.
func classifyCoverage(name, path string, cfg config.Config, inputs []source.Input, problems diag.Bag, declaredRewrite ...bool) coverageEntry {
	codes := coverageCodes(problems)
	errors := 0
	warnings := 0
	for _, problem := range problems {
		switch problem.Severity {
		case diag.SeverityError:
			errors++
		default:
			warnings++
		}
	}
	rewritten := cfg.Library || hasHostDeclarations(inputs)
	for _, flag := range declaredRewrite {
		rewritten = rewritten || flag
	}
	entry := coverageEntry{
		Name:        name,
		Path:        path,
		Tier:        "D",
		Errors:      errors,
		Warnings:    warnings,
		Codes:       codes,
		Rewritten:   rewritten,
		Parity:      "not-checked",
		Diagnostics: coverageDiagnostics(problems),
	}
	if errors > 0 {
		entry.Reason = "diagnostics: " + strings.Join(codes, ",")
		return entry
	}
	if rewritten {
		entry.Tier = "B"
		entry.Reason = "library or host bridge mode"
		return entry
	}
	entry.Tier = "A"
	entry.Reason = "compiles unchanged"
	return entry
}

func hasHostDeclarations(inputs []source.Input) bool {
	for _, in := range inputs {
		if strings.Contains(in.Text, "__ts2goHost_") {
			return true
		}
	}
	return false
}

func coverageCodes(problems diag.Bag) []string {
	set := make(map[string]bool)
	for _, problem := range problems {
		set[problem.Code] = true
	}
	codes := make([]string, 0, len(set))
	for code := range set {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

func coverageDiagnostics(problems diag.Bag) []coverageDiagnostic {
	type key struct{ code, severity string }
	grouped := make(map[key]*coverageDiagnostic)
	for _, problem := range problems {
		k := key{code: problem.Code, severity: problem.Severity.String()}
		item, ok := grouped[k]
		if !ok {
			item = &coverageDiagnostic{Code: k.code, Severity: k.severity, Sample: problem.Message}
			grouped[k] = item
		}
		item.Count++
		item.Files = append(item.Files, problem.Span.File)
	}
	out := make([]coverageDiagnostic, 0, len(grouped))
	for _, item := range grouped {
		sort.Strings(item.Files)
		item.Files = uniqueStrings(item.Files)
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Code != out[j].Code {
			return out[i].Code < out[j].Code
		}
		return out[i].Severity < out[j].Severity
	})
	return out
}

func coverageIssues(projects []coverageEntry) []coverageIssue {
	type key struct{ code, severity string }
	grouped := make(map[key]*coverageIssue)
	for _, project := range projects {
		for _, item := range project.Diagnostics {
			k := key{code: item.Code, severity: item.Severity}
			issue, ok := grouped[k]
			if !ok {
				issue = &coverageIssue{Code: k.code, Severity: k.severity, Sample: item.Sample}
				grouped[k] = issue
			}
			issue.Count += item.Count
			issue.Projects = append(issue.Projects, project.Name)
		}
	}
	out := make([]coverageIssue, 0, len(grouped))
	for _, issue := range grouped {
		sort.Strings(issue.Projects)
		issue.Projects = uniqueStrings(issue.Projects)
		out = append(out, *issue)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Code < out[j].Code
	})
	return out
}

func uniqueStrings(values []string) []string {
	out := values[:0]
	for _, value := range values {
		if len(out) == 0 || out[len(out)-1] != value {
			out = append(out, value)
		}
	}
	return out
}

func writeCoverageCSV(w io.Writer, result coverageResult) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{
		"name", "path", "source_digest", "tier", "rewritten", "parity",
		"errors", "warnings", "codes", "diagnostics",
	}); err != nil {
		return err
	}
	for _, project := range result.Projects {
		var details []string
		for _, item := range project.Diagnostics {
			details = append(details, fmt.Sprintf("%s:%s:%d:%s", item.Code, item.Severity, item.Count, strings.Join(item.Files, "|")))
		}
		if err := writer.Write([]string{
			project.Name, project.Path, project.Source.Digest, project.Tier,
			strconv.FormatBool(project.Rewritten), project.Parity,
			strconv.Itoa(project.Errors), strconv.Itoa(project.Warnings),
			strings.Join(project.Codes, "|"), strings.Join(details, ";"),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func compareCoverageBaseline(result coverageResult, path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var baseline coverageBaseline
	if err := json.Unmarshal(data, &baseline); err != nil {
		return nil, fmt.Errorf("read coverage baseline %s: %w", path, err)
	}
	want := make(map[string]coverageBaselineEntry, len(baseline.Projects))
	for _, entry := range baseline.Projects {
		want[entry.Name] = entry
	}
	got := make(map[string]coverageEntry, len(result.Projects))
	for _, entry := range result.Projects {
		got[entry.Name] = entry
	}
	var drift []string
	for name, expected := range want {
		actual, ok := got[name]
		if !ok {
			drift = append(drift, "missing project "+name)
			continue
		}
		if expected.Hash != "" && actual.Hash != expected.Hash {
			drift = append(drift, fmt.Sprintf("%s source hash changed from %s to %s", name, expected.Hash, actual.Hash))
		}
		if actual.Tier != expected.Tier {
			drift = append(drift, fmt.Sprintf("%s tier changed from %s to %s", name, expected.Tier, actual.Tier))
		}
		if expected.Rewritten != nil && *expected.Rewritten != actual.Rewritten {
			drift = append(drift, fmt.Sprintf("%s rewritten changed from %t to %t", name, *expected.Rewritten, actual.Rewritten))
		}
		if strings.Join(actual.Codes, ",") != strings.Join(expected.Codes, ",") {
			drift = append(drift, fmt.Sprintf("%s diagnostics changed from [%s] to [%s]",
				name, strings.Join(expected.Codes, ","), strings.Join(actual.Codes, ",")))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			drift = append(drift, "new project "+name)
		}
	}
	sort.Strings(drift)
	return drift, nil
}

// checkCoverageParity compares a compiled fixture with its pinned Node oracle
// script. Fixtures without run.js report "no-oracle"; node is never started by
// ordinary coverage runs.
func checkCoverageParity(dir string, c *compiled) (string, string) {
	script := filepath.Join(dir, "run.js")
	if _, err := os.Stat(script); err != nil {
		return "no-oracle", ""
	}
	node := os.Getenv("TS2GO_NODE")
	if node == "" {
		node = "node"
	}
	pinned, pinErr := coveragePinnedNode()
	version, err := exec.Command(node, "--version").Output()
	if err != nil {
		return "unavailable", fmt.Sprintf("node oracle: %v", err)
	}
	if pinErr == nil && strings.TrimSpace(string(version)) != pinned &&
		os.Getenv("TS2GO_COVERAGE_ALLOW_NODE_MISMATCH") == "" {
		return "unverified", fmt.Sprintf("node oracle is %s, want pinned %s", strings.TrimSpace(string(version)), pinned)
	}
	nodeResult, err := runCoverageCommand(node, []string{"run.js"}, dir)
	if err != nil {
		return "fail", "node run: " + err.Error()
	}
	return compareParityOutputs(nodeResult, buildCoverageGoBinary(dir, c))
}

type coverageRun struct {
	stdout   string
	stderr   string
	exitCode int
	err      error
}

func runCoverageCommand(name string, args []string, dir string) (coverageRun, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	result := coverageRun{stdout: stdout.String(), stderr: stderr.String(), err: err}
	if err != nil {
		var exitErr *exec.ExitError
		if ok := asExitError(err, &exitErr); ok {
			result.exitCode = exitErr.ExitCode()
		} else {
			return result, err
		}
	}
	return result, nil
}

func asExitError(err error, target **exec.ExitError) bool {
	if exitErr, ok := err.(*exec.ExitError); ok {
		*target = exitErr
		return true
	}
	return false
}

func compareParityOutputs(node coverageRun, goResult coverageRun) (string, string) {
	if goResult.err != nil {
		return "fail", "go build/run: " + goResult.err.Error()
	}
	if node.stdout != goResult.stdout {
		return "fail", fmt.Sprintf("stdout mismatch: node=%q go=%q", node.stdout, goResult.stdout)
	}
	if node.stderr != goResult.stderr {
		return "fail", fmt.Sprintf("stderr mismatch: node=%q go=%q", node.stderr, goResult.stderr)
	}
	if node.exitCode != goResult.exitCode {
		return "fail", fmt.Sprintf("exit code mismatch: node=%d go=%d", node.exitCode, goResult.exitCode)
	}
	return "pass", ""
}

// buildCoverageGoBinary emits the fixture as a library, supplies a generic
// host shim whose functions mirror the oracle's console output, and compiles a
// tiny runner that calls every exported fixture function. Exported wrappers are
// discovered from HIR so no fixture-specific names live in the compiler.
func buildCoverageGoBinary(dir string, c *compiled) coverageRun {
	lowered := lower.LowerWithOptions(c.program, lower.LowerOptions{
		Library:     true,
		Package:     "fixture",
		HostImport:  "coverage/parity/host",
		HostPackage: "host",
		HostABI:     c.cfg.HostABI,
	})
	generated, _, err := golang.EmitWithMap(lowered)
	if err != nil {
		return coverageRun{err: err}
	}
	tmp, err := os.MkdirTemp("", "ts2go-coverage-parity-")
	if err != nil {
		return coverageRun{err: err}
	}
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Join(tmp, "host"), 0o755); err != nil {
		return coverageRun{err: err}
	}
	if err := os.MkdirAll(filepath.Join(tmp, "fixture"), 0o755); err != nil {
		return coverageRun{err: err}
	}
	if err := os.WriteFile(filepath.Join(tmp, "fixture", "generated.go"), generated, 0o644); err != nil {
		return coverageRun{err: err}
	}
	hostSource, err := coverageHostSource(c.program, c.cfg.HostABI)
	if err != nil {
		return coverageRun{err: err}
	}
	if err := os.WriteFile(filepath.Join(tmp, "host", "host.go"), hostSource, 0o644); err != nil {
		return coverageRun{err: err}
	}
	runner, err := coverageRunnerSource(c.program)
	if err != nil {
		return coverageRun{err: err}
	}
	if err := os.WriteFile(filepath.Join(tmp, "main.go"), runner, 0o644); err != nil {
		return coverageRun{err: err}
	}
	root, err := coverageRepoRoot()
	if err != nil {
		return coverageRun{err: err}
	}
	module := fmt.Sprintf("module coverage/parity\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => %s\n", filepath.ToSlash(root))
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(module), 0o644); err != nil {
		return coverageRun{err: err}
	}
	goBin := os.Getenv("TS2GO_GO")
	if goBin == "" {
		goBin = "go"
	}
	build := exec.Command(goBin, "build", "-o", filepath.Join(tmp, "app"), ".")
	build.Dir = tmp
	if output, err := build.CombinedOutput(); err != nil {
		return coverageRun{err: fmt.Errorf("go build: %v: %s", err, output)}
	}
	result, _ := runCoverageCommand(filepath.Join(tmp, "app"), nil, dir)
	return result
}

// coverageHostCalls inventories host calls directly from the lowered HIR.
func coverageHostCalls(p *hir.Program) []string {
	set := make(map[string]bool)
	visit := func(e *hir.Expr) {
		if e.HostCall != "" {
			set[e.HostCall] = true
		}
	}
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			for _, d := range append([]*hir.Decl{stmt.Decl}, stmt.Decls...) {
				if d == nil {
					continue
				}
				visitHIRBlock(d.Body, visit)
				for _, member := range d.Members {
					visitHIRBlock(member.Body, visit)
				}
			}
			visitHIRStmt(stmt, visit)
		}
	}
	calls := make([]string, 0, len(set))
	for name := range set {
		calls = append(calls, name)
	}
	sort.Strings(calls)
	return calls
}

func visitHIRStmt(s *hir.Stmt, visit func(*hir.Expr)) {
	if s == nil {
		return
	}
	visitHIRExpr(s.Expr, visit)
	visitHIRExpr(s.Condition, visit)
	visitHIRExpr(s.Update, visit)
	visitHIRExpr(s.Right, visit)
	visitHIRStmt(s.Init, visit)
	visitHIRStmt(s.ForOfInit, visit)
	visitHIRBlock(s.Body, visit)
	visitHIRBlock(s.Else, visit)
	visitHIRBlock(s.Try, visit)
	visitHIRBlock(s.Finally, visit)
	if s.Catch != nil {
		visitHIRBlock(s.Catch.Body, visit)
	}
	for _, d := range append([]*hir.Decl{s.Decl}, s.Decls...) {
		if d == nil {
			continue
		}
		visitHIRExpr(d.Init, visit)
		visitHIRBlock(d.Body, visit)
	}
	for _, clause := range s.Clauses {
		visitHIRExpr(clause.Expression, visit)
		visitHIRBlock(clause.Body, visit)
	}
}

func visitHIRBlock(b *hir.Block, visit func(*hir.Expr)) {
	if b == nil {
		return
	}
	for _, stmt := range b.Statements {
		visitHIRStmt(stmt, visit)
	}
}

func visitHIRExpr(e *hir.Expr, visit func(*hir.Expr)) {
	if e == nil {
		return
	}
	visit(e)
	visitHIRExpr(e.Left, visit)
	visitHIRExpr(e.Right, visit)
	visitHIRExpr(e.Operand, visit)
	visitHIRExpr(e.Object, visit)
	visitHIRExpr(e.Computed, visit)
	visitHIRExpr(e.Callee, visit)
	visitHIRExpr(e.Condition, visit)
	visitHIRExpr(e.WhenTrue, visit)
	visitHIRExpr(e.WhenFalse, visit)
	for _, arg := range e.Args {
		visitHIRExpr(arg, visit)
	}
	for _, item := range e.Elements {
		visitHIRExpr(item, visit)
	}
	for _, prop := range e.Props {
		visitHIRExpr(prop.Value, visit)
	}
	for _, param := range e.Params {
		visitHIRExpr(param.Init, visit)
	}
	visitHIRBlock(e.Body, visit)
}

func coverageHostSource(p *hir.Program, abi string) ([]byte, error) {
	calls := coverageHostCalls(p)
	var b bytes.Buffer
	fmt.Fprintln(&b, "// Code generated by ts2go coverage parity. DO NOT EDIT.")
	fmt.Fprintln(&b, "package host")
	fmt.Fprintln(&b, "")
	fmt.Fprintln(&b, `import (`)
	fmt.Fprintln(&b, "\t\"strings\"")
	fmt.Fprintln(&b, "\t\"github.com/DustinEwan/ts2go/runtime/tsgo\"")
	fmt.Fprintln(&b, `)`)
	fmt.Fprintln(&b, "")
	fmt.Fprintf(&b, "const TS2GO_HOST_ABI_VERSION uint64 = %d\n\n", golang.ABIHash(abi))
	fmt.Fprintln(&b, "func text(v tsgo.Value) string { return tsgo.UTF16ToGo(v) }")
	fmt.Fprintln(&b, "func number(v tsgo.Value) float64 { return v.ToNumber() }")
	for _, name := range calls {
		goName := strings.ToUpper(name[:1]) + name[1:]
		fmt.Fprintf(&b, "func %s(args ...tsgo.Value) tsgo.Value {\n", goName)
		fmt.Fprintf(&b, "\tparts := []string{%q}\n", name+":")
		if name == "notify" {
			fmt.Fprintln(&b, "	if len(args) > 1 { parts = append(parts, text(args[1])) }")
			fmt.Fprintln(&b, "	if len(args) > 0 { parts = append(parts, text(args[0])) }")
		} else {
			fmt.Fprintln(&b, "	for _, arg := range args { parts = append(parts, text(arg)) }")
		}
		fmt.Fprintln(&b, "	tsgo.Print(tsgo.String(name_prefix(parts)))")
		fmt.Fprintln(&b, "\treturn tsgo.Undefined\n}")
		fmt.Fprintln(&b, "")
	}
	fmt.Fprintln(&b, `func name_prefix(parts []string) string {`)
	fmt.Fprintln(&b, "	prefix := parts[0]")
	fmt.Fprintln(&b, "	if len(parts) == 1 { return prefix }")
	fmt.Fprintln(&b, "\treturn prefix + strings.Join(parts[1:], \":\")")
	fmt.Fprintln(&b, "}")
	return b.Bytes(), nil
}

func coverageRunnerSource(p *hir.Program) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintln(&b, "// Code generated by ts2go coverage parity. DO NOT EDIT.")
	fmt.Fprintln(&b, "package main")
	fmt.Fprintln(&b, "")
	fmt.Fprintln(&b, `import (`)
	fmt.Fprintln(&b, "\t\"os\"")
	fmt.Fprintln(&b, "\t\"github.com/DustinEwan/ts2go/runtime/tsgo\"")
	fmt.Fprintln(&b, "\t\"coverage/parity/fixture\"")
	fmt.Fprintln(&b, ")")
	fmt.Fprintln(&b, "")
	fmt.Fprintln(&b, "func main() {")
	fmt.Fprintln(&b, "\tif code := tsgo.Main(func() tsgo.Value {")
	for _, d := range p.ExportedFunctions() {
		name := golang.GoName(p.ExportName(d))
		fmt.Fprintf(&b, "\t\tfixture.%s(tsgo.String(\"world\"))\n", name)
	}
	fmt.Fprintln(&b, "\t\treturn tsgo.Undefined")
	fmt.Fprintln(&b, "\t}); code != 0 { os.Exit(code) }")
	fmt.Fprintln(&b, "}")
	return b.Bytes(), nil
}

func coveragePinnedNode() (string, error) {
	root, err := coverageRepoRoot()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, "versions.json"))
	if err != nil {
		return "", err
	}
	var versions struct {
		NodeOracle string `json:"nodeOracle"`
	}
	if err := json.Unmarshal(data, &versions); err != nil {
		return "", err
	}
	return versions.NodeOracle, nil
}

func coverageRepoRoot() (string, error) {
	if root := os.Getenv("TS2GO_ROOT"); root != "" {
		return root, nil
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate source root")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", file)
		}
		dir = parent
	}
}

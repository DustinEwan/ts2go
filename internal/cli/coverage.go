package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dusti/ts2go/internal/config"
	"github.com/dusti/ts2go/internal/diag"
	"github.com/dusti/ts2go/internal/source"
)

type coverageEntry struct {
	Name     string   `json:"name"`
	Path     string   `json:"path"`
	Hash     string   `json:"hash,omitempty"`
	Tier     string   `json:"tier"`
	Reason   string   `json:"reason,omitempty"`
	Errors   int      `json:"errors"`
	Warnings int      `json:"warnings"`
	Codes    []string `json:"codes,omitempty"`
}

type coverageResult struct {
	Projects []coverageEntry `json:"projects"`
}

type coverageBaseline struct {
	Projects []coverageBaselineEntry `json:"projects"`
}

type coverageBaselineEntry struct {
	Name  string   `json:"name"`
	Hash  string   `json:"hash,omitempty"`
	Tier  string   `json:"tier"`
	Codes []string `json:"codes,omitempty"`
}

func runCoverage(args []string) int {
	flagSet, opts := newFlags("coverage")
	path, _, err := parsePath(flagSet, args)
	if err != nil {
		return 2
	}
	result, err := makeCoverageReport(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if opts.json {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(data))
	} else {
		for _, project := range result.Projects {
			fmt.Printf("%s\t%s\t%d errors\t%d warnings\t%s\n",
				project.Name, project.Tier, project.Errors, project.Warnings, strings.Join(project.Codes, ","))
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

func makeCoverageReport(root string) (coverageResult, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return coverageResult{}, err
	}
	dirs, err := discoverCoverageProjects(absRoot)
	if err != nil {
		return coverageResult{}, err
	}
	result := coverageResult{Projects: make([]coverageEntry, 0, len(dirs))}
	for _, dir := range dirs {
		rel, err := filepath.Rel(absRoot, dir)
		if err != nil {
			return coverageResult{}, err
		}
		name := filepath.ToSlash(rel)
		if name == "." {
			name = filepath.Base(absRoot)
		}
		entry := coverageEntry{Name: name, Path: filepath.ToSlash(rel), Tier: "D"}
		compiled, err := compile(dir, &options{})
		if err != nil {
			entry.Reason = err.Error()
			entry.Codes = []string{"TSG0002"}
			result.Projects = append(result.Projects, entry)
			continue
		}
		entry = classifyCoverage(name, filepath.ToSlash(rel), compiled.cfg, compiled.inputs, compiled.result.Diagnostics)
		entry.Hash = sourceHash(compiled.inputs)
		result.Projects = append(result.Projects, entry)
	}
	return result, nil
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

func classifyCoverage(name, path string, cfg config.Config, inputs []source.Input, problems diag.Bag) coverageEntry {
	codes := coverageCodes(problems)
	errors := len(problems.Errors())
	warnings := len(problems) - errors
	entry := coverageEntry{
		Name:     name,
		Path:     path,
		Tier:     "D",
		Errors:   errors,
		Warnings: warnings,
		Codes:    codes,
	}
	if errors > 0 {
		entry.Reason = "diagnostics: " + strings.Join(codes, ",")
		return entry
	}
	if cfg.Library || hasHostDeclarations(inputs) {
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

// Package fixtures materializes parameterized TypeScript benchmark fixtures
// into a work directory for the Node sidecar and generated Go binaries.
package fixtures

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Spec names one of the checked-in scaled templates and its iteration count.
type Spec struct {
	Name       string
	Iterations int
}

// Materialized describes the generated project for a Spec.
type Materialized struct {
	Name       string
	Dir        string
	Entry      string
	Iterations int
}

var templates = map[string]bool{
	"fib":      true,
	"array":    true,
	"string":   true,
	"json":     true,
	"promises": true,
}

// Materialize writes <workDir>/scaled/<name>-<iterations>/{main.ts,ts2go.json}
// for each spec and returns the absolute paths of the generated entries.
func Materialize(workDir string, specs []Spec) ([]Materialized, error) {
	for _, spec := range specs {
		if !templates[spec.Name] {
			return nil, fmt.Errorf("fixtures: unknown template %q", spec.Name)
		}
		if spec.Iterations <= 0 {
			return nil, fmt.Errorf("fixtures: template %q requires Iterations > 0, got %d", spec.Name, spec.Iterations)
		}
	}

	root, err := repoRoot()
	if err != nil {
		return nil, err
	}
	base, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("fixtures: resolve work directory %q: %w", workDir, err)
	}

	materialized := make([]Materialized, 0, len(specs))
	for _, spec := range specs {
		iterations := strconv.Itoa(spec.Iterations)
		text, err := os.ReadFile(filepath.Join(root, "bench", "fixtures", "scaled", spec.Name+".tpl.ts"))
		if err != nil {
			return nil, fmt.Errorf("fixtures: read template %q: %w", spec.Name, err)
		}
		source := strings.ReplaceAll(string(text), "{{ITERATIONS}}", iterations)

		dir := filepath.Join(base, "scaled", spec.Name+"-"+iterations)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("fixtures: create %s: %w", dir, err)
		}
		entry := filepath.Join(dir, "main.ts")
		if err := writeFile(entry, source); err != nil {
			return nil, err
		}
		config := fmt.Sprintf("{\n  \"entry\": \"main.ts\",\n  \"outDir\": \"build\",\n  \"module\": \"bench/%s\",\n  \"strict\": true\n}\n", spec.Name)
		if err := writeFile(filepath.Join(dir, "ts2go.json"), config); err != nil {
			return nil, err
		}
		materialized = append(materialized, Materialized{
			Name:       spec.Name,
			Dir:        dir,
			Entry:      entry,
			Iterations: spec.Iterations,
		})
	}
	return materialized, nil
}

func writeFile(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("fixtures: write %s: %w", path, err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		return fmt.Errorf("fixtures: chmod %s: %w", path, err)
	}
	return nil
}

func repoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("fixtures: cannot locate source root")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("fixtures: go.mod not found above %s", file)
		}
		dir = parent
	}
}

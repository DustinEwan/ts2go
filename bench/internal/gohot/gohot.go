// Package gohot builds persistent Go runners from ts2go's generated main.go.
// The compiler is unchanged: the generated entry is rewritten only enough to
// turn its one-shot main into a callable function for a request loop.
package gohot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Spec names one generated program to wrap in a persistent runner.
type Spec struct {
	Name         string
	GeneratedDir string
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Build writes a runner package under workDir and compiles it. It returns the
// absolute path to the resulting binary.
func Build(root, workDir string, spec Spec) (string, error) {
	if !safeName.MatchString(spec.Name) {
		return "", fmt.Errorf("gohot: unsafe case name %q", spec.Name)
	}
	generated, err := os.ReadFile(filepath.Join(spec.GeneratedDir, "main.go"))
	if err != nil {
		return "", fmt.Errorf("gohot: read generated main: %w", err)
	}
	transformed, err := transform(string(generated))
	if err != nil {
		return "", err
	}
	template, err := os.ReadFile(templatePath())
	if err != nil {
		return "", fmt.Errorf("gohot: read runner template: %w", err)
	}

	dir := filepath.Join(workDir, "hot", spec.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	files := map[string]string{
		"main.go":   transformed,
		"runner.go": string(template),
		"go.mod": fmt.Sprintf("module github.com/DustinEwan/ts2go/hot/%s\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => %s\n",
			spec.Name, filepath.ToSlash(root)),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return "", err
		}
	}

	cmd := exec.Command("go", "build", "-o", "runner", ".")
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("gohot: build %s: %v: %s", spec.Name, err, output)
	}
	return filepath.Join(dir, "runner"), nil
}

func transform(source string) (string, error) {
	const mainSignature = "func main() {"
	const oldTail = `}); code != 0 {
		os.Exit(code)
	}
}`
	const newTail = `}); code != 0 {
		return code
	}
	return 0
}`
	// Async main wrappers drain timer turns and microtasks after the exit
	// check; keep those calls on the success path of the rewritten runner.
	const asyncOldTail = `}); code != 0 {
		os.Exit(code)
	}
	tsgo.DrainTimerTurns(-1)
	tsgo.RunMicrotasks()
}`
	const asyncNewTail = `}); code != 0 {
		return code
	}
	tsgo.DrainTimerTurns(-1)
	tsgo.RunMicrotasks()
	return 0
}`
	result := strings.Replace(source, "\t\"os\"\n", "", 1)
	if !strings.Contains(result, mainSignature) {
		return "", fmt.Errorf("gohot: generated source has no main function")
	}
	result = strings.Replace(result, mainSignature, "func __ts2go_bench_runGenerated() int {", 1)
	switch {
	case strings.Contains(result, oldTail):
		return strings.Replace(result, oldTail, newTail, 1), nil
	case strings.Contains(result, asyncOldTail):
		return strings.Replace(result, asyncOldTail, asyncNewTail, 1), nil
	}
	return "", fmt.Errorf("gohot: generated source has no expected exit tail")
}

func templatePath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot resolve gohot package path")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "bench", "gohot", "runner.go.tpl")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("cannot find ts2go repo root")
		}
		dir = parent
	}
}

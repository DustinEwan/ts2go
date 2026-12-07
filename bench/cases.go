package bench

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Case describes one TypeScript program that is run by both engines.
type Case struct {
	Name          string
	SourceDir     string
	Entry         string
	Module        string
	StdoutGolden  string
	StderrGolden  string
	ExpectError   bool
	Iterations    int // 0 for the unmodified examples
	GoldenChecked bool
}

var exampleNames = []string{
	"apis",
	"array_methods",
	"async",
	"for_of",
	"generics",
	"microtasks",
	"modules",
	"ops",
	"promises",
	"string_methods",
	"switch",
	"throws",
	"try_catch",
	"type_erasure",
	"utilities",
}

var scaledNames = []string{"fib", "array", "string", "json", "promises"}

// repoRoot resolves from this file's location so benchmarks do not depend on
// the caller's working directory.
func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot resolve bench/cases.go path")
	}
	dir := filepath.Dir(file)
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && len(data) > 0 && containsModule(data, "module github.com/DustinEwan/ts2go") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("cannot find ts2go repo root")
		}
		dir = parent
	}
}

func containsModule(data []byte, want string) bool {
	return len(data) >= len(want) && string(data[:len(want)]) == want
}

func exampleCases(root string) []Case {
	cases := make([]Case, 0, len(exampleNames))
	for _, name := range exampleNames {
		dir := filepath.Join(root, "examples", name)
		c := Case{
			Name:      name,
			SourceDir: dir,
			Entry:     filepath.Join(dir, "main.ts"),
			Module:    "example.com/ts2go/" + name,
		}
		goldenDir := filepath.Join(root, "testdata", "cases", name)
		if data, err := os.ReadFile(filepath.Join(goldenDir, "run.txt")); err == nil {
			c.StdoutGolden = string(data)
			c.GoldenChecked = true
		}
		if data, err := os.ReadFile(filepath.Join(goldenDir, "run.err.txt")); err == nil {
			c.StderrGolden = string(data)
		}
		if name == "throws" {
			c.ExpectError = true
		}
		cases = append(cases, c)
	}
	return cases
}

func scaledCaseName(name string, iterations int) string {
	return fmt.Sprintf("scaled-%s-%d", name, iterations)
}

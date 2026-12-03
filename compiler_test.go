package ts2go_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dusti/ts2go/internal/cli"
	"github.com/dusti/ts2go/internal/testutil/golden"
	nodeoracle "github.com/dusti/ts2go/internal/testutil/node"
)

func TestFixturesEndToEnd(t *testing.T) {
	nodeoracle.RequirePinned(t)
	if testing.Short() {
		t.Skip("end-to-end fixtures require go build")
	}
	for _, name := range []string{"utilities", "ops", "microtasks", "generics", "switch", "promises", "modules", "apis", "async", "try_catch", "for_of", "type_erasure"} {
		t.Run(name, func(t *testing.T) {
			out := t.TempDir()
			code := cli.Run([]string{"build", filepath.Join("examples", name), "-o", out, "-m", "example.com/ts2go/" + name})
			if code != 0 {
				t.Fatalf("build failed with code %d", code)
			}
			cmd := exec.Command(filepath.Join(out, "app"))
			var gotOut, gotErr bytes.Buffer
			cmd.Stdout = &gotOut
			cmd.Stderr = &gotErr
			if err := cmd.Run(); err != nil {
				t.Fatalf("run generated binary: %v\nstdout:\n%s\nstderr:\n%s", err, gotOut.String(), gotErr.String())
			}
			want := golden.Want(t, filepath.Join("testdata", "cases", name, "run.txt"))
			golden.WriteIfUpdate(t, filepath.Join("testdata", "cases", name, "run.txt"), gotOut.String())
			golden.Compare(t, "golden output", want, gotOut.String())

			errPath := filepath.Join("testdata", "cases", name, "run.err.txt")
			wantErr := optionalGolden(t, errPath)
			golden.Compare(t, "golden stderr", wantErr, gotErr.String())

			oracle := nodeoracle.RunFile(t, filepath.Join("examples", name, "run.js"))
			if oracle.ExitCode != 0 {
				t.Fatalf("Node oracle exited %d\nstdout:\n%s\nstderr:\n%s", oracle.ExitCode, oracle.Stdout, oracle.Stderr)
			}
			golden.Compare(t, "Node differential stdout", string(oracle.Stdout), gotOut.String())
			golden.Compare(t, "Node differential stderr", string(oracle.Stderr), gotErr.String())

			if _, err := os.Stat(filepath.Join(out, "main.go")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestThrownProgramMatchesNodeExitAndStderr(t *testing.T) {
	nodeoracle.RequirePinned(t)
	if testing.Short() {
		t.Skip("end-to-end fixtures require go build")
	}
	out := t.TempDir()
	if code := cli.Run([]string{"build", filepath.Join("examples", "throws"), "-o", out, "-m", "example.com/ts2go/throws"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}

	goOut, goErr, goCode := runCommand(t, filepath.Join(out, "app"))
	oracle := nodeoracle.RunFile(t, filepath.Join("examples", "throws", "run.js"))
	if goCode != 1 || oracle.ExitCode != 1 {
		t.Fatalf("exit codes: go=%d node=%d, want both 1", goCode, oracle.ExitCode)
	}
	if string(goOut) != string(oracle.Stdout) {
		t.Fatalf("stdout mismatch\ngo: %q\nnode: %q", goOut, oracle.Stdout)
	}
	if errorLine(goErr) != errorLine(oracle.Stderr) {
		t.Fatalf("TypeError line mismatch\ngo: %q\nnode: %q", errorLine(goErr), errorLine(oracle.Stderr))
	}
}

func TestCacheReusedAcrossCompilerProcesses(t *testing.T) {
	realNode, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/cachetest","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), "declare function print(value: string): void;\nprint(\"cached\");\n")
	counter := filepath.Join(t.TempDir(), "node-calls")
	wrapper := filepath.Join(t.TempDir(), "node-wrapper.sh")
	script := "#!/bin/sh\necho x >> \"" + counter + "\"\nexec \"" + realNode + "\" \"$@\"\n"
	writeTestFile(t, wrapper, script)
	if err := os.Chmod(wrapper, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TS2GO_NODE", wrapper)
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())

	if code := cli.Run([]string{"check", project}); code != 0 {
		t.Fatalf("first check failed with code %d", code)
	}
	first := countLines(t, counter)
	if first == 0 {
		t.Fatal("first check did not invoke the Node oracle")
	}
	if code := cli.Run([]string{"check", project}); code != 0 {
		t.Fatalf("second check failed with code %d", code)
	}
	if got := countLines(t, counter); got != first {
		t.Fatalf("cache hit still invoked Node: first=%d second=%d", first, got)
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func countLines(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return len(strings.Split(strings.TrimSpace(string(data)), "\n"))
}

func runCommand(t *testing.T, name string, args ...string) ([]byte, []byte, int) {
	t.Helper()
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run %s: %v", name, err)
		}
		code = exitErr.ExitCode()
	}
	return stdout.Bytes(), stderr.Bytes(), code
}

func errorLine(b []byte) string {
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "TypeError:") {
			return line
		}
	}
	return ""
}

func optionalGolden(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSourcemapSidecar(t *testing.T) {
	out := t.TempDir()
	code := cli.Run([]string{"build", filepath.Join("examples", "try_catch"), "-o", out,
		"-m", "example.com/ts2go/trycatch", "--sourcemap"})
	if code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	generated, err := os.ReadFile(filepath.Join(out, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "//line main.ts:") {
		t.Fatal("generated Go lacks //line directives")
	}
	hasColumn := false
	for _, line := range strings.Split(string(generated), "\n") {
		if strings.HasPrefix(line, "//line main.ts:") && len(strings.Split(line, ":")) >= 3 {
			hasColumn = true
		}
	}
	if !hasColumn {
		t.Fatal("//line directives lack UTF-16 columns")
	}
	data, err := os.ReadFile(filepath.Join(out, "main.go.map"))
	if err != nil {
		t.Fatal(err)
	}
	var sm struct {
		Version  int `json:"version"`
		Mappings []struct {
			GeneratedLine int    `json:"generatedLine"`
			Source        string `json:"source"`
			SourceLine    int    `json:"sourceLine"`
			SourceColumn  int    `json:"sourceColumn"`
		} `json:"mappings"`
	}
	if err := json.Unmarshal(data, &sm); err != nil {
		t.Fatal(err)
	}
	if sm.Version != 1 || len(sm.Mappings) == 0 {
		t.Fatalf("unexpected source map: %s", data)
	}
	for _, m := range sm.Mappings {
		if m.Source != "main.ts" || m.SourceLine <= 0 || m.SourceColumn <= 0 || m.GeneratedLine <= 0 {
			t.Fatalf("invalid mapping: %+v", m)
		}
	}
}

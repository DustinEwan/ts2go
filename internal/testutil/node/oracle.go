// Package node runs commands against the pinned Node conformance oracle.
//
// All differential tests in this repository should go through this package so
// that a mismatched oracle fails loudly instead of producing misleading
// conformance results.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Result captures the observable output of an oracle invocation.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

type versions struct {
	NodeOracle string `json:"nodeOracle"`
}

var (
	pinnedOnce sync.Once
	pinned     string
	pinErr     error
)

// Pinned returns the Node version declared in versions.json.
func Pinned() string {
	pinnedOnce.Do(func() {
		root, err := repoRoot()
		if err != nil {
			pinErr = err
			return
		}
		data, err := os.ReadFile(filepath.Join(root, "versions.json"))
		if err != nil {
			pinErr = err
			return
		}
		var v versions
		if err := json.Unmarshal(data, &v); err != nil {
			pinErr = err
			return
		}
		if v.NodeOracle == "" {
			pinErr = errors.New("versions.json has no nodeOracle")
			return
		}
		pinned = v.NodeOracle
	})
	return pinned
}

// Command returns the configured Node executable.
func Command() string {
	if path := os.Getenv("TS2GO_NODE"); path != "" {
		return path
	}
	return "node"
}

// RequirePinned verifies that the configured Node is the pinned oracle.
func RequirePinned(t testing.TB) string {
	t.Helper()
	want := Pinned()
	if pinErr != nil {
		t.Fatalf("read pinned Node version: %v", pinErr)
	}
	out, err := exec.Command(Command(), "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("run %s --version: %v\n%s", Command(), err, out)
	}
	if got := strings.TrimSpace(string(out)); got != want {
		t.Fatalf("Node oracle version mismatch: got %s, want %s (override with TS2GO_NODE)", got, want)
	}
	return Command()
}

// RunFile runs a JavaScript file with the pinned oracle.
func RunFile(t testing.TB, path string) Result {
	t.Helper()
	return RunArgs(t, path)
}

// RunScript runs JavaScript source with the pinned oracle.
func RunScript(t testing.TB, script string) Result {
	t.Helper()
	return RunArgs(t, "-e", script)
}

// RunArgs invokes Node with explicit arguments and captures stdout, stderr and
// the exit status separately.
func RunArgs(t testing.TB, args ...string) Result {
	t.Helper()
	exe := RequirePinned(t)
	timeout := 30 * time.Second
	if raw := os.Getenv("TS2GO_NODE_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			t.Fatalf("invalid TS2GO_NODE_TIMEOUT %q: %v", raw, err)
		}
		timeout = d
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = repoDirOrDot(t)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			if ctx.Err() != nil {
				t.Fatalf("Node oracle timed out after %s: %v", timeout, err)
			}
			t.Fatalf("run %s %v: %v", exe, args, err)
		}
		code = exitErr.ExitCode()
	}
	return Result{Stdout: []byte(stdout.String()), Stderr: []byte(stderr.String()), ExitCode: code}
}

// Output runs Node and returns combined stdout/stderr, failing on non-zero exit.
func Output(t testing.TB, args ...string) string {
	t.Helper()
	r := RunArgs(t, args...)
	if r.ExitCode != 0 {
		t.Fatalf("Node exited %d\nstdout:\n%s\nstderr:\n%s", r.ExitCode, r.Stdout, r.Stderr)
	}
	return string(r.Stdout)
}

// ExitCode parses the exit-code string used in generated fixture output.
func ExitCode(t testing.TB, s string) int {
	t.Helper()
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("invalid exit code %q: %v", s, err)
	}
	return n
}

func repoDirOrDot(t testing.TB) string {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func repoRoot() (string, error) {
	dirs := []string{}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		dirs = append(dirs, filepath.Dir(file))
	}
	for _, dir := range dirs {
		for {
			if _, err := os.Stat(filepath.Join(dir, "versions.json")); err == nil {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", fmt.Errorf("cannot locate repository root containing versions.json")
}

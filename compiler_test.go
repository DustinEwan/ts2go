package ts2go_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dusti/ts2go/internal/cli"
	"github.com/dusti/ts2go/internal/testutil/golden"
)

func TestFixturesEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end fixtures require go build")
	}
	for _, name := range []string{"utilities", "ops", "microtasks", "generics", "switch", "promises", "modules", "apis", "async"} {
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

			node := exec.Command("node", filepath.Join("examples", name, "run.js"))
			var nodeOut, nodeErr bytes.Buffer
			node.Stdout = &nodeOut
			node.Stderr = &nodeErr
			if err := node.Run(); err != nil {
				t.Fatalf("run Node oracle: %v\nstdout:\n%s\nstderr:\n%s", err, nodeOut.String(), nodeErr.String())
			}
			golden.Compare(t, "Node differential stdout", nodeOut.String(), gotOut.String())
			golden.Compare(t, "Node differential stderr", nodeErr.String(), gotErr.String())

			if _, err := os.Stat(filepath.Join(out, "main.go")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestThrownProgramMatchesNodeExitAndStderr(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end fixtures require go build")
	}
	out := t.TempDir()
	if code := cli.Run([]string{"build", filepath.Join("examples", "throws"), "-o", out, "-m", "example.com/ts2go/throws"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}

	run := func(name string, args ...string) ([]byte, []byte, int) {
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

	goOut, goErr, goCode := run(filepath.Join(out, "app"))
	nodeOut, nodeErr, nodeCode := run("node", filepath.Join("examples", "throws", "run.js"))
	if goCode != 1 || nodeCode != 1 {
		t.Fatalf("exit codes: go=%d node=%d, want both 1", goCode, nodeCode)
	}
	if string(goOut) != string(nodeOut) {
		t.Fatalf("stdout mismatch\ngo: %q\nnode: %q", goOut, nodeOut)
	}
	errorLine := func(b []byte) string {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "TypeError:") {
				return line
			}
		}
		return ""
	}
	if errorLine(goErr) != errorLine(nodeErr) {
		t.Fatalf("TypeError line mismatch\ngo: %q\nnode: %q", errorLine(goErr), errorLine(nodeErr))
	}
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

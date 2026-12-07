package ts2go_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/cli"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/testutil/golden"
	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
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

func TestTemplatesAndCompoundAssignmentCompile(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/syntax","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), "declare function print(value: string): void;\n"+
		"const value = 2;\n"+
		"const s = `a${value}b`;\n"+
		"let result = \"start\";\n"+
		"const text = \"!\";\n"+
		"result += text;\n"+
		"const obj = { key: 2 };\n"+
		"obj.key += 3;\n"+
		"function wrap(v: string): string { return `outer ${`inner ${v}`} tail`; }\n"+
		"print(s); print(wrap(\"v\")); print(result); print(String(obj.key));\n")
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/syntax"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	generated, err := os.ReadFile(filepath.Join(out, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "tsgo.Add(") {
		t.Fatalf("generated Go does not use JS string/add semantics:\n%s", generated)
	}
	stdout, stderr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, stderr)
	}
	want := "a2b\nouter inner v tail\nstart!\n5\n"
	if string(stdout) != want {
		t.Fatalf("stdout mismatch: got %q, want %q", stdout, want)
	}
}

func TestSpreadArgumentsAndElementsCompile(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	nodeoracle.RequirePinned(t)
	src := "declare function print(value: string): void;\n" +
		"function record(first: number, ...rest: number[]): string {\n" +
		"  return JSON.stringify([first, ...rest]);\n" +
		"}\n" +
		"const values: number[] = [2, 3];\n" +
		"let evaluations = 0;\n" +
		"function source(): number[] { evaluations += 1; return values; }\n" +
		"print(record(1, ...source(), 4));\n" +
		"print(String(evaluations));\n" +
		"print(JSON.stringify([0, ...source(), 5]));\n" +
		"print(JSON.stringify([...values, ...values]));\n"
	js := "function record(first, ...rest) { return JSON.stringify([first, ...rest]); }\n" +
		"const values = [2, 3];\n" +
		"let evaluations = 0;\n" +
		"function source() { evaluations += 1; return values; }\n" +
		"console.log(record(1, ...source(), 4));\n" +
		"console.log(String(evaluations));\n" +
		"console.log(JSON.stringify([0, ...source(), 5]));\n" +
		"console.log(JSON.stringify([...values, ...values]));\n"

	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/spread","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), src)
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/spread"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	goOut, goErr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, goErr)
	}
	oracle := nodeoracle.RunScript(t, js)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstderr:\n%s", oracle.ExitCode, oracle.Stderr)
	}
	want := string(oracle.Stdout)
	if string(goOut) != want {
		t.Fatalf("stdout mismatch: got %q, want %q", goOut, want)
	}
	if want != "[1,2,3,4]\n1\n[0,2,3,5]\n[2,3,2,3]\n" {
		t.Fatalf("unexpected oracle output %q", want)
	}
}

func TestObjectDestructuringCompiles(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/destructure","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"),
		"declare function print(value: string): void;\n"+
			"const value = { text: \"ok\", sources: [{ key: \"a\", label: \"A\" }, { key: \"b\", label: \"B\" }] };\n"+
			"function run(): void {\n"+
			"  const { text, sources } = value;\n"+
			"  for (const { key, label } of sources) { print(key + label); }\n"+
			"  print(text);\n"+
			"}\n"+
			"run();\n")
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/destructure"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	stdout, stderr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, stderr)
	}
	want := "aA\nbB\nok\n"
	if string(stdout) != want {
		t.Fatalf("stdout mismatch: got %q, want %q", stdout, want)
	}
}

func TestDateNowAndNumericUpdatesCompile(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/updates","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"),
		"declare function print(value: string): void;\n"+
			"let i = 1;\n"+
			"const obj = { n: 2 };\n"+
			"const items = [3];\n"+
			"print(String(i++)); print(String(i));\n"+
			"print(String(++i)); print(String(i));\n"+
			"print(String(i--)); print(String(--i));\n"+
			"print(String(obj.n++)); print(String(obj.n));\n"+
			"print(String(++obj.n)); print(String(obj.n));\n"+
			"print(String(items[0]++)); print(String(++items[0]));\n"+
			"const now = Date.now();\n"+
			"print(typeof now); print(String(now > 0));\n")
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/updates"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	generated, err := os.ReadFile(filepath.Join(out, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "tsgo.NowMillis()") {
		t.Fatalf("generated Go does not call the Date clock:\n%s", generated)
	}
	stdout, stderr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, stderr)
	}
	want := "1\n2\n3\n3\n3\n1\n2\n3\n4\n4\n3\n5\nnumber\ntrue\n"
	if string(stdout) != want {
		t.Fatalf("stdout mismatch: got %q, want %q", stdout, want)
	}
}

func TestRegexNullishAndOptionalChainingCompile(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	nodeoracle.RequirePinned(t)
	src := `declare function print(value: string): void;
function maybeNumber(): number | undefined { return undefined; }
function maybeFunc(): ((x: number) => number) | undefined { return undefined; }
const pattern = /^[0-9a-fA-F]{20,}$/;
const flagged = /pattern/im;
const global = /pattern/g;
print(String(pattern.test("01234567890123456789")));
print(String(pattern.test("short")));
print(String(flagged.test("PATTERN")));
print(String(global.test("pattern")));
print(String("hello 123".match(/\d+/) !== null));
function right(): string { return "right"; }
print(String(maybeNumber() ?? right()));
print(String(maybeNumber() ?? right()));
print(String(maybeNumber() ?? right()));
const obj = { a: 5 };
print(String(obj?.a));
print(String(obj?.["a"]));
print(String((maybeNumber() as any)?.a));
print(String((maybeNumber() as any)?.["a"]));
print(String(maybeFunc()?.(2)));
`
	js := `const pattern = /^[0-9a-fA-F]{20,}$/;
const flagged = /pattern/im;
const global = /pattern/g;
console.log(String(pattern.test("01234567890123456789")));
console.log(String(pattern.test("short")));
console.log(String(flagged.test("PATTERN")));
console.log(String(global.test("pattern")));
console.log(String("hello 123".match(/\d+/) !== null));
function right() { return "right"; }
console.log(String(undefined ?? right()));
console.log(String(undefined ?? right()));
console.log(String(undefined ?? right()));
const obj = { a: 5 };
console.log(String(obj?.a));
console.log(String(obj?.["a"]));
console.log(String(undefined?.a));
console.log(String(undefined?.["a"]));
console.log(String(undefined?.(2)));
`
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/syntax2","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), src)
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/syntax2"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	goOut, goErr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, goErr)
	}
	oracle := nodeoracle.RunScript(t, js)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstderr:\n%s", oracle.ExitCode, oracle.Stderr)
	}
	if string(goOut) != string(oracle.Stdout) {
		t.Fatalf("stdout mismatch\ngo:   %q\nnode: %q", goOut, oracle.Stdout)
	}
}

func TestCallbackCanReferenceLaterBinding(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	src := `declare function print(value: string): void;
function sync(): string {
  const later = () => "sync-ok";
  const run = (fn: () => void) => fn();
  let result = "";
  run(() => { result = later(); });
  return result;
}
async function asyncFn(): Promise<string> {
  await Promise.resolve(1);
  const later = () => "async-ok";
  const run = (fn: () => void) => fn();
  let result = "";
  run(() => { result = later(); });
  return result;
}
print(sync());
asyncFn().then((value) => print(value));
`
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/forwardref","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), src)
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/forwardref"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	goOut, goErr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, goErr)
	}
	want := "sync-ok\nasync-ok\n"
	if string(goOut) != want {
		t.Fatalf("stdout mismatch: got %q, want %q", goOut, want)
	}
}

// An object-literal method shorthand must lower to a callable property rather
// than be rejected as an unsupported class member kind. Verified by building
// and running the generated binary, so the test does not depend on the pinned
// Node oracle being installed.
func TestObjectLiteralMethodShorthandCompiles(t *testing.T) {
	if _, err := tsapi.New(); err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	src := "declare function print(value: string): void;\n" +
		"const widget = {\n" +
		"  label: \"title\",\n" +
		"  render(width: number): string[] {\n" +
		"    return [\"title\", String(width)];\n" +
		"  },\n" +
		"  blank() {},\n" +
		"};\n" +
		"print(widget.label);\n"

	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "ts2go.json"), `{"entry":"main.ts","outDir":"build","module":"example.com/ts2go/objlitmethod","strict":true}`)
	writeTestFile(t, filepath.Join(project, "main.ts"), src)
	out := filepath.Join(project, "build")
	if code := cli.Run([]string{"build", project, "-o", out, "-m", "example.com/ts2go/objlitmethod"}); code != 0 {
		t.Fatalf("build failed with code %d", code)
	}
	goOut, goErr, code := runCommand(t, filepath.Join(out, "app"))
	if code != 0 {
		t.Fatalf("generated binary exited %d\nstderr:\n%s", code, goErr)
	}
	if got := string(goOut); got != "title\n" {
		t.Fatalf("stdout mismatch: got %q, want %q", got, "title\n")
	}
	// The shorthand must reach the backend as a function-valued property, not
	// as a method declaration and not as an empty placeholder.
	var source strings.Builder
	found := 0
	err := filepath.WalkDir(out, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		found++
		source.Write(data)
		return nil
	})
	if err != nil || found == 0 {
		t.Fatalf("no generated Go sources under %s: %v", out, err)
	}
	for _, want := range []string{`tsgo.Key("render"), tsgo.Func(`, `tsgo.Key("blank"), tsgo.Func(`} {
		if !strings.Contains(source.String(), want) {
			t.Fatalf("generated Go is missing %s", want)
		}
	}
}

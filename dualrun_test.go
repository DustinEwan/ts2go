package ts2go_test

// Dual-run harness (Phase B of the migration-enabler plan): every example is
// compiled and run under BOTH lowering profiles (ProfileLegacy = production,
// ProfileStatic = candidate) from the same frontend snapshot, and the
// stdout/stderr/exit of the two runs must agree with each other and with the
// pinned Node oracle. This is the regression gate that lets later D slices
// make ProfileStatic diverge behavior-preservingly: any semantic drift between
// profiles fails here before contract.md changes are ever considered.
//
// The harness bypasses the build cache on purpose (direct tsapi snapshot), so
// dual-run builds cannot pollute the production cache.

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/frontend/tsapi"
	"github.com/DustinEwan/ts2go/internal/frontend/validate"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/mir"
	"github.com/DustinEwan/ts2go/internal/testutil/golden"
	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
)

// dualRunExamples covers every example program; throws is handled specially
// (exit 1 + TypeError-line normalization), matching TestThrownProgramMatches
// NodeExitAndStderr.
var dualRunExamples = []string{
	"utilities", "ops", "microtasks", "generics", "switch", "promises",
	"modules", "apis", "async", "try_catch", "for_of", "type_erasure",
	"string_methods", "array_methods", "throws",
}

type dualRunResult struct {
	profile mir.Profile
	outDir  string
	stdout  string
	stderr  string
	exit    int
}

func TestDualRunProfiles(t *testing.T) {
	nodeoracle.RequirePinned(t)
	if testing.Short() {
		t.Skip("dual-run harness requires tsapi + go build")
	}

	client, err := tsapi.New()
	if err != nil {
		t.Skipf("tsapi unavailable: %v", err)
	}

	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range dualRunExamples {
		t.Run(name, func(t *testing.T) {
			exampleDir := filepath.Join("examples", name)

			cfg, err := config.Load(exampleDir)
			if err != nil {
				t.Fatalf("load config: %v", err)
			}
			cfg.Module = "example.com/ts2go/" + name
			inputs, err := config.DiscoverInputs(cfg)
			if err != nil {
				t.Fatalf("discover inputs: %v", err)
			}
			if err := config.ResolvePackageAliases(&cfg, &inputs); err != nil {
				t.Fatalf("resolve aliases: %v", err)
			}

			// One frontend snapshot shared by both profiles: the dual run must
			// differ only in lowering/emission, never in parsing/validation.
			snap, err := client.Snapshot(context.Background(), inputs, cfg.CompilerOptions)
			if err != nil {
				t.Fatalf("snapshot: %v", err)
			}
			entry := config.EntryPath(cfg, inputs)
			result := validate.Validate(snap, entry, config.ModuleAliasNames(cfg)...)
			if result.Diagnostics.HasErrors() {
				t.Fatalf("validation errors: %v", result.Diagnostics)
			}
			program := hir.Build(snap, entry)

			legacy := compileRunProfile(t, name, program, repoRoot, mir.ProfileLegacy)
			static := compileRunProfile(t, name, program, repoRoot, mir.ProfileStatic)

			// Profile-vs-profile differential: exit and stderr must agree exactly.
			// stdout must agree exactly, except for the goroutine-async example
			// where ProfileStatic intentionally produces a different (but valid)
			// interleaving — see asyncInterleaveReorderable and docs/divergences.md.
			if legacy.exit != static.exit {
				t.Errorf("exit mismatch legacy=%d static=%d\nlegacy stderr:\n%s\nstatic stderr:\n%s",
					legacy.exit, static.exit, legacy.stderr, static.stderr)
			}
			if asyncReorders(name) {
				compareAsyncStaticToLegacy(t, legacy, static)
			} else if legacy.stdout != static.stdout {
				t.Errorf("stdout mismatch between profiles\nlegacy:\n%s\nstatic:\n%s", legacy.stdout, static.stdout)
			}
			if legacy.stderr != static.stderr {
				t.Errorf("stderr mismatch between profiles\nlegacy:\n%s\nstatic:\n%s", legacy.stderr, static.stderr)
			}

			// Both profiles against the pinned Node oracle. ProfileLegacy must match
			// exactly; the goroutine-async ProfileStatic run is compared by partial
			// order (same multiset, same sequential subsequence).
			oracle := nodeoracle.RunFile(t, filepath.Join(exampleDir, "run.js"))
			compareRunToOracle(t, name, "legacy", legacy, oracle)
			if asyncReorders(name) {
				compareAsyncStaticToOracle(t, name, static, oracle)
			} else {
				compareRunToOracle(t, name, "static", static, oracle)
			}

			// The legacy profile must also match the committed golden output
			// (the static profile is gated by the oracle differential above;
			// golden files are only refreshed for the production profile).
			if goldenPath := filepath.Join("testdata", "cases", name, "run.txt"); fileExists(goldenPath) {
				want := golden.Want(t, goldenPath)
				golden.Compare(t, "golden output (legacy)", want, legacy.stdout)
			}
		})
	}
}

func compileRunProfile(t *testing.T, name string, program *hir.Program, repoRoot string, profile mir.Profile) dualRunResult {
	t.Helper()
	outDir := filepath.Join(t.TempDir(), profile.String())

	lowered := lower.LowerWithOptions(program, lower.LowerOptions{Profile: profile})
	generated, _, err := golang.EmitWithMap(lowered)
	if err != nil {
		t.Fatalf("emit %s: %v", profile, err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "main.go"), generated, 0o644); err != nil {
		t.Fatal(err)
	}
	mod := "module example.com/ts2go/" + name + "\n\ngo 1.26\n\nrequire github.com/DustinEwan/ts2go v0.0.0\n\nreplace github.com/DustinEwan/ts2go => " + filepath.ToSlash(repoRoot) + "\n"
	if err := os.WriteFile(filepath.Join(outDir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}

	res := dualRunResult{profile: profile, outDir: outDir}
	binary := filepath.Join(outDir, "app")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = outDir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", profile, err, out)
	}

	cmd := exec.Command(binary)
	var gotOut, gotErr bytes.Buffer
	cmd.Stdout = &gotOut
	cmd.Stderr = &gotErr
	runErr := cmd.Run()
	res.stdout = gotOut.String()
	res.stderr = gotErr.String()
	if runErr != nil {
		if ee, ok := runErr.(*exec.ExitError); ok {
			res.exit = ee.ExitCode()
		} else {
			t.Fatalf("run %s binary: %v", profile, runErr)
		}
	}
	return res
}

func compareRunToOracle(t *testing.T, name, profile string, got dualRunResult, oracle nodeoracle.Result) {
	t.Helper()
	label := name + " [" + profile + "]"
	if got.exit != oracle.ExitCode {
		t.Errorf("%s: exit mismatch go=%d node=%d\nstderr:\n%s", label, got.exit, oracle.ExitCode, got.stderr)
	}
	if got.stdout != string(oracle.Stdout) {
		t.Errorf("%s: stdout mismatch vs node\ngo:\n%s\nnode:\n%s", label, got.stdout, oracle.Stdout)
	}
	if name == "throws" {
		// Throwing programs carry environment-specific stack frames; only the
		// TypeError line is contract (matches the dedicated throws test).
		if errorLine([]byte(got.stderr)) != errorLine(oracle.Stderr) {
			t.Errorf("%s: TypeError line mismatch\ngo: %q\nnode: %q", label, errorLine([]byte(got.stderr)), errorLine(oracle.Stderr))
		}
		return
	}
	if got.stderr != string(oracle.Stderr) {
		t.Errorf("%s: stderr mismatch vs node\ngo:\n%s\nnode:\n%s", label, got.stderr, oracle.Stderr)
	}
}

// asyncReorders reports whether the example's ProfileStatic run is allowed to
// produce a different-but-valid interleaving of its stdout lines. The
// goroutine-async profile compiles async functions to goroutines, so the exact
// interleaving of concurrent fire-and-forget work and microtask reactions is
// not pinned (that code is racy by spec). Sequential / awaited code still
// produces identical logical order. See docs/divergences.md.
func asyncReorders(name string) bool {
	return name == "async"
}

// asyncInterleaveReorderable lists the async example's stdout lines whose
// positions are not pinned: they are emitted by fire-and-forget work
// (counter.tick(), fail()) or by a queueMicrotask reaction, which the
// goroutine-async profile may interleave differently from Node. Everything not
// listed is sequential and must keep its relative order.
var asyncInterleaveReorderable = map[string]bool{
	"micro":        true,
	"method:start": true,
	"method:end":   true,
	"method:2":     true,
	"fail:start":   true,
}

func linesOf(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// compareAsyncStaticToLegacy checks the goroutine-async ProfileStatic stdout is
// a valid interleaving of the deterministic ProfileLegacy stdout: the same
// multiset of lines, with the sequential (non-reorderable) lines in the same
// relative order. Exit and stderr are still compared exactly by the caller.
func compareAsyncStaticToLegacy(t *testing.T, legacy, static dualRunResult) {
	t.Helper()
	legLines := linesOf(legacy.stdout)
	staLines := linesOf(static.stdout)
	legCounts := map[string]int{}
	staCounts := map[string]int{}
	for _, l := range legLines {
		legCounts[l]++
	}
	for _, l := range staLines {
		staCounts[l]++
	}
	for l, n := range legCounts {
		if staCounts[l] != n {
			t.Errorf("async [static vs legacy]: line %q count legacy=%d static=%d", l, n, staCounts[l])
		}
	}
	for l, n := range staCounts {
		if _, ok := legCounts[l]; !ok {
			t.Errorf("async [static vs legacy]: unexpected line %q (count %d) not in legacy", l, n)
		}
	}
	var legSeq, staSeq []string
	for _, l := range legLines {
		if !asyncInterleaveReorderable[l] {
			legSeq = append(legSeq, l)
		}
	}
	for _, l := range staLines {
		if !asyncInterleaveReorderable[l] {
			staSeq = append(staSeq, l)
		}
	}
	if !reflect.DeepEqual(legSeq, staSeq) {
		t.Errorf("async [static vs legacy]: sequential order diverges\nlegacy sequential:\n%s\nstatic sequential:\n%s",
			strings.Join(legSeq, "\n"), strings.Join(staSeq, "\n"))
	}
}

// compareAsyncStaticToOracle is the Node-oracle analogue of
// compareAsyncStaticToLegacy: the goroutine-async ProfileStatic stdout must be
// a valid interleaving of the deterministic Node output (same multiset, same
// relative order of sequential lines).
func compareAsyncStaticToOracle(t *testing.T, name string, static dualRunResult, oracle nodeoracle.Result) {
	t.Helper()
	label := name + " [static vs node, partial order]"
	if static.exit != oracle.ExitCode {
		t.Errorf("%s: exit mismatch go=%d node=%d\nstderr:\n%s", label, static.exit, oracle.ExitCode, static.stderr)
	}
	if errorLine([]byte(static.stderr)) != errorLine(oracle.Stderr) {
		t.Errorf("%s: TypeError line mismatch\ngo: %q\nnode: %q", label, errorLine([]byte(static.stderr)), errorLine(oracle.Stderr))
	}
	oracleLines := linesOf(string(oracle.Stdout))
	staLines := linesOf(static.stdout)
	oracleCounts := map[string]int{}
	staCounts := map[string]int{}
	for _, l := range oracleLines {
		oracleCounts[l]++
	}
	for _, l := range staLines {
		staCounts[l]++
	}
	for l, n := range oracleCounts {
		if staCounts[l] != n {
			t.Errorf("%s: line %q count node=%d go=%d", label, l, n, staCounts[l])
		}
	}
	for l, n := range staCounts {
		if _, ok := oracleCounts[l]; !ok {
			t.Errorf("%s: unexpected line %q (count %d) not in node output", label, l, n)
		}
	}
	var oracleSeq, staSeq []string
	for _, l := range oracleLines {
		if !asyncInterleaveReorderable[l] {
			oracleSeq = append(oracleSeq, l)
		}
	}
	for _, l := range staLines {
		if !asyncInterleaveReorderable[l] {
			staSeq = append(staSeq, l)
		}
	}
	if !reflect.DeepEqual(oracleSeq, staSeq) {
		t.Errorf("%s: sequential order diverges\nnode sequential:\n%s\ngo sequential:\n%s", label,
			strings.Join(oracleSeq, "\n"), strings.Join(staSeq, "\n"))
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

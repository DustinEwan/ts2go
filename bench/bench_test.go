package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dusti/ts2go/bench/internal/fixtures"
	"github.com/dusti/ts2go/bench/internal/gohot"
	"github.com/dusti/ts2go/bench/internal/sidecar"
	"github.com/dusti/ts2go/internal/cli"
	"github.com/dusti/ts2go/internal/testutil/node"
)

type builtProgram struct {
	Case      Case
	Binary    string
	HotBinary string
	BuildNs   int64
}

type runResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
}

type Measurement struct {
	Case          string    `json:"case"`
	Engine        string    `json:"engine"`
	Mode          string    `json:"mode"`
	Iterations    int       `json:"iterations,omitempty"`
	SamplesNs     []float64 `json:"samplesNs"`
	MedianNs      float64   `json:"medianNs"`
	P10Ns         float64   `json:"p10Ns"`
	P90Ns         float64   `json:"p90Ns"`
	ScriptNs      float64   `json:"scriptNs,omitempty"`
	SteadyNsPerIt float64   `json:"steadyNsPerIteration,omitempty"`
	CacheFiles    int       `json:"cacheFiles,omitempty"`
	BuildNs       int64     `json:"buildNs,omitempty"`
}

type ParityRecord struct {
	Case      string `json:"case"`
	OK        bool   `json:"ok"`
	Detail    string `json:"detail,omitempty"`
	GoLines   int    `json:"goLines"`
	NodeLines int    `json:"nodeLines"`
}

type Report struct {
	NodeVersion  string         `json:"nodeVersion"`
	PinnedNode   string         `json:"pinnedNode"`
	GoVersion    string         `json:"goVersion"`
	JitiVersion  string         `json:"jitiVersion"`
	Iterations   int            `json:"iterations"`
	Samples      int            `json:"samples"`
	Measurements []Measurement  `json:"measurements"`
	Parity       []ParityRecord `json:"parity"`
	GeneratedAt  string         `json:"generatedAt"`
}

var (
	benchRoot     string
	workDir       string
	nodeVersion   string
	jitiVersion   string
	iterations    int
	sampleCount   int
	allCases      []Case
	built         map[string]builtProgram
	measureMu     sync.Mutex
	measurements  []Measurement
	parityRecords []ParityRecord
)

func TestMain(m *testing.M) {
	benchRoot = repoRoot()
	workDir = filepath.Join(benchRoot, "bench", "work")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	iterations = envInt("TS2GO_BENCH_ITERATIONS", 500)
	sampleCount = envInt("TS2GO_BENCH_SAMPLES", 5)
	checkNodeVersion()
	readJitiVersion()

	specs := make([]fixtures.Spec, 0, len(scaledNames)*2)
	for _, name := range scaledNames {
		specs = append(specs, fixtures.Spec{Name: name, Iterations: 1}, fixtures.Spec{Name: name, Iterations: iterations})
	}
	materialized, err := fixtures.Materialize(workDir, specs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "materialize fixtures:", err)
		os.Exit(1)
	}

	allCases = exampleCases(benchRoot)
	for _, m := range materialized {
		allCases = append(allCases, Case{
			Name:       scaledCaseName(m.Name, m.Iterations),
			SourceDir:  m.Dir,
			Entry:      m.Entry,
			Module:     "bench/" + m.Name,
			Iterations: m.Iterations,
		})
	}

	built = make(map[string]builtProgram, len(allCases))
	if err := buildAll(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	code := m.Run()
	writeReport()
	os.Exit(code)
}

func envInt(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func checkNodeVersion() {
	want := node.Pinned()
	cmd := exec.Command(node.Command(), "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "node --version: %v: %s\n", err, out)
		os.Exit(1)
	}
	got := strings.TrimSpace(string(out))
	if got != want && os.Getenv("TS2GO_BENCH_ALLOW_NODE_MISMATCH") == "" {
		fmt.Fprintf(os.Stderr, "benchmark requires pinned Node %s, found %s (set TS2GO_BENCH_ALLOW_NODE_MISMATCH=1 to override)\n", want, got)
		os.Exit(1)
	}
	nodeVersion = got
}

func readJitiVersion() {
	data, err := os.ReadFile(filepath.Join(benchRoot, "bench", "nodebench", "vendor", "jiti", "package.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	jitiVersion = pkg.Version
}

func buildAll() error {
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer devNull.Close()
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = devNull, devNull
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()

	for _, c := range allCases {
		out := filepath.Join(workDir, "build", c.Name)
		if err := os.RemoveAll(out); err != nil {
			return fmt.Errorf("clean build dir for %s: %w", c.Name, err)
		}
		start := time.Now()
		code := cli.Run([]string{"build", c.SourceDir, "-o", out, "-m", c.Module})
		elapsed := time.Since(start)
		if code != 0 {
			return fmt.Errorf("build %s failed with code %d", c.Name, code)
		}
		hotBinary, err := gohot.Build(benchRoot, workDir, gohot.Spec{Name: c.Name, GeneratedDir: out})
		if err != nil {
			return err
		}
		built[c.Name] = builtProgram{
			Case:      c,
			Binary:    filepath.Join(out, "app"),
			HotBinary: hotBinary,
			BuildNs:   elapsed.Nanoseconds(),
		}
	}
	return nil
}

func startSidecar(t testing.TB, cacheName string) *sidecar.Sidecar {
	t.Helper()
	cacheDir := filepath.Join(workDir, "cache", cacheName)
	s, err := sidecar.Start(filepath.Join(benchRoot, "bench", "nodebench"), cacheDir)
	if err != nil {
		t.Fatalf("start node sidecar: %v", err)
	}
	return s
}

func runGo(binary string) runResult {
	start := time.Now()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(binary)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			stderr.WriteString(err.Error() + "\n")
			code = -1
		}
	}
	return runResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: code, Duration: time.Since(start)}
}

func errorLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "TypeError:") || strings.HasPrefix(line, "Error:") || strings.HasPrefix(line, "RangeError:") {
			return line
		}
	}
	return ""
}

func TestParity(t *testing.T) {
	s := startSidecar(t, "parity")
	defer s.Close()

	for _, c := range allCases {
		t.Run(c.Name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			nodeResult, err := s.Run(ctx, c.Entry)
			goResult := runGo(built[c.Name].Binary)
			if err != nil && !c.ExpectError {
				t.Fatalf("node run failed: %v", err)
			}
			if goResult.Stdout != nodeResult.Stdout {
				t.Fatalf("stdout mismatch\ngo:\n%s\nnode:\n%s", goResult.Stdout, nodeResult.Stdout)
			}
			if c.ExpectError {
				if goResult.ExitCode != 1 || nodeResult.ExitCode != 1 {
					t.Fatalf("exit codes: go=%d node=%d", goResult.ExitCode, nodeResult.ExitCode)
				}
				if got, want := errorLine(goResult.Stderr), errorLine(nodeResult.Stderr); got != want {
					t.Fatalf("error line mismatch\ngo: %q\nnode: %q", got, want)
				}
			} else {
				if goResult.ExitCode != 0 || nodeResult.ExitCode != 0 {
					t.Fatalf("exit codes: go=%d node=%d", goResult.ExitCode, nodeResult.ExitCode)
				}
				if goResult.Stderr != nodeResult.Stderr {
					t.Fatalf("stderr mismatch\ngo:\n%s\nnode:\n%s", goResult.Stderr, nodeResult.Stderr)
				}
			}
			if c.GoldenChecked && goResult.Stdout != c.StdoutGolden {
				t.Fatalf("golden stdout mismatch\nwant:\n%s\ngot:\n%s", c.StdoutGolden, goResult.Stdout)
			}
			if c.StderrGolden != "" && goResult.Stderr != c.StderrGolden {
				t.Fatalf("golden stderr mismatch\nwant:\n%s\ngot:\n%s", c.StderrGolden, goResult.Stderr)
			}
			recordParity(ParityRecord{
				Case:      c.Name,
				OK:        true,
				GoLines:   len(strings.Split(strings.TrimRight(goResult.Stdout, "\n"), "\n")),
				NodeLines: len(strings.Split(strings.TrimRight(nodeResult.Stdout, "\n"), "\n")),
			})

			hot, err := sidecar.StartBinary(built[c.Name].HotBinary)
			if err != nil {
				t.Fatalf("start hot go runner: %v", err)
			}
			defer hot.Close()
			hotResult, err := hot.Run(ctx, c.Entry)
			if err != nil && !c.ExpectError {
				t.Fatalf("hot go run failed: %v", err)
			}
			if hotResult.Stdout != nodeResult.Stdout {
				t.Fatalf("hot stdout mismatch\ngo:\n%s\nnode:\n%s", hotResult.Stdout, nodeResult.Stdout)
			}
			if c.ExpectError {
				if hotResult.ExitCode != 1 || nodeResult.ExitCode != 1 {
					t.Fatalf("hot exit codes: go=%d node=%d", hotResult.ExitCode, nodeResult.ExitCode)
				}
				if got, want := errorLine(hotResult.Stderr), errorLine(nodeResult.Stderr); got != want {
					t.Fatalf("hot error line mismatch\ngo: %q\nnode: %q", got, want)
				}
			} else {
				if hotResult.ExitCode != 0 || nodeResult.ExitCode != 0 {
					t.Fatalf("hot exit codes: go=%d node=%d", hotResult.ExitCode, nodeResult.ExitCode)
				}
				if hotResult.Stderr != nodeResult.Stderr {
					t.Fatalf("hot stderr mismatch\ngo:\n%s\nnode:\n%s", hotResult.Stderr, nodeResult.Stderr)
				}
			}
			recordParity(ParityRecord{
				Case:      "hot/" + c.Name,
				OK:        true,
				GoLines:   len(strings.Split(strings.TrimRight(hotResult.Stdout, "\n"), "\n")),
				NodeLines: len(strings.Split(strings.TrimRight(nodeResult.Stdout, "\n"), "\n")),
			})
		})
	}
}

func recordParity(record ParityRecord) {
	measureMu.Lock()
	defer measureMu.Unlock()
	parityRecords = append(parityRecords, record)
}

func recordMeasurement(measurement Measurement) {
	measureMu.Lock()
	defer measureMu.Unlock()
	measurements = append(measurements, measurement)
}

func cacheFileCount(dir string) int {
	count := 0
	_ = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			count++
		}
		return nil
	})
	return count
}

func summarize(samples []float64) (median, p10, p90 float64) {
	if len(samples) == 0 {
		return 0, 0, 0
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)
	pick := func(q float64) float64 {
		index := int(math.Ceil(q*float64(len(sorted)))) - 1
		if index < 0 {
			index = 0
		}
		if index >= len(sorted) {
			index = len(sorted) - 1
		}
		return sorted[index]
	}
	return pick(0.5), pick(0.1), pick(0.9)
}

func reportMetric(b *testing.B, m Measurement) {
	b.ReportMetric(m.MedianNs, "ns/op")
	if m.ScriptNs > 0 {
		b.ReportMetric(m.ScriptNs, "script-ns/op")
	}
	if m.SteadyNsPerIt > 0 {
		b.ReportMetric(m.SteadyNsPerIt, "steady-ns/iter")
	}
	recordMeasurement(m)
}

func collectSamples(n int, fn func(int) (float64, float64, error)) ([]float64, float64, error) {
	samples := make([]float64, 0, n)
	var scriptTotal float64
	for i := 0; i < n; i++ {
		elapsed, script, err := fn(i)
		if err != nil {
			return samples, scriptTotal, err
		}
		samples = append(samples, elapsed)
		scriptTotal += script
	}
	return samples, scriptTotal, nil
}

func BenchmarkColdNode(b *testing.B) {
	for _, c := range allCases {
		b.Run(c.Name, func(b *testing.B) {
			cacheBase := filepath.Join("cold-node", c.Name)
			var lastCacheFiles int
			samples, scriptTotal, err := collectSamples(b.N, func(i int) (float64, float64, error) {
				cacheDir := filepath.Join(cacheBase, strconv.Itoa(i))
				if err := os.RemoveAll(filepath.Join(workDir, "cache", cacheDir)); err != nil {
					return 0, 0, err
				}
				start := time.Now()
				s, err := sidecar.Start(filepath.Join(benchRoot, "bench", "nodebench"), filepath.Join(workDir, "cache", cacheDir))
				if err != nil {
					return 0, 0, err
				}
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				result, err := s.Run(ctx, c.Entry)
				cancel()
				closeErr := s.Close()
				lastCacheFiles = cacheFileCount(filepath.Join(workDir, "cache", cacheDir))
				elapsed := float64(time.Since(start).Nanoseconds())
				if err != nil && !c.ExpectError {
					return elapsed, 0, err
				}
				if closeErr != nil {
					return elapsed, 0, closeErr
				}
				return elapsed, result.ImportMs * 1e6, nil
			})
			if err != nil {
				b.Fatal(err)
			}
			median, p10, p90 := summarize(samples)
			reportMetric(b, Measurement{
				Case: c.Name, Engine: "node", Mode: "cold", Iterations: c.Iterations,
				SamplesNs: samples, MedianNs: median, P10Ns: p10, P90Ns: p90,
				ScriptNs: scriptTotal / float64(len(samples)), BuildNs: built[c.Name].BuildNs,
				CacheFiles: lastCacheFiles,
			})
		})
	}
}

func BenchmarkColdGo(b *testing.B) {
	for _, c := range allCases {
		b.Run(c.Name, func(b *testing.B) {
			samples, _, err := collectSamples(b.N, func(int) (float64, float64, error) {
				result := runGo(built[c.Name].Binary)
				if result.ExitCode != 0 && !c.ExpectError {
					return 0, 0, fmt.Errorf("exit %d: %s", result.ExitCode, result.Stderr)
				}
				return float64(result.Duration.Nanoseconds()), 0, nil
			})
			if err != nil {
				b.Fatal(err)
			}
			median, p10, p90 := summarize(samples)
			reportMetric(b, Measurement{
				Case: c.Name, Engine: "go", Mode: "cold", Iterations: c.Iterations,
				SamplesNs: samples, MedianNs: median, P10Ns: p10, P90Ns: p90,
				BuildNs: built[c.Name].BuildNs,
			})
		})
	}
}

func BenchmarkWarmNode(b *testing.B) {
	for _, c := range allCases {
		if c.Iterations > 0 {
			continue
		}
		b.Run(c.Name, func(b *testing.B) {
			s := startSidecar(b, filepath.Join("warm-node", c.Name))
			defer s.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if _, err := s.Run(ctx, c.Entry); err != nil && !c.ExpectError {
				b.Fatalf("warmup: %v", err)
			}
			samples, scriptTotal, err := collectSamples(b.N, func(int) (float64, float64, error) {
				start := time.Now()
				result, err := s.Run(ctx, c.Entry)
				elapsed := float64(time.Since(start).Nanoseconds())
				if err != nil && !c.ExpectError {
					return elapsed, 0, err
				}
				return elapsed, result.ImportMs * 1e6, nil
			})
			if err != nil {
				b.Fatal(err)
			}
			median, p10, p90 := summarize(samples)
			reportMetric(b, Measurement{
				Case: c.Name, Engine: "node", Mode: "warm", Iterations: c.Iterations,
				SamplesNs: samples, MedianNs: median, P10Ns: p10, P90Ns: p90,
				ScriptNs:   scriptTotal / float64(len(samples)),
				CacheFiles: cacheFileCount(filepath.Join(workDir, "cache", "warm-node", c.Name)),
			})
		})
	}
}

func BenchmarkWarmGo(b *testing.B) {
	for _, c := range allCases {
		if c.Iterations > 0 {
			continue
		}
		b.Run(c.Name, func(b *testing.B) {
			runGo(built[c.Name].Binary) // warm the page cache
			samples, _, err := collectSamples(b.N, func(int) (float64, float64, error) {
				result := runGo(built[c.Name].Binary)
				if result.ExitCode != 0 && !c.ExpectError {
					return 0, 0, fmt.Errorf("exit %d: %s", result.ExitCode, result.Stderr)
				}
				return float64(result.Duration.Nanoseconds()), 0, nil
			})
			if err != nil {
				b.Fatal(err)
			}
			median, p10, p90 := summarize(samples)
			reportMetric(b, Measurement{
				Case: c.Name, Engine: "go", Mode: "warm", Iterations: c.Iterations,
				SamplesNs: samples, MedianNs: median, P10Ns: p10, P90Ns: p90,
			})
		})
	}
}

func scaledByName(name string, count int) (Case, bool) {
	key := scaledCaseName(name, count)
	c, ok := built[key]
	return c.Case, ok
}

func BenchmarkWarmScaledNode(b *testing.B) {
	for _, name := range scaledNames {
		b.Run(name, func(b *testing.B) {
			one, ok1 := scaledByName(name, 1)
			many, okN := scaledByName(name, iterations)
			if !ok1 || !okN {
				b.Fatalf("missing scaled fixtures for %s", name)
			}
			s := startSidecar(b, filepath.Join("warm-scaled-node", name))
			defer s.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			for _, entry := range []string{one.Entry, many.Entry} {
				if _, err := s.Run(ctx, entry); err != nil {
					b.Fatalf("warmup %s: %v", entry, err)
				}
			}
			measure := func(c Case) float64 {
				samples, _, err := collectSamples(b.N, func(int) (float64, float64, error) {
					start := time.Now()
					_, err := s.Run(ctx, c.Entry)
					return float64(time.Since(start).Nanoseconds()), 0, err
				})
				if err != nil {
					b.Fatal(err)
				}
				median, _, _ := summarize(samples)
				return median
			}
			base := measure(one)
			full := measure(many)
			steady := (full - base) / float64(iterations-1)
			reportMetric(b, Measurement{
				Case: name, Engine: "node", Mode: "warm-scaled", Iterations: iterations,
				MedianNs: full, SteadyNsPerIt: steady, SamplesNs: []float64{base, full},
				CacheFiles: cacheFileCount(filepath.Join(workDir, "cache", "warm-scaled-node", name)),
			})
		})
	}
}

func BenchmarkWarmScaledGo(b *testing.B) {
	for _, name := range scaledNames {
		b.Run(name, func(b *testing.B) {
			one, ok1 := scaledByName(name, 1)
			many, okN := scaledByName(name, iterations)
			if !ok1 || !okN {
				b.Fatalf("missing scaled fixtures for %s", name)
			}
			measure := func(c Case) float64 {
				samples, _, err := collectSamples(b.N, func(int) (float64, float64, error) {
					result := runGo(built[c.Name].Binary)
					if result.ExitCode != 0 {
						return 0, 0, fmt.Errorf("exit %d: %s", result.ExitCode, result.Stderr)
					}
					return float64(result.Duration.Nanoseconds()), 0, nil
				})
				if err != nil {
					b.Fatal(err)
				}
				median, _, _ := summarize(samples)
				return median
			}
			base := measure(one)
			full := measure(many)
			steady := (full - base) / float64(iterations-1)
			reportMetric(b, Measurement{
				Case: name, Engine: "go", Mode: "warm-scaled", Iterations: iterations,
				MedianNs: full, SteadyNsPerIt: steady, SamplesNs: []float64{base, full},
			})
		})
	}
}

func BenchmarkHotGo(b *testing.B) {
	for _, c := range allCases {
		if c.Iterations > 0 {
			continue
		}
		b.Run(c.Name, func(b *testing.B) {
			s, err := sidecar.StartBinary(built[c.Name].HotBinary)
			if err != nil {
				b.Fatalf("start hot go runner: %v", err)
			}
			defer s.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if _, err := s.Run(ctx, c.Entry); err != nil && !c.ExpectError {
				b.Fatalf("warmup: %v", err)
			}
			samples, scriptTotal, err := collectSamples(b.N, func(int) (float64, float64, error) {
				start := time.Now()
				result, err := s.Run(ctx, c.Entry)
				elapsed := float64(time.Since(start).Nanoseconds())
				if err != nil && !c.ExpectError {
					return elapsed, 0, err
				}
				return elapsed, result.ImportMs * 1e6, nil
			})
			if err != nil {
				b.Fatal(err)
			}
			median, p10, p90 := summarize(samples)
			reportMetric(b, Measurement{
				Case: c.Name, Engine: "go", Mode: "hot", Iterations: c.Iterations,
				SamplesNs: samples, MedianNs: median, P10Ns: p10, P90Ns: p90,
				ScriptNs: scriptTotal / float64(len(samples)), BuildNs: built[c.Name].BuildNs,
			})
		})
	}
}

func BenchmarkHotGoScaled(b *testing.B) {
	for _, name := range scaledNames {
		b.Run(name, func(b *testing.B) {
			oneCase, ok1 := scaledByName(name, 1)
			manyCase, okN := scaledByName(name, iterations)
			if !ok1 || !okN {
				b.Fatalf("missing scaled fixtures for %s", name)
			}
			one, err := sidecar.StartBinary(built[oneCase.Name].HotBinary)
			if err != nil {
				b.Fatalf("start n=1 runner: %v", err)
			}
			defer one.Close()
			many, err := sidecar.StartBinary(built[manyCase.Name].HotBinary)
			if err != nil {
				b.Fatalf("start n=N runner: %v", err)
			}
			defer many.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			if _, err := one.Run(ctx, oneCase.Entry); err != nil {
				b.Fatalf("warmup n=1: %v", err)
			}
			if _, err := many.Run(ctx, manyCase.Entry); err != nil {
				b.Fatalf("warmup n=N: %v", err)
			}
			measure := func(s *sidecar.Sidecar, c Case) float64 {
				samples, _, err := collectSamples(b.N, func(int) (float64, float64, error) {
					start := time.Now()
					_, err := s.Run(ctx, c.Entry)
					return float64(time.Since(start).Nanoseconds()), 0, err
				})
				if err != nil {
					b.Fatal(err)
				}
				median, _, _ := summarize(samples)
				return median
			}
			base := measure(one, oneCase)
			full := measure(many, manyCase)
			steady := (full - base) / float64(iterations-1)
			reportMetric(b, Measurement{
				Case: name, Engine: "go", Mode: "hot-scaled", Iterations: iterations,
				MedianNs: full, SteadyNsPerIt: steady, SamplesNs: []float64{base, full},
			})
		})
	}
}

func writeReport() {
	reportPath := filepath.Join(workDir, "report.json")
	// A parity-only or test-only invocation should not discard the last full
	// benchmark report. Preserve sections that this invocation did not produce.
	if len(measurements) == 0 || len(parityRecords) == 0 {
		if data, err := os.ReadFile(reportPath); err == nil {
			var previous Report
			if json.Unmarshal(data, &previous) == nil && previous.Iterations == iterations {
				if len(measurements) == 0 {
					measurements = append(measurements, previous.Measurements...)
				}
				if len(parityRecords) == 0 {
					parityRecords = append(parityRecords, previous.Parity...)
				}
			}
		}
	}
	report := Report{
		NodeVersion:  nodeVersion,
		PinnedNode:   node.Pinned(),
		GoVersion:    runtime.Version(),
		JitiVersion:  jitiVersion,
		Iterations:   iterations,
		Samples:      sampleCount,
		Measurements: append([]Measurement(nil), measurements...),
		Parity:       append([]ParityRecord(nil), parityRecords...),
		GeneratedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal report:", err)
		return
	}
	data = append(data, '\n')
	if err := os.WriteFile(reportPath, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write report:", err)
		return
	}
	if err := os.WriteFile(filepath.Join(benchRoot, "bench", "RESULTS.md"), []byte(renderReport(report)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write RESULTS.md:", err)
	}
}

func renderReport(report Report) string {
	var b strings.Builder
	b.WriteString("# Benchmark results\n\n")
	fmt.Fprintf(&b, "- Generated: %s\n", report.GeneratedAt)
	fmt.Fprintf(&b, "- Node: %s (pinned %s)\n", report.NodeVersion, report.PinnedNode)
	fmt.Fprintf(&b, "- Go: %s\n", report.GoVersion)
	fmt.Fprintf(&b, "- jiti: %s (vendored from microPi)\n", report.JitiVersion)
	fmt.Fprintf(&b, "- Scaled iterations: %d\n", report.Iterations)
	b.WriteString("- Cache behavior: cold Node uses a fresh jiti cache directory per sample; warm Node reuses a shared directory. `Cache files` is the number of files left in that directory.\n\n")
	b.WriteString("## Parity\n\n")
	if len(report.Parity) == 0 {
		b.WriteString("No parity results recorded; run `make bench-parity`.\n\n")
	} else {
		b.WriteString("| Case | OK | Lines |\n| --- | --- | --- |\n")
		for _, p := range report.Parity {
			fmt.Fprintf(&b, "| %s | %t | %d |\n", p.Case, p.OK, p.NodeLines)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Measurements\n\n")
	b.WriteString("| Case | Engine | Mode | Median ns/op | p10 | p90 | Script ns | Steady ns/iter | Cache files |\n")
	b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range report.Measurements {
		fmt.Fprintf(&b, "| %s | %s | %s | %.0f | %.0f | %.0f | %.0f | %.0f | %d |\n",
			m.Case, m.Engine, m.Mode, m.MedianNs, m.P10Ns, m.P90Ns, m.ScriptNs, m.SteadyNsPerIt, m.CacheFiles)
	}
	if len(report.Measurements) == 0 {
		b.WriteString("| (none) | | | | | | | | |\n")
	}
	return b.String()
}

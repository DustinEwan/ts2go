package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/diag"
	"github.com/DustinEwan/ts2go/internal/source"
)

func TestClassifyCoverage(t *testing.T) {
	t.Parallel()
	plain := classifyCoverage("plain", "plain", config.Config{}, nil, nil)
	if plain.Tier != "A" || plain.Rewritten {
		t.Fatalf("plain project = %+v, want tier A and unchanged source", plain)
	}

	host := classifyCoverage("host", "host", config.Config{}, []source.Input{
		{Path: "host/main.ts", Text: "declare function __ts2goHost_notify(message: string): void;"},
	}, nil)
	if host.Tier != "B" || !host.Rewritten {
		t.Fatalf("host project = %+v, want tier B rewritten", host)
	}

	var problems diag.Bag
	problems.Add("TSG1001", source.Span{File: "main.ts"}, "unsupported syntax")
	unsupported := classifyCoverage("bad", "bad", config.Config{}, nil, problems, true)
	if unsupported.Tier != "D" || !unsupported.Rewritten {
		t.Fatalf("diagnostic project = %+v, want tier D rewritten", unsupported)
	}
	if want := []string{"TSG1001"}; !reflect.DeepEqual(unsupported.Codes, want) {
		t.Fatalf("diagnostic codes = %v, want %v", unsupported.Codes, want)
	}
	if len(unsupported.Diagnostics) != 1 || unsupported.Diagnostics[0].Count != 1 ||
		unsupported.Diagnostics[0].Severity != "error" ||
		!reflect.DeepEqual(unsupported.Diagnostics[0].Files, []string{"main.ts"}) {
		t.Fatalf("diagnostics inventory = %+v", unsupported.Diagnostics)
	}
}

func TestParseCoverageArgs(t *testing.T) {
	t.Parallel()
	roots, opts, err := parseCoverageArgs([]string{"./examples", "./testdata/corpus", "--csv", "--parity", "--json", "--baseline", "baseline.json"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"./examples", "./testdata/corpus"}; !reflect.DeepEqual(roots, want) {
		t.Fatalf("roots = %v, want %v", roots, want)
	}
	if !opts.csv || !opts.parity || !opts.json || opts.baseline != "baseline.json" {
		t.Fatalf("options = %+v", opts)
	}
}

func TestCoverageSourceIdentityAndIssues(t *testing.T) {
	t.Parallel()
	inputs := []source.Input{{Path: "b.ts", Text: "const b = 2;\n"}, {Path: "a.ts", Text: "const a = 1;\n"}}
	identity := coverageSourceFromInputs(inputs)
	if len(identity.Files) != 2 || identity.Files[0].Path != "a.ts" {
		t.Fatalf("source files = %+v, want sorted paths", identity.Files)
	}
	if identity.Digest == "" || identity.Files[0].Digest == identity.Files[1].Digest {
		t.Fatalf("source identity = %+v", identity)
	}

	var bag diag.Bag
	bag.Add("TSG1001", source.Span{File: "a.ts"}, "first")
	bag.Add("TSG1001", source.Span{File: "b.ts"}, "second")
	bag.Add("TSG3002", source.Span{File: "a.ts"}, "third")
	projects := []coverageEntry{{Name: "p1"}, {Name: "p2"}}
	projects[0] = classifyCoverage("p1", "p1", config.Config{}, inputs, bag)
	projects[1] = classifyCoverage("p2", "p2", config.Config{}, nil, bag)
	issues := coverageIssues(projects)
	if len(issues) != 2 || issues[0].Code != "TSG1001" || issues[0].Count != 4 ||
		!reflect.DeepEqual(issues[0].Projects, []string{"p1", "p2"}) {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestWriteCoverageCSV(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	entry := coverageEntry{
		Name: "fixture", Path: "corpus/fixture", Hash: "abc",
		Source: coverageSource{Digest: "abc"}, Tier: "B", Rewritten: true,
		Parity: "pass", Errors: 1, Codes: []string{"TSG1001"},
		Diagnostics: []coverageDiagnostic{{
			Code: "TSG1001", Severity: "error", Count: 1, Files: []string{"main.ts"},
		}},
	}
	if err := writeCoverageCSV(&buf, coverageResult{Projects: []coverageEntry{entry}}); err != nil {
		t.Fatal(err)
	}
	want := "name,path,source_digest,tier,rewritten,parity,errors,warnings,codes,diagnostics\n" +
		"fixture,corpus/fixture,abc,B,true,pass,1,0,TSG1001,TSG1001:error:1:main.ts\n"
	if buf.String() != want {
		t.Fatalf("csv = %q, want %q", buf.String(), want)
	}
}

func TestCompareCoverageBaseline(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")
	data := []byte(`{"projects":[{"name":"a","tier":"A","hash":"abc","rewritten":false},{"name":"b","tier":"D","codes":["TSG1001"]}]}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	falseValue := false
	result := coverageResult{Projects: []coverageEntry{
		{Name: "a", Tier: "A", Hash: "abc", Rewritten: false},
		{Name: "b", Tier: "D", Codes: []string{"TSG1001"}},
	}}
	if drift, err := compareCoverageBaseline(result, path); err != nil || len(drift) != 0 {
		t.Fatalf("matching baseline drift = %v, err = %v", drift, err)
	}
	result.Projects[0].Tier = "D"
	if drift, err := compareCoverageBaseline(result, path); err != nil || len(drift) != 1 ||
		drift[0] != "a tier changed from A to D" {
		t.Fatalf("tier drift = %v, err = %v", drift, err)
	}
	result.Projects[0].Tier = "A"
	result.Projects[0].Hash = "def"
	if drift, err := compareCoverageBaseline(result, path); err != nil || len(drift) != 1 ||
		drift[0] != "a source hash changed from abc to def" {
		t.Fatalf("hash drift = %v, err = %v", drift, err)
	}
	result.Projects[0].Hash = "abc"
	result.Projects[0].Rewritten = true
	_ = falseValue
	if drift, err := compareCoverageBaseline(result, path); err != nil || len(drift) != 1 ||
		drift[0] != "a rewritten changed from false to true" {
		t.Fatalf("rewritten drift = %v, err = %v", drift, err)
	}
}

func TestMakeCoverageReportMultiRootSelection(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	root := t.TempDir()
	for _, name := range []string{"first/alpha", "second/beta"} {
		dir := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ts2go.json"), []byte(`{"entry":"main.ts","strict":true}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.ts"), []byte("export function run(): number { return 1; }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	result, err := makeCoverageReport([]string{first, second}, coverageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Projects) != 2 || result.Projects[0].Name != "alpha" || result.Projects[1].Name != "beta" {
		t.Fatalf("projects = %+v", result.Projects)
	}
	if result.Projects[0].Parity != "not-checked" || result.Projects[0].Source.Digest == "" {
		t.Fatalf("project metadata = %+v", result.Projects[0])
	}
	if _, err := makeCoverageReport([]string{first, first}, coverageOptions{}); err == nil ||
		!strings.Contains(err.Error(), "duplicate coverage project") {
		t.Fatalf("duplicate roots error = %v", err)
	}
}

func TestCorpusFixtureClassification(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	result, err := makeCoverageReport([]string{"../../testdata/corpus"}, coverageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]coverageEntry, len(result.Projects))
	for _, entry := range result.Projects {
		byName[entry.Name] = entry
	}
	wantTiers := map[string]string{
		"command-registry":         "B",
		"tool-registry":            "B",
		"event-bridge":             "B",
		"provider-registry":        "B",
		"custom-messages":          "B",
		"ui-widgets":               "B",
		"session-inventory":        "B",
		"mcp-helpers":              "B",
		"package-exports":          "A",
		"package-imports":          "A",
		"json-imports":             "A",
		"extensionless-specifiers": "A",
		"js-to-ts-specifiers":      "A",
		"unsupported-syntax":       "D",
	}
	for name, want := range wantTiers {
		entry, ok := byName[name]
		if !ok {
			t.Fatalf("corpus project %q missing", name)
		}
		if entry.Tier != want {
			t.Errorf("%s tier = %q, want %q (%s)", name, entry.Tier, want, entry.Reason)
		}
	}
	if len(result.Diagnostics) == 0 {
		t.Fatal("expected issue-sized diagnostics inventory")
	}
}

func TestCoverageParityCommandFixture(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	t.Setenv("TS2GO_COVERAGE_ALLOW_NODE_MISMATCH", "1")
	result, err := makeCoverageReport([]string{"../../testdata/corpus/command-registry"}, coverageOptions{parity: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Projects) != 1 {
		t.Fatalf("projects = %+v", result.Projects)
	}
	entry := result.Projects[0]
	if entry.Parity != "pass" {
		t.Fatalf("parity = %q (%s), want pass", entry.Parity, entry.ParityDetail)
	}
}

func TestModuleInteropCorpusClassification(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	result, err := makeCoverageReport([]string{"../../testdata/corpus"}, coverageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]coverageEntry, len(result.Projects))
	for _, entry := range result.Projects {
		byName[entry.Name] = entry
	}
	for _, name := range []string{"commonjs-interop", "module-formats", "json-evaluation-order"} {
		entry, ok := byName[name]
		if !ok {
			t.Fatalf("corpus project %q missing", name)
		}
		if entry.Tier != "B" || len(entry.Codes) != 0 || entry.Source.Digest == "" {
			t.Fatalf("%s = %+v, want clean tier B", name, entry)
		}
	}
	dynamic := byName["dynamic-module-forms"]
	if dynamic.Tier != "D" || !containsCode(dynamic.Codes, "TSG1004") {
		t.Fatalf("dynamic forms = %+v, want tier D with TSG1004", dynamic)
	}
	forms := 0
	for _, item := range dynamic.Diagnostics {
		if item.Code == "TSG1004" {
			forms += item.Count
		}
	}
	if forms < 5 {
		t.Fatalf("dynamic diagnostics = %+v, want at least five TSG1004 forms", dynamic.Diagnostics)
	}
}

func TestCJSRequireGraphCorpusFixtures(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	result, err := makeCoverageReport([]string{"../../testdata/corpus"}, coverageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]coverageEntry, len(result.Projects))
	for _, entry := range result.Projects {
		byName[entry.Name] = entry
	}
	// Literal top-level requires inside CJS packages become static graph
	// edges: the fixture compiles clean.
	graph, ok := byName["cjs-require-graph"]
	if !ok {
		t.Fatal("corpus project cjs-require-graph missing")
	}
	if graph.Tier != "B" || len(graph.Codes) != 0 {
		t.Fatalf("cjs-require-graph = %+v, want clean tier B", graph)
	}
	// Computed specifiers stay fail closed through validation.
	dynamic, ok := byName["cjs-require-dynamic"]
	if !ok {
		t.Fatal("corpus project cjs-require-dynamic missing")
	}
	if dynamic.Tier != "D" || !containsCode(dynamic.Codes, "TSG1004") {
		t.Fatalf("cjs-require-dynamic = %+v, want tier D with TSG1004", dynamic)
	}
	// Require cycles are explicit compile errors naming the chain.
	cycle, ok := byName["cjs-require-cycle"]
	if !ok {
		t.Fatal("corpus project cjs-require-cycle missing")
	}
	if cycle.Tier != "D" || !containsCode(cycle.Codes, "TSG0002") {
		t.Fatalf("cjs-require-cycle = %+v, want tier D with TSG0002", cycle)
	}
	if !strings.Contains(cycle.Reason, "require cycle detected") {
		t.Fatalf("cjs-require-cycle reason = %q, want the cycle diagnostic", cycle.Reason)
	}
	// require() of an ES module package is fail closed.
	esm, ok := byName["cjs-require-esm"]
	if !ok {
		t.Fatal("corpus project cjs-require-esm missing")
	}
	if esm.Tier != "D" || !containsCode(esm.Codes, "TSG0002") {
		t.Fatalf("cjs-require-esm = %+v, want tier D with TSG0002", esm)
	}
	if !strings.Contains(esm.Reason, "require() of ES modules is unsupported") {
		t.Fatalf("cjs-require-esm reason = %q, want the ES module diagnostic", esm.Reason)
	}
}

func TestCoverageParityCJSRequireGraphFixture(t *testing.T) {
	t.Setenv("TS2GO_COVERAGE_ALLOW_NODE_MISMATCH", "1")
	result, err := makeCoverageReport([]string{"../../testdata/corpus/cjs-require-graph"}, coverageOptions{parity: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(result.Projects))
	}
	entry := result.Projects[0]
	if entry.Tier != "B" || len(entry.Codes) != 0 {
		t.Fatalf("cjs-require-graph = %+v, want clean tier B", entry)
	}
	if entry.Parity != "pass" {
		t.Fatalf("parity = %q (%s), want pass", entry.Parity, entry.ParityDetail)
	}
}

func TestCJSIsOddIsNumberCorpusFixture(t *testing.T) {
	t.Setenv("TS2GO_CACHE_DIR", t.TempDir())
	result, err := makeCoverageReport([]string{"../../testdata/corpus"}, coverageOptions{})
	if err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]coverageEntry, len(result.Projects))
	for _, entry := range result.Projects {
		byName[entry.Name] = entry
	}
	// CJS function-export packages with a require() edge compile clean and
	// produce locally resolved dependency locks.
	entry, ok := byName["cjs-is-odd-is-number"]
	if !ok {
		t.Fatal("corpus project cjs-is-odd-is-number missing")
	}
	if entry.Tier != "B" || len(entry.Codes) != 0 || !entry.Rewritten {
		t.Fatalf("cjs-is-odd-is-number = %+v, want clean tier B with rewritten requires", entry)
	}
}

func TestCoverageParityCJSIsOddIsNumberFixture(t *testing.T) {
	t.Setenv("TS2GO_COVERAGE_ALLOW_NODE_MISMATCH", "1")
	result, err := makeCoverageReport([]string{"../../testdata/corpus/cjs-is-odd-is-number"}, coverageOptions{parity: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(result.Projects))
	}
	entry := result.Projects[0]
	if entry.Tier != "B" || len(entry.Codes) != 0 {
		t.Fatalf("cjs-is-odd-is-number = %+v, want clean tier B", entry)
	}
	if entry.Parity != "pass" {
		t.Fatalf("parity = %q (%s), want pass", entry.Parity, entry.ParityDetail)
	}
}

func TestCoverageBaselineHasModuleInteropProjects(t *testing.T) {
	data, err := os.ReadFile("../../testdata/coverage/baseline.json")
	if err != nil {
		t.Fatal(err)
	}
	var baseline coverageBaseline
	if err := json.Unmarshal(data, &baseline); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"commonjs-interop": "B", "module-formats": "B",
		"json-evaluation-order": "B", "dynamic-module-forms": "D",
	}
	found := make(map[string]bool)
	for _, entry := range baseline.Projects {
		if tier, ok := want[entry.Name]; ok {
			found[entry.Name] = true
			if entry.Tier != tier {
				t.Errorf("%s baseline tier = %q, want %q", entry.Name, entry.Tier, tier)
			}
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("baseline missing %q", name)
		}
	}
}

func TestCoverageSourceDigestCoversAllInputs(t *testing.T) {
	t.Parallel()
	base := []source.Input{{Path: "a.ts", Text: "const a = 1;\n"}, {Path: "b.ts", Text: "const b = 2;\n"}}
	changed := append([]source.Input(nil), base...)
	changed[1].Text = "const b = 3;\n"
	if coverageSourceFromInputs(base).Digest == coverageSourceFromInputs(changed).Digest {
		t.Fatal("source digest ignored an input byte change")
	}
}

func TestCompareParityOutputsIsDeterministic(t *testing.T) {
	t.Parallel()
	run := coverageRun{stdout: "ok\n", stderr: "", exitCode: 0}
	if status, detail := compareParityOutputs(run, run); status != "pass" || detail != "" {
		t.Fatalf("matching runs = %q, %q, want pass", status, detail)
	}
	changed := run
	changed.stdout = "other\n"
	if status, detail := compareParityOutputs(run, changed); status != "fail" || !strings.Contains(detail, "stdout mismatch") {
		t.Fatalf("stdout drift = %q, %q", status, detail)
	}
	changed = run
	changed.exitCode = 1
	if status, detail := compareParityOutputs(run, changed); status != "fail" || !strings.Contains(detail, "exit code mismatch") {
		t.Fatalf("exit drift = %q, %q", status, detail)
	}
}

func containsCode(codes []string, want string) bool {
	for _, code := range codes {
		if code == want {
			return true
		}
	}
	return false
}

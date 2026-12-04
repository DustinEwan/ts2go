package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dusti/ts2go/internal/config"
	"github.com/dusti/ts2go/internal/diag"
	"github.com/dusti/ts2go/internal/source"
)

func TestClassifyCoverage(t *testing.T) {
	t.Parallel()
	plain := classifyCoverage("plain", "plain", config.Config{}, nil, nil)
	if plain.Tier != "A" {
		t.Fatalf("plain project tier = %q, want A", plain.Tier)
	}

	host := classifyCoverage("host", "host", config.Config{}, []source.Input{
		{Path: "host/main.ts", Text: "declare function __ts2goHost_notify(message: string): void;"},
	}, nil)
	if host.Tier != "B" {
		t.Fatalf("host project tier = %q, want B", host.Tier)
	}

	var problems diag.Bag
	problems.Add("TSG1001", source.Span{}, "unsupported syntax")
	unsupported := classifyCoverage("bad", "bad", config.Config{}, nil, problems)
	if unsupported.Tier != "D" {
		t.Fatalf("diagnostic project tier = %q, want D", unsupported.Tier)
	}
	if want := []string{"TSG1001"}; !reflect.DeepEqual(unsupported.Codes, want) {
		t.Fatalf("diagnostic codes = %v, want %v", unsupported.Codes, want)
	}
}

func TestCompareCoverageBaseline(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")
	data := []byte(`{"projects":[{"name":"a","tier":"A","hash":"abc"},{"name":"b","tier":"D","codes":["TSG1001"]}]}`)

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	result := coverageResult{Projects: []coverageEntry{
		{Name: "a", Tier: "A", Hash: "abc"},

		{Name: "b", Tier: "D", Codes: []string{"TSG1001"}},
	}}
	drift, err := compareCoverageBaseline(result, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(drift) != 0 {
		t.Fatalf("matching baseline drift = %v, want none", drift)
	}

	result.Projects[0].Tier = "D"
	drift, err = compareCoverageBaseline(result, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(drift) != 1 || drift[0] != "a tier changed from A to D" {
		t.Fatalf("tier drift = %v", drift)
	}

	result.Projects[0].Tier = "A"
	result.Projects[0].Hash = "def"
	drift, err = compareCoverageBaseline(result, path)
	if err != nil {
		t.Fatal(err)
	}
	if len(drift) != 1 || drift[0] != "a source hash changed from abc to def" {
		t.Fatalf("hash drift = %v", drift)
	}
}

package golang

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/source"
)

func TestBuildSourceMapFromLineDirectives(t *testing.T) {
	generated := []byte("package main\n\n//line main.ts:4:9\n_ = 1\n//line main.ts:7:3\n_ = 2\n")
	spans := map[string]source.Span{
		"main.ts:4:9": {File: "main.ts", Line: 4, Column: 9, Length: 12},
	}
	got := BuildSourceMap(generated, spans)
	if got.Version != 1 || got.File != "main.go" {
		t.Fatalf("bad header: %+v", got)
	}
	if len(got.Mappings) != 2 || len(got.Sources) != 1 || got.Sources[0] != "main.ts" {
		t.Fatalf("bad mappings: %+v", got)
	}
	if got.Mappings[0].GeneratedLine != 4 || got.Mappings[0].SourceLine != 4 || got.Mappings[0].SourceColumn != 9 || got.Mappings[0].Length != 12 {
		t.Fatalf("bad first mapping: %+v", got.Mappings[0])
	}
	if got.Mappings[1].GeneratedLine != 6 || got.Mappings[1].Length != 0 {
		t.Fatalf("bad second mapping: %+v", got.Mappings[1])
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"generatedLine"`) {
		t.Fatalf("unexpected JSON: %s", data)
	}
}

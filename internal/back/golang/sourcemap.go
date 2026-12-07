package golang

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

// SourceMap is a deterministic JSON side-car describing the //line directives
// in formatted generated Go. Columns are 1-based UTF-16 columns from the
// TypeScript bridge.
type SourceMap struct {
	Version  int       `json:"version"`
	File     string    `json:"file"`
	Sources  []string  `json:"sources"`
	Mappings []Mapping `json:"mappings"`
}

// Mapping associates a generated Go line with its TypeScript origin.
type Mapping struct {
	GeneratedLine   int    `json:"generatedLine"`
	GeneratedColumn int    `json:"generatedColumn"`
	Source          string `json:"source"`
	SourceLine      int    `json:"sourceLine"`
	SourceColumn    int    `json:"sourceColumn"`
	Length          int    `json:"length"`
}

// spanKey identifies the original location recorded by the emitter.
func spanKey(file string, line, column int) string {
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(file), line, column)
}

// BuildSourceMap derives a source map from formatted Go and the original spans
// captured while emitting //line directives.
func BuildSourceMap(generated []byte, spans map[string]source.Span) SourceMap {
	result := SourceMap{Version: 1, File: "main.go"}
	sourceIndex := map[string]bool{}
	lines := strings.Split(string(generated), "\n")
	for i, text := range lines {
		directive := strings.TrimSpace(text)
		if !strings.HasPrefix(directive, "//line ") {
			continue
		}
		file, line, column, ok := parseLineDirective(strings.TrimPrefix(directive, "//line "))
		if !ok || i+1 >= len(lines) {
			continue
		}
		next := strings.TrimSpace(lines[i+1])
		if strings.HasPrefix(next, "//line ") || next == "" {
			continue
		}
		length := 0
		if span, ok := spans[spanKey(file, line, column)]; ok {
			length = span.Length
		}
		result.Mappings = append(result.Mappings, Mapping{
			GeneratedLine:   i + 2,
			GeneratedColumn: 1,
			Source:          file,
			SourceLine:      line,
			SourceColumn:    column,
			Length:          length,
		})
		sourceIndex[file] = true
	}
	for file := range sourceIndex {
		result.Sources = append(result.Sources, file)
	}
	sortStrings(result.Sources)
	return result
}

func parseLineDirective(text string) (string, int, int, bool) {
	parts := strings.Split(text, ":")
	if len(parts) < 3 {
		return "", 0, 0, false
	}
	line, err := strconv.Atoi(parts[len(parts)-2])
	if err != nil {
		return "", 0, 0, false
	}
	column, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return "", 0, 0, false
	}
	file := strings.Join(parts[:len(parts)-2], ":")
	if file == "" || line <= 0 || column <= 0 {
		return "", 0, 0, false
	}
	return file, line, column, true
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

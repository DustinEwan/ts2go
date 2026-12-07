package lower_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/lower"
)

func FuzzSanitizeNeverProducesEmptyIdentifier(f *testing.F) {
	f.Add("a-b")
	f.Add("123")
	f.Add("func")
	f.Add("")
	f.Fuzz(func(t *testing.T, input string) {
		name := sanitizeLikeLower(input)
		if name == "" {
			t.Fatalf("empty name for %q", input)
		}
		if strings.ContainsFunc(name, func(r rune) bool {
			return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_')
		}) {
			t.Fatalf("invalid Go identifier %q from %q", name, input)
		}
	})
}

// Exercise the same sanitization rule used by lower.Lower through a public
// side effect: lowering a program with a symbol containing arbitrary text.
func sanitizeLikeLower(input string) string {
	p := lower.Lower(&hir.Program{
		Symbols: map[string]hir.SymbolInfo{input: {Name: "value"}},
	})
	for _, name := range p.Names {
		return name
	}
	return ""
}

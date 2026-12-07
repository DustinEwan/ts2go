// Package diag defines stable diagnostics for ts2go.
package diag

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
)

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	default:
		return "info"
	}
}

type Diagnostic struct {
	Code     string      `json:"code"`
	Severity Severity    `json:"severity"`
	Span     source.Span `json:"span"`
	Message  string      `json:"message"`
	Hint     string      `json:"hint,omitempty"`
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%s %s: %s [%s]", d.Span, d.Severity, d.Message, d.Code)
}

type Bag []Diagnostic

func (b *Bag) Add(code string, span source.Span, format string, args ...any) {
	*b = append(*b, Diagnostic{
		Code:     code,
		Severity: SeverityError,
		Span:     span,
		Message:  fmt.Sprintf(format, args...),
		Hint:     Explain(code),
	})
}

func (b Bag) Errors() Bag {
	var out Bag
	for _, d := range b {
		if d.Severity == SeverityError {
			out = append(out, d)
		}
	}
	return out
}

func (b Bag) HasErrors() bool { return len(b.Errors()) > 0 }

func (b Bag) Error() string {
	if !b.HasErrors() {
		return ""
	}
	return b.Render(nil)
}

func (b Bag) Render(set *source.Set) string {
	var lines []string
	items := append(Bag(nil), b...)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Span.File != items[j].Span.File {
			return items[i].Span.File < items[j].Span.File
		}
		if items[i].Span.Line != items[j].Span.Line {
			return items[i].Span.Line < items[j].Span.Line
		}
		return items[i].Span.Column < items[j].Span.Column
	})
	for _, d := range items {
		lines = append(lines, fmt.Sprintf("%s %s %s: %s", d.Span, d.Severity, d.Code, d.Message))
		if set != nil {
			if f, ok := set.Get(d.Span.File); ok {
				parts := strings.Split(f.Text, "\n")
				if d.Span.Line > 0 && d.Span.Line <= len(parts) {
					text := parts[d.Span.Line-1]
					caret := strings.Repeat(" ", max(0, d.Span.Column-1)) + "^"
					lines = append(lines, "  "+text, "  "+caret)
				}
			}
		}
		if d.Hint != "" {
			lines = append(lines, "  hint: "+d.Hint)
		}
	}
	return strings.Join(lines, "\n")
}

func (b Bag) JSON() ([]byte, error) {
	if b == nil {
		return []byte("[]"), nil
	}
	return json.MarshalIndent([]Diagnostic(b), "", "  ")
}

type CatalogEntry struct {
	Title   string
	Message string
}

// Stable host-contract diagnostic codes. Generated code and validation share
// these identifiers so consumers can match them in JSON output.
const (
	CodeUndeclaredHostCall = "TSG6001"
	CodeMalformedHostDecl  = "TSG6002"
	CodeHostABIMismatch    = "TSG6003"
	CodeHostCallContext    = "TSG6004"
)

var catalog = map[string]CatalogEntry{
	"TSG0001": {"TypeScript compiler diagnostic", "The pinned TypeScript compiler reported an error or warning."},
	"TSG0002": {"Frontend failure", "The TypeScript compiler API bridge could not produce a snapshot."},
	"TSG1001": {"Unsupported syntax", "This syntax is outside the supported subset."},
	"TSG1002": {"Unsupported operator", "This operator has no conformant lowering in the current subset."},
	"TSG1003": {"Unsupported declaration", "This declaration kind is outside the supported subset."},
	"TSG1004": {"Unsupported module form", "Only static local ES module imports are supported."},
	"TSG1005": {"Unsupported control flow", "This control-flow form is outside the supported subset."},
	"TSG2001": {"Dynamic object semantics", "Prototype mutation, reflection, descriptors, and dynamic property definitions are unsupported."},
	"TSG3001": {"Unsupported global or API", "This global or library API has no whitelisted shim."},
	"TSG3002": {"Unsupported member access", "This namespace member or instance method is absent from the shared JS API registry and has no conformant runtime representation."},
	"TSG4001": {"Async subset limit", "Async functions, methods, await, top-level await, for-await, and structural thenables are supported; timers and generators are not."},
	"TSG5001": {"Invalid program", "The program could not be lowered safely."},
	"TSG6001": {"Undeclared host function", "A __ts2goHost_* call has no matching ambient declaration in the configured host declaration schema."},
	"TSG6002": {"Malformed host declaration", "The host declaration signature is missing, malformed, uses an unsupported callback ownership shape, or contradicts its cancellation mode."},
	"TSG6003": {"Host ABI mismatch", "The generated HostABIVersion does not match TS2GO_HOST_ABI_VERSION exported by the imported host package."},
	"TSG6004": {"Unsupported host call context", "The host declaration is not permitted in this call context or cancellation behavior."},
}

func Explain(code string) string {
	if e, ok := catalog[code]; ok {
		return e.Title + ": " + e.Message
	}
	return "Unknown diagnostic code."
}

func Codes() []string {
	out := make([]string, 0, len(catalog))
	for code := range catalog {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

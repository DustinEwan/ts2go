// Package lower converts typed HIR into the Go-shaped MIR.
package lower

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dusti/ts2go/internal/hir"
	"github.com/dusti/ts2go/internal/mir"
)

var keywords = map[string]bool{
	"break": true, "default": true, "func": true, "interface": true, "select": true,
	"case": true, "defer": true, "go": true, "map": true, "struct": true,
	"chan": true, "else": true, "goto": true, "package": true, "switch": true,
	"const": true, "fallthrough": true, "if": true, "range": true, "type": true,
	"continue": true, "for": true, "import": true, "return": true, "var": true,
}

var runtimeOps = map[string]string{
	hir.JSAdd:           "Add",
	hir.JSSubtract:      "Subtract",
	hir.JSMultiply:      "Multiply",
	hir.JSDivide:        "Divide",
	hir.JSModulo:        "Modulo",
	hir.JSPower:         "Power",
	hir.JSStrictEqual:   "StrictEqual",
	hir.JSNotStrictEq:   "NotStrictEqual",
	hir.JSLooseEqual:    "LooseEqual",
	hir.JSNotLooseEq:    "NotLooseEqual",
	hir.JSLess:          "Less",
	hir.JSLessEqual:     "LessEqual",
	hir.JSGreater:       "Greater",
	hir.JSGreaterEqual:  "GreaterEqual",
	hir.JSLogicalAnd:    "LogicalAnd",
	hir.JSLogicalOr:     "LogicalOr",
	hir.JSNot:           "Not",
	hir.JSUnaryPlus:     "UnaryPlus",
	hir.JSUnaryMinus:    "UnaryMinus",
	hir.JSBitNot:        "BitNot",
	hir.JSBitAnd:        "BitAnd",
	hir.JSBitOr:         "BitOr",
	hir.JSBitXor:        "BitXor",
	hir.JSLeftShift:     "LeftShift",
	hir.JSRightShift:    "RightShift",
	hir.JSUnsignedShift: "UnsignedRightShift",
	hir.JSTypeOf:        "TypeOf",
}

// LowerOptions configures library-mode emission metadata.
type LowerOptions struct {
	Library     bool
	Package     string
	HostImport  string
	HostPackage string
	HostABI     string

	SourceHash string
}

// Lower assigns stable Go identifiers and explicit runtime operations.
func Lower(p *hir.Program) *mir.Program {
	return LowerWithOptions(p, LowerOptions{})
}

// LowerWithOptions lowers HIR and carries library-mode metadata into MIR.
func LowerWithOptions(p *hir.Program, opts LowerOptions) *mir.Program {

	names := make(map[string]string)
	used := make(map[string]bool)
	ids := make([]string, 0, len(p.Symbols))
	for id := range p.Symbols {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		base := sanitize(id + "_" + p.Symbols[id].Name)
		name := uniqueName(base, used)
		names[id] = name
	}

	// Symbols created by the HIR builder but missing from the TS symbol map.
	walkProgram(p, func(symbol, fallback string) {
		if symbol == "" || names[symbol] != "" || fallback == "" {
			return
		}
		base := sanitize(symbol + "_" + fallback)
		names[symbol] = uniqueName(base, used)
	})

	ops := make(map[string]string, len(runtimeOps))
	for k, v := range runtimeOps {
		ops[k] = v
	}
	return &mir.Program{
		HIR:         p,
		Entry:       p.Entry,
		Names:       names,
		RuntimeOps:  ops,
		Library:     opts.Library,
		Package:     opts.Package,
		HostImport:  opts.HostImport,
		HostPackage: opts.HostPackage,
		HostABI:     opts.HostABI,

		SourceHash: opts.SourceHash,
		AsyncEntry: hasTopLevelAwait(p),
	}
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" {
		return "sym"
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	if keywords[out] {
		out = "_" + out
	}
	return out
}

func uniqueName(base string, used map[string]bool) string {
	if !used[base] {
		used[base] = true
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s_%d", base, i)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

func walkProgram(p *hir.Program, visit func(symbol, fallback string)) {
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			walkStmt(stmt, visit)
		}
	}
}

func walkStmt(s *hir.Stmt, visit func(symbol, fallback string)) {
	if s == nil {
		return
	}
	for _, d := range append([]*hir.Decl{s.Decl}, s.Decls...) {
		walkDecl(d, visit)
	}
	walkExpr(s.Expr, visit)
	walkExpr(s.Condition, visit)
	walkExpr(s.Update, visit)
	walkStmt(s.Init, visit)
	walkStmt(s.ForOfInit, visit)
	walkExpr(s.Right, visit)
	walkBlock(s.Body, visit)
	walkBlock(s.Else, visit)
	walkBlock(s.Try, visit)
	walkBlock(s.Finally, visit)
	if s.Catch != nil {
		visit(s.Catch.Symbol, s.Catch.Binding)
		walkBlock(s.Catch.Body, visit)
	}
	for _, c := range s.Clauses {
		walkExpr(c.Expression, visit)
		walkBlock(c.Body, visit)
	}
}

func walkDecl(d *hir.Decl, visit func(symbol, fallback string)) {
	if d == nil {
		return
	}
	visit(d.Symbol, d.Name)
	walkExpr(d.Init, visit)
	for _, p := range d.Params {
		visit(p.Symbol, p.Name)
		walkExpr(p.Init, visit)
	}
	walkBlock(d.Body, visit)
	for _, m := range d.Members {
		walkDecl(m, visit)
	}
	for _, v := range d.Values {
		walkExpr(v.Value, visit)
	}
}

func walkBlock(b *hir.Block, visit func(symbol, fallback string)) {
	if b == nil {
		return
	}
	for _, s := range b.Statements {
		walkStmt(s, visit)
	}
}

func walkExpr(e *hir.Expr, visit func(symbol, fallback string)) {
	if e == nil {
		return
	}
	visit(e.Symbol, e.Text)
	walkExpr(e.Left, visit)
	walkExpr(e.Right, visit)
	walkExpr(e.Operand, visit)
	walkExpr(e.Object, visit)
	walkExpr(e.Computed, visit)
	walkExpr(e.Callee, visit)
	walkExpr(e.Condition, visit)
	walkExpr(e.WhenTrue, visit)
	walkExpr(e.WhenFalse, visit)
	for _, a := range e.Args {
		walkExpr(a, visit)
	}
	for _, item := range e.Elements {
		walkExpr(item, visit)
	}
	for _, p := range e.Props {
		walkExpr(p.Value, visit)
	}
	for _, p := range e.Params {
		visit(p.Symbol, p.Name)
		walkExpr(p.Init, visit)
	}
	walkBlock(e.Body, visit)
}

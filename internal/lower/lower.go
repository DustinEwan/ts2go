// Package lower converts typed HIR into the Go-shaped MIR.
package lower

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"

	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/diag"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/mir"
	"github.com/DustinEwan/ts2go/internal/source"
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
	hir.JSNullish:       "NullishCoalesce",
	hir.JSInstanceOf:    "InstanceOf",
	hir.JSIn:            "In",
	hir.JSObjectRest:    "ObjectRest",
	hir.JSOptionalGet:   "OptionalGet",
	hir.JSOptionalCall:  "OptionalCall",
	hir.JSRegExpLiteral: "RegExpValue",
	hir.JSRegExpTest:    "RegExpTest",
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
	hir.JSDelete:        "Delete",
}

// LowerOptions configures library-mode emission metadata.

// HostCallContext is a generic call context declared by a host contract.
type HostCallContext string

const (
	HostCallAny        HostCallContext = ""
	HostCallSync       HostCallContext = "sync"
	HostCallAsync      HostCallContext = "async"
	HostCallCallback   HostCallContext = "callback"
	HostCallBackground HostCallContext = "background"
)

// HostCancellation is the cancellation protocol of a host declaration.
type HostCancellation string

const (
	HostCancelNone  HostCancellation = "none"
	HostCancelToken HostCancellation = "token"
	HostCancelAwait HostCancellation = "await"
)

// HostContract carries the generic contract metadata for one host function.
// It is populated from ts2go.json and kept separate from the TS signature
// collected by the frontend.
type HostContract struct {
	CallbackOwner string
	Cancellation  string
	Contexts      []string
}

// HostValidation reports malformed host declarations and unsupported host
// signature shapes. The frontend validator owns the TS AST; these helpers are
// called with validated HIR to keep the stable TSG codes in one catalog.
type HostValidation struct {
	// Declarations maps a host function name to its contract metadata.
	Declarations map[string]HostContract
}

// HostValidationFromConfig converts the generic host declarations in cfg into
// lower's validation options. It is intentionally a separate step so the
// frontend can produce signatures without depending on configuration.
func HostValidationFromConfig(decls map[string]config.HostDeclaration) HostValidation {
	out := HostValidation{Declarations: make(map[string]HostContract, len(decls))}
	for name, d := range decls {
		out.Declarations[name] = HostContract{
			CallbackOwner: d.CallbackOwner,
			Cancellation:  d.Cancellation,
			Contexts:      append([]string(nil), d.Contexts...),
		}
	}
	return out
}

// HostSignature describes a supported ambient host declaration. Params and
// Return are TypeScript type strings from the ambient declaration. A callback
// parameter has the form "(value: number) => void" and is caller-owned: the
// host may invoke it until the initiating call returns but may not retain it
// or return it. Cancellation token means the last parameter is a cancellation
// token, and cancellation await means the return type is a Promise. Contexts
// restricts where the declaration can be called; an empty set allows all.
type HostSignature struct {
	Params        []string
	Return        string
	Span          source.Span
	CallbackOwner string
	Cancellation  HostCancellation
	Contexts      []HostCallContext
}

func (s HostSignature) allows(ctx HostCallContext) bool {
	if len(s.Contexts) == 0 {
		return true
	}
	for _, allowed := range s.Contexts {
		if allowed == HostCallAny || allowed == ctx {
			return true
		}
	}
	return false
}

// ValidateHostDeclarations checks that every host call has a declaration,
// that declarations have supported scalar/callback shapes, that callbacks are
// owned by the caller, and that cancellation and call context are consistent
// with each call site.
func ValidateHostDeclarations(p *hir.Program, decls map[string]HostSignature) diag.Bag {
	return ValidateHostDeclarationsWithOptions(p, decls, HostValidation{})
}

// ValidateHostDeclarationsWithOptions validates declarations using the
// contract metadata in opts.
func ValidateHostDeclarationsWithOptions(p *hir.Program, decls map[string]HostSignature, opts HostValidation) diag.Bag {
	var bag diag.Bag
	if p == nil {
		return bag
	}
	contract := opts.Declarations
	declared := make(map[string]HostSignature, len(decls))
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt == nil || stmt.Decl == nil || !stmt.Decl.Ambient {
				continue
			}
			name := stmt.Decl.Name
			if !strings.HasPrefix(name, hostCallPrefix) {
				continue
			}
			name = strings.TrimPrefix(name, hostCallPrefix)
			sig, ok := decls[name]
			if !ok {
				bag.Add("TSG6001", stmt.Decl.Span, "host declaration %q has no signature entry", name)
				continue
			}
			if c, exists := contract[name]; exists {
				if c.CallbackOwner != "" && c.CallbackOwner != "caller" {
					bag.Add("TSG6002", stmt.Decl.Span, "host declaration %q: callback ownership %q is not caller-owned", name, c.CallbackOwner)
				}
				if c.Cancellation != "" && !validCancellation(HostCancellation(c.Cancellation)) {
					bag.Add("TSG6002", stmt.Decl.Span, "host declaration %q: unsupported cancellation behavior %q", name, c.Cancellation)
				}
				if c.Cancellation == string(HostCancelToken) && (len(sig.Params) == 0 || !isCancellationParam(sig.Params[len(sig.Params)-1])) {
					bag.Add("TSG6004", stmt.Decl.Span, "host declaration %q requires a cancellation token as its last parameter", name)
				}
				if c.Cancellation == string(HostCancelAwait) && !isPromiseType(sig.Return) {
					bag.Add("TSG6004", stmt.Decl.Span, "host declaration %q requires a Promise return type for cancellation await", name)
				}
			}
			declared[name] = sig
			owner := ""
			if c, exists := contract[name]; exists {
				owner = c.CallbackOwner
			}
			if err := validateHostSignatureWithOwner(sig, owner); err != "" {
				bag.Add("TSG6002", sig.Span, "host declaration %q: %s", name, err)
			}
		}
	}
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			walkHostCallSites(stmt, hostCallSite{}, func(call *hir.Expr, site hostCallSite) {
				name := call.HostCall
				sig, ok := declared[name]
				if !ok {
					bag.Add("TSG6001", call.Span, "host call %q has no ambient declaration", name)
					return
				}
				if len(sig.Contexts) == 0 {
					if c, exists := contract[name]; exists {
						sig.Contexts = parseContexts(c.Contexts)
					}
				}
				ctx := site.context()
				if !sig.allows(ctx) {
					bag.Add("TSG6004", call.Span, "host call %q is not allowed in %s context", name, ctx)
				}
				if c, exists := contract[name]; exists && c.Cancellation == string(HostCancelAwait) && ctx == HostCallSync {
					bag.Add("TSG6004", call.Span, "host call %q with cancellation await requires an async context", name)
				}
			})
		}
	}
	return bag
}

type hostCallSite struct {
	async      bool
	callback   bool
	background bool
}

func (s hostCallSite) context() HostCallContext {
	if s.background {
		return HostCallBackground
	}
	if s.callback {
		return HostCallCallback
	}
	if s.async {
		return HostCallAsync
	}
	return HostCallSync
}

func parseContexts(values []string) []HostCallContext {
	out := make([]HostCallContext, 0, len(values))
	for _, value := range values {
		out = append(out, HostCallContext(strings.TrimSpace(value)))
	}
	return out
}

func validCancellation(c HostCancellation) bool {
	switch c {
	case HostCancelNone, HostCancelToken, HostCancelAwait:
		return true
	}
	return false
}

func isCancellationParam(t string) bool {
	t = strings.TrimSpace(t)
	return t == "CancellationToken" || strings.HasSuffix(t, ".CancellationToken") || strings.HasSuffix(t, "|CancellationToken")
}

func isPromiseType(t string) bool {
	t = strings.TrimSpace(t)
	return strings.HasPrefix(t, "Promise<") && strings.HasSuffix(t, ">")
}

// ValidateGeneratedHostCall checks a generated host call against its
// declaration's allowed contexts and call shape. It uses the same stable
// diagnostic codes as ValidateHostDeclarations.
func ValidateGeneratedHostCall(name string, ctx HostCallContext, decls map[string]HostSignature) diag.Bag {
	var bag diag.Bag
	sig, ok := decls[name]
	if !ok {
		bag.Add("TSG6001", source.Span{}, "generated host call %q has no ambient declaration", name)
		return bag
	}
	if !sig.allows(ctx) {
		bag.Add("TSG6004", sig.Span, "generated host call %q is not allowed in %s context", name, ctx)
	}
	return bag
}

// walkHostCallSites visits host calls with their enclosing call context. A
// host call in a non-async function expression nested inside an async function
// is a callback; an async function expression is background work because it
// can outlive the initiating call.
func walkHostCallSites(stmt *hir.Stmt, site hostCallSite, visit func(*hir.Expr, hostCallSite)) {
	if stmt == nil {
		return
	}
	walkHostCallSitesDecl(stmt.Decl, site, visit)
	for _, d := range stmt.Decls {
		walkHostCallSitesDecl(d, site, visit)
	}
	var nested []*hir.Expr
	if stmt.Init != nil {
		nested = append(nested, stmt.Init.Expr)
	}
	if stmt.ForOfInit != nil {
		nested = append(nested, stmt.ForOfInit.Expr)
	}
	exprSite := site
	for _, expr := range append([]*hir.Expr{stmt.Expr, stmt.Condition, stmt.Update, stmt.Right}, nested...) {
		walkHostCallSitesExpr(expr, exprSite, visit)
	}
	for _, block := range []*hir.Block{stmt.Body, stmt.Else, stmt.Try, stmt.Finally} {
		walkHostCallSitesBlock(block, site, visit)
	}
	if stmt.Catch != nil {
		walkHostCallSitesBlock(stmt.Catch.Body, site, visit)
	}
	for _, c := range stmt.Clauses {
		walkHostCallSitesExpr(c.Expression, site, visit)
		walkHostCallSitesBlock(c.Body, site, visit)
	}
}

func walkHostCallSitesDecl(d *hir.Decl, site hostCallSite, visit func(*hir.Expr, hostCallSite)) {
	if d == nil {
		return
	}
	inner := site
	if d.Async {
		inner.async = true
		if d.Kind == hir.DeclFunction || d.Kind == hir.DeclMethod {
			inner.async = false
			inner.background = true
		}
	}
	if d.Body != nil {
		if !d.Async && (d.Kind == hir.DeclFunction || d.Kind == hir.DeclMethod) && (site.async || site.callback || site.background) {
			inner.callback = true
		}
		walkHostCallSitesBlock(d.Body, inner, visit)
	}
	walkHostCallSitesExpr(d.Init, inner, visit)
	for _, p := range d.Params {
		walkHostCallSitesExpr(p.Init, inner, visit)
	}
	for _, m := range d.Members {
		walkHostCallSitesDecl(m, inner, visit)
	}
	for _, v := range d.Values {
		walkHostCallSitesExpr(v.Value, inner, visit)
	}
}

func walkHostCallSitesBlock(b *hir.Block, site hostCallSite, visit func(*hir.Expr, hostCallSite)) {
	if b == nil {
		return
	}
	for _, s := range b.Statements {
		walkHostCallSites(s, site, visit)
	}
}

func walkHostCallSitesExpr(e *hir.Expr, site hostCallSite, visit func(*hir.Expr, hostCallSite)) {
	if e == nil {
		return
	}
	if e.HostCall != "" {
		visit(e, site)
	}
	inner := site
	if e.Kind == hir.ExprFunction && e.Body != nil {
		inner = hostCallSite{callback: true}
		if e.Async {
			inner = hostCallSite{background: true}
		}
		walkHostCallSitesBlock(e.Body, inner, visit)
	}
	for _, child := range []*hir.Expr{e.Left, e.Right, e.Operand, e.Object, e.Computed, e.Callee, e.Condition, e.WhenTrue, e.WhenFalse} {
		walkHostCallSitesExpr(child, site, visit)
	}
	for _, a := range e.Args {
		walkHostCallSitesExpr(a, site, visit)
	}
	for _, item := range e.Elements {
		walkHostCallSitesExpr(item, site, visit)
	}
	for _, p := range e.Props {
		walkHostCallSitesExpr(p.Value, site, visit)
	}
	for _, p := range e.Params {
		walkHostCallSitesExpr(p.Init, site, visit)
	}
}

const hostCallPrefix = "__ts2goHost_"

func validateHostSignature(sig HostSignature) string {
	return validateHostSignatureWithOwner(sig, "")
}

func validateHostSignatureWithOwner(sig HostSignature, owner string) string {
	if !supportedScalar(sig.Return) && !isPromiseType(sig.Return) {
		if isCallbackType(sig.Return) {
			return "unsupported callback return type: the host may not return a callback"
		}
		return fmt.Sprintf("unsupported return type %q", sig.Return)
	}
	for _, param := range sig.Params {
		if supportedScalar(param) || isCancellationParam(param) || isPromiseType(param) {
			continue
		}
		if isCallbackType(param) {
			if owner != "caller" {
				return fmt.Sprintf("callback parameter %q requires explicit caller ownership", param)
			}
			continue
		}
		return fmt.Sprintf("unsupported parameter type %q", param)
	}
	return ""
}

func isCallbackType(t string) bool {
	t = strings.TrimSpace(t)
	if !strings.Contains(t, "=>") {
		return false
	}
	// A callback shape is either "() => void" or "(param: type) => void";
	// its parameter types must be scalar. Callback returns must be void.
	parts := strings.SplitN(t, "=>", 2)
	result := strings.TrimSpace(parts[1])
	if result != "void" && result != "undefined" {
		return false
	}
	params := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(parts[0]), "("), ")"))
	if params == "" {
		return true
	}
	for _, p := range strings.Split(params, ",") {
		p = strings.TrimSpace(p)
		if i := strings.LastIndex(p, ":"); i >= 0 {
			p = strings.TrimSpace(p[i+1:])
		}
		if !supportedScalar(p) {
			return false
		}
	}
	return true
}

// HostCallGoName is the stable Go function name used by generated code for a
// declared host function. It upper-cases the first letter and preserves the
// rest of the name, including acronym boundaries.
func HostCallGoName(name string) string {
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func supportedScalar(t string) bool {
	switch strings.TrimSpace(t) {
	case "number", "string", "boolean", "void", "any", "unknown", "undefined", "null":
		return true
	}
	return false
}

// ABIHash derives the stable uint64 fingerprint used by generated host ABI
// assertions. It matches golang.ABIHash exactly; changing either is a breaking
// ABI change.
func ABIHash(abi string) uint64 {
	if abi == "" {
		return 0
	}
	sum := sha256.Sum256([]byte(abi))
	return binary.BigEndian.Uint64(sum[:8]) & 0x3fffffffffffffff
}

// CheckHostABI compares a generated ABI string against the host version.
// A mismatch yields TSG6003 with a stable, machine-readable message.
func CheckHostABI(abi string, hostVersion uint64) diag.Bag {
	var bag diag.Bag
	if abi == "" {
		return bag
	}
	if ABIHash(abi) != hostVersion {
		bag.Add("TSG6003", source.Span{}, "host ABI mismatch: generated %q (version %d), host version %d", abi, ABIHash(abi), hostVersion)
	}
	return bag
}

// SortedABIHash helps hosts that declare ABI components as a set.
func SortedABIHash(parts []string) uint64 {
	sort.Strings(parts)
	return ABIHash(strings.Join(parts, "\x00"))
}

type LowerOptions struct {
	Library     bool
	Package     string
	HostImport  string
	HostPackage string
	HostABI     string

	SourceHash string
	// Profile is the lowering profile (default ProfileLegacy). There is no
	// CLI/env surface; the dual-run harness sets ProfileStatic programmatically.
	Profile mir.Profile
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
		Profile:    opts.Profile,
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
	for _, expr := range s.Assignments {
		walkExpr(expr, visit)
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

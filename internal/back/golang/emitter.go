// Package golang emits Go source from lowered MIR.
package golang

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"

	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/builtins"
	"github.com/DustinEwan/ts2go/internal/diag"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/mir"
	"github.com/DustinEwan/ts2go/internal/shape"
	"github.com/DustinEwan/ts2go/internal/source"
)

const runtimePath = "github.com/DustinEwan/ts2go/runtime/tsgo"

const runtimeVersion = "1"

const hostABIVersionName = "TS2GO_HOST_ABI_VERSION"

// HostImportAlias returns the stable Go import alias used for generated host
// calls. It depends only on the configured package name, never on the import
// path or declaration order, and falls back to "host" for keywords or empty
// names. Exported Go symbols reserve this alias.
func HostImportAlias(hostPackage string) string {
	alias := sanitizeGo(hostPackage)
	if alias == "" || keywords[alias] {
		return "host"
	}
	return alias
}

var keywords = map[string]bool{
	"break": true, "default": true, "func": true, "interface": true, "select": true,
	"case": true, "defer": true, "go": true, "map": true, "struct": true,
	"chan": true, "else": true, "goto": true, "package": true, "switch": true,
	"const": true, "fallthrough": true, "if": true, "range": true, "type": true,
	"continue": true, "for": true, "import": true, "return": true, "var": true,
}

// GoName applies the deterministic exported-name rule for TypeScript exports.
// Acronyms keep their shape (HTTPServer becomes HTTPServer, not HttpServer),
// Go keywords receive a trailing underscore, and invalid leading digits are
// prefixed with an underscore.
func GoName(name string) string {
	if name == "" {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" {
		return ""
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	if keywords[out] {
		out += "_"
	}
	return out
}

// exportedGoName maps a TS export name to its Go ABI name. Leading underscores
// are removed and the first remaining letter is upper-cased; the rest of the
// identifier is preserved so acronym boundaries are stable.
func exportedGoName(name string) string {
	name = strings.TrimLeft(name, "_")
	if keywords[name] {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	if name == "" {
		return "Default"
	}
	name = GoName(name)
	if name == "" {
		return "Default"
	}
	if name[0] >= 'a' && name[0] <= 'z' {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	if exportedKeywords[name] {
		name += "_"
	}
	return name
}

var exportedKeywords = map[string]bool{
	"Func": true, "Interface": true, "Select": true,
	"Case": true, "Defer": true, "Go": true, "Map": true, "Struct": true,
	"Chan": true, "Else": true, "Goto": true, "Package": true, "Switch": true,
	"Const": true, "Fallthrough": true, "If": true, "Range": true, "Type": true,
	"Continue": true, "For": true, "Import": true, "Return": true, "Var": true,
}

// ABIHash returns the stable fingerprint of a host ABI identifier. The top
// two bits are masked so the value can be safely converted to int when used
// in a generated compile-time assertion.
func ABIHash(abi string) uint64 {
	if abi == "" {
		return 0
	}
	sum := sha256.Sum256([]byte(abi))
	return binary.BigEndian.Uint64(sum[:8]) & 0x3fffffffffffffff
}

func abiVersion(abi string) uint64 { return ABIHash(abi) }

type emitter struct {
	p       *mir.Program
	out     strings.Builder
	indent  int
	inFunc  bool
	inInit  bool
	inEntry bool
	// profile is the lowering profile this emission runs under (mirrored from
	// p.Profile). D slices branch on it; Phase B keeps both profiles identical.
	profile mir.Profile

	// goroutineAsync records that at least one async body was emitted through
	// the ProfileStatic goroutine path. Such a program needs the goroutine
	// boundary in main() even when it has no top-level await: a fire-and-forget
	// async call from a synchronous entry would otherwise return its promise
	// and exit before the body goroutine ever finished.
	goroutineAsync bool

	tmp        int
	labels     map[string]int
	labelNames map[int]string
	// activeLabels is the stack of loop labels whose `label:` line is currently
	// open (emitted but not yet closed). emitLabeledDispatch must only reference
	// these; emitting cases for labels from closed scopes or other functions
	// produces `break label not defined` in the generated Go.
	activeLabels []string
	breakLabel   string
	contLabel    string
	control      *syncControl
	// loopControl is non-nil while emitting the body of a loop/switch. It marks
	// that break/continue must target the enclosing loop via its label rather
	// than be converted into an escaping Completion by an outer try/catch's
	// control. An outer try's control only exists to catch break/continue that
	// ESCAPE the try; a break/continue inside a loop can never escape the loop,
	// so the loop label wins. See emitBreak/emitContinue.
	loopControl *syncControl
	spans       map[string]source.Span

	numericFuncs   map[string]bool
	numericSymbols map[string]bool
	arraySymbols   map[string]bool
	stringSymbols  map[string]bool
	numericMethods map[string]bool
	propertySlots  map[string]int
	methodFuncs    map[string]string
	hoistedFuncs   map[*hir.Expr]string
	hoistedNumeric map[*hir.Expr]bool
	stringifyVars  map[string]*hir.Expr
	predeclared    map[string]bool
	// packageVars names the top-level bindings emitted as package-level
	// Go vars. The async entry closure must not redeclare them as locals:
	// that would shadow the package var other functions read.
	packageVars   map[string]bool
	deadStringify map[string]bool
	chainBatchVar string
	batchChains   map[string]*hir.Expr
	batchArrays   map[string]bool
	literalVars   map[string]string
	numericScope  bool
	exportNames   map[string]string
	wrapperSuffix map[string]int
	hostAlias     string
}

// syncControl captures the outer control-flow targets available inside a
// lowered try/catch/finally closure.
type syncControl struct {
	breakID     int
	continueID  int
	hasBreak    bool
	hasContinue bool
}

// Emit generates formatted Go source for a lowered program.
func Emit(p *mir.Program) ([]byte, error) {
	formatted, _, err := EmitWithMap(p)
	return formatted, err
}

// EmitWithMap generates Go source and returns the original spans used by its
// //line directives so callers can write a deterministic JSON source map.
func EmitWithMap(p *mir.Program) ([]byte, map[string]source.Span, error) {
	hostAlias := "host"
	if p.Library && p.HostImport != "" {
		hostAlias = HostImportAlias(p.HostPackage)
	}
	shapes := shape.Compute(p.HIR)
	e := &emitter{
		p:              p,
		profile:        p.Profile,
		hostAlias:      hostAlias,
		labels:         make(map[string]int),
		labelNames:     make(map[int]string),
		spans:          make(map[string]source.Span),
		numericFuncs:   shape.DetectNumericFunctions(p.HIR),
		hoistedFuncs:   make(map[*hir.Expr]string),
		hoistedNumeric: make(map[*hir.Expr]bool),
		stringifyVars:  make(map[string]*hir.Expr),
		deadStringify:  make(map[string]bool),
		predeclared:    make(map[string]bool),
		packageVars:    make(map[string]bool),
		batchChains:    make(map[string]*hir.Expr),
		batchArrays:    make(map[string]bool),
		literalVars:    make(map[string]string),
		exportNames:    make(map[string]string),
		wrapperSuffix:  make(map[string]int),
	}
	e.numericSymbols = shapes.Numeric
	e.arraySymbols = shapes.Array
	e.stringSymbols = shapes.String
	e.numericMethods = shape.DetectNumericMethods(p.HIR)
	e.propertySlots = shape.DetectPropertySlots(p.HIR)
	e.methodFuncs = shape.DetectMethodFunctions(p.HIR, func(class *hir.Decl, member string) string {
		return e.methodValueName(class, member)
	})
	pkg := "main"
	if p.Library {
		pkg = p.Package
		if pkg == "" {
			pkg = "generated"
		}
	}
	e.line("// Code generated by ts2go. DO NOT EDIT.")
	e.line("package %s", pkg)
	e.line("")
	e.line("import (")
	if !p.Library {
		e.line("\"os\"")
	}
	e.line("\"%s\"", runtimePath)
	if p.Library && p.HostImport != "" {
		e.line("%s \"%s\"", e.hostAlias, p.HostImport)
	}
	e.line(")")
	e.line("")
	if p.Library && p.SourceHash != "" {
		e.line("// SourceHash is the SHA-256 of the TypeScript inputs; regenerate when it changes.")
		e.line("const SourceHash = %q", p.SourceHash)
		e.line("")
		e.line("// RuntimeVersion identifies the generated Go runtime ABI.")
		e.line("const RuntimeVersion = %q", runtimeVersion)
		e.line("")
	}
	if p.Library && p.HostABI != "" {
		e.line("// HostABI identifies the host-call contract required by this artifact.")
		e.line("// Each declared host function f lowers to %s.F(args ...tsgo.Value) tsgo.Value.", e.hostAlias)
		e.line("// The host may invoke callbacks only while the initiating call is active;")
		e.line("// cancellation follows the declaration in the host contract.")
		e.line("// Host diagnostics: TSG6001 undeclared call, TSG6002 malformed declaration,")
		e.line("// TSG6003 ABI mismatch, TSG6004 unsupported call context or cancellation.")
		e.line("const HostABI = %q", p.HostABI)
		e.line("")
		e.line("// HostABIVersion is the stable fingerprint of HostABI. A host package")
		e.line("// declares %s uint64 with the same value; a mismatch is a compile error.", hostABIVersionName)
		e.line("const HostABIVersion uint64 = %d", abiVersion(p.HostABI))
		e.line("")
		if p.HostImport != "" {
			e.line("// Compile-time host ABI compatibility assertion: index 0 is valid only")
			e.line("// when the fingerprint bits agree. Any mismatch yields a compile error.")
			e.line("var _ = [1]struct{}{}[int64(HostABIVersion ^ %s.%s)]", e.hostAlias, hostABIVersionName)
			e.line("")
		}
	}
	if problems := validateEmittedHostCalls(p); problems.HasErrors() {
		for _, problem := range problems {
			e.line("// %s: %s", problem.Code, problem.Message)
		}
		return nil, nil, fmt.Errorf("generated host calls: %w", problems)
	}

	texts := make([]string, 0, len(e.literalVars))
	for text := range e.literalVars {
		texts = append(texts, text)
	}
	sort.Strings(texts)
	for _, text := range texts {
		e.line("var %s tsgo.Value", e.literalVars[text])
	}
	if len(texts) > 0 {
		e.line("")
	}
	for _, f := range p.HIR.Files {
		e.emitFileDeclarations(f)
	}

	e.emitLiteralInits()
	e.emitInitializers()
	if !p.Library {
		e.emitMain()
	} else {
		e.emitLibraryWrappers()
	}
	e.emitHelpers()

	src := []byte(e.out.String())
	formatted, err := format.Source(src)
	if err != nil {
		return nil, nil, fmt.Errorf("format generated Go: %w\n%s", err, src)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", formatted, parser.AllErrors); err != nil {
		return nil, nil, fmt.Errorf("parse generated Go: %w", err)
	}
	return formatted, e.spans, nil
}

// validateEmittedHostCalls checks that every host call in generated code has
// an ambient declaration. TSG6002 and TSG6004 are enforced by
// lower.ValidateHostDeclarations using the configured host contract; TSG6003
// is enforced by the ABI assertion above.
func validateEmittedHostCalls(p *mir.Program) diag.Bag {
	var bag diag.Bag
	if p == nil || p.HIR == nil {
		return bag
	}
	declared := make(map[string]bool)
	for _, f := range p.HIR.Files {
		for _, s := range f.Statements {
			if s == nil || s.Decl == nil || !s.Decl.Ambient {
				continue
			}
			name := s.Decl.Name
			if strings.HasPrefix(name, "__ts2goHost_") {
				declared[strings.TrimPrefix(name, "__ts2goHost_")] = true
			}
		}
	}
	for _, f := range p.HIR.Files {
		for _, s := range f.Statements {
			walkEmittedHostCalls(s, func(e *hir.Expr) {
				if e.HostCall != "" && !declared[e.HostCall] {
					bag.Add("TSG6001", e.Span, "generated host call %q has no ambient declaration", e.HostCall)
				}
			})
		}
	}
	return bag
}

func walkEmittedHostCalls(s *hir.Stmt, visit func(*hir.Expr)) {
	if s == nil {
		return
	}
	for _, d := range append([]*hir.Decl{s.Decl}, s.Decls...) {
		walkEmittedHostCallDecl(d, visit)
	}
	var nested []*hir.Expr
	if s.Init != nil {
		nested = append(nested, s.Init.Expr)
		nested = append(nested, s.Init.Assignments...)
	}
	if s.ForOfInit != nil {
		nested = append(nested, s.ForOfInit.Expr)
		nested = append(nested, s.ForOfInit.Assignments...)
	}
	for _, expr := range append([]*hir.Expr{s.Expr, s.Condition, s.Update, s.Right}, nested...) {
		walkEmittedHostCallExpr(expr, visit)
	}
	for _, expr := range s.Assignments {
		walkEmittedHostCallExpr(expr, visit)
	}
	for _, b := range []*hir.Block{s.Body, s.Else, s.Try, s.Finally} {
		walkEmittedHostCallsBlock(b, visit)
	}
	if s.Catch != nil {
		walkEmittedHostCallsBlock(s.Catch.Body, visit)
	}
	for _, c := range s.Clauses {
		walkEmittedHostCallExpr(c.Expression, visit)
		walkEmittedHostCallsBlock(c.Body, visit)
	}
}

func walkEmittedHostCallDecl(d *hir.Decl, visit func(*hir.Expr)) {
	if d == nil {
		return
	}
	walkEmittedHostCallExpr(d.Init, visit)
	for _, p := range d.Params {
		walkEmittedHostCallExpr(p.Init, visit)
	}
	walkEmittedHostCallsBlock(d.Body, visit)
	for _, m := range d.Members {
		walkEmittedHostCallDecl(m, visit)
	}
	for _, v := range d.Values {
		walkEmittedHostCallExpr(v.Value, visit)
	}
}

func walkEmittedHostCallsBlock(b *hir.Block, visit func(*hir.Expr)) {
	if b == nil {
		return
	}
	for _, s := range b.Statements {
		walkEmittedHostCalls(s, visit)
	}
}

func walkEmittedHostCallExpr(e *hir.Expr, visit func(*hir.Expr)) {
	if e == nil {
		return
	}
	if e.HostCall != "" {
		visit(e)
	}
	for _, child := range []*hir.Expr{e.Left, e.Right, e.Operand, e.Object, e.Computed, e.Callee, e.Condition, e.WhenTrue, e.WhenFalse} {
		walkEmittedHostCallExpr(child, visit)
	}
	for _, a := range e.Args {
		walkEmittedHostCallExpr(a, visit)
	}
	for _, item := range e.Elements {
		walkEmittedHostCallExpr(item, visit)
	}
	for _, prop := range e.Props {
		walkEmittedHostCallExpr(prop.Value, visit)
	}
	for _, p := range e.Params {
		walkEmittedHostCallExpr(p.Init, visit)
	}
	walkEmittedHostCallsBlock(e.Body, visit)
}

// ScalarKind describes a TypeScript scalar shape supported by a typed wrapper.
type ScalarKind string

const (
	ScalarNumber  ScalarKind = "number"
	ScalarString  ScalarKind = "string"
	ScalarBoolean ScalarKind = "boolean"
	ScalarVoid    ScalarKind = "void"
	ScalarValue   ScalarKind = "value"
)

// ScalarShape maps a TypeScript type string to a supported Go ABI type. It
// accepts union-free primitive types, the opaque value types `any`/`unknown`
// (which map losslessly to tsgo.Value), and `Promise<T>` for async exports.
func ScalarShape(tsType string) (ScalarKind, bool) {
	t := strings.TrimSpace(tsType)
	if strings.HasPrefix(t, "Promise<") && strings.HasSuffix(t, ">") {
		t = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(t, "Promise<"), ">"))
	}
	switch t {
	case "number":
		return ScalarNumber, true
	case "string":
		return ScalarString, true
	case "boolean":
		return ScalarBoolean, true
	case "void", "undefined", "null":
		return ScalarVoid, true
	case "any", "unknown":
		// Opaque value types map losslessly to the runtime's native tsgo.Value:
		// the typed wrapper passes them through unchanged (identity in both
		// directions), so no information is lost. Admissibility rule recorded in
		// docs/contract.md (typed-wrapper ABI).
		return ScalarValue, true
	}
	return "", false
}

func (k ScalarKind) goType() string {
	switch k {
	case ScalarNumber:
		return "float64"
	case ScalarString:
		return "string"
	case ScalarBoolean:
		return "bool"
	case ScalarVoid:
		return ""
	default:
		return "tsgo.Value"
	}
}

func (k ScalarKind) convert(value string) string {
	switch k {
	case ScalarNumber:
		return value + ".ToNumber()"
	case ScalarString:
		return value + ".GoString()"
	case ScalarBoolean:
		return value + ".ToBoolean()"
	default:
		return value
	}
}

func wrapArg(kind ScalarKind, arg string) string {
	switch kind {
	case ScalarNumber:
		return "tsgo.Number(" + arg + ")"
	case ScalarString:
		return "tsgo.String(" + arg + ")"
	case ScalarBoolean:
		return "tsgo.Bool(" + arg + ")"
	default:
		return arg
	}
}

func exportKey(d *hir.Decl) string {
	if d.Symbol != "" {
		return d.Symbol
	}
	return fmt.Sprintf("%p", d)
}

func (e *emitter) exportName(d *hir.Decl) string {
	key := exportKey(d)
	if name := e.exportNames[key]; name != "" {
		return name
	}
	base := exportedGoName(e.p.HIR.ExportName(d))
	name := base
	for i := 2; e.exportNames[name] != "" || e.reservedExport(name); {
		name = fmt.Sprintf("%s%d", base, i)
		i++
	}
	e.exportNames[key] = name
	return name
}

func (e *emitter) reservedExport(name string) bool {
	if name == "SourceHash" || name == "RuntimeVersion" || name == "HostABI" || name == "HostABIVersion" || name == hostABIVersionName || name == "New" {
		return true
	}
	if e.hostAlias != "" && name == e.hostAlias {
		return true
	}
	return false
}

// typedSignature reports a typed specialization for an exported function:
// every parameter and the return type must map to a supported Go ABI type
// (scalar or opaque tsgo.Value), and no parameter may be rest, optional, or
// initialized.
func typedSignature(d *hir.Decl) ([]ScalarKind, ScalarKind, bool) {
	kinds := make([]ScalarKind, 0, len(d.Params))
	for _, p := range d.Params {
		if p == nil || p.Rest || p.Optional || p.Init != nil {
			return nil, ScalarValue, false
		}
		kind, ok := ScalarShape(p.Type)
		if !ok {
			return nil, ScalarValue, false
		}
		kinds = append(kinds, kind)
	}
	returnType := d.Type
	if arrow := strings.LastIndex(returnType, "=>"); arrow >= 0 {
		returnType = strings.TrimSpace(returnType[arrow+2:])
	}
	ret, ok := ScalarShape(returnType)
	if !ok {
		return nil, ScalarValue, false
	}
	return kinds, ret, true
}

// emitLibraryWrappers emits exported Go functions for TypeScript exports so a
// consuming Go package can call generated entry points directly. The stable
// variadic tsgo.Value wrapper is always present; exports whose TS signature
// maps to a supported Go ABI type (scalar or opaque value) also receive a
// typed, stable-suffixed wrapper.
func (e *emitter) emitLibraryWrappers() {
	exports := e.p.HIR.ExportedFunctions()
	// Reserve all names first so collisions are resolved deterministically,
	// independent of declaration order.
	names := make([]string, 0, len(exports))
	for _, d := range exports {
		names = append(names, e.exportName(d))
	}
	used := make(map[string]bool, len(names))
	for i, d := range exports {
		name := names[i]
		for used[name] {
			name += "_"
		}
		used[name] = true
		e.exportNames[exportKey(d)] = name
		e.emitVariadicWrapper(d, name)
		params, ret, ok := typedSignature(d)
		if !ok {
			continue
		}
		e.emitTypedWrapper(d, name, params, ret, used)
	}
}

func (e *emitter) emitVariadicWrapper(d *hir.Decl, name string) {
	target := e.valueName(d.Symbol, d.Name)
	e.line("// %s calls the exported TypeScript function %s with JavaScript values.", name, d.Name)
	e.line("func %s(args ...tsgo.Value) tsgo.Value {", name)
	e.indent++
	e.line("return tsgo.Call(%s, args...)", target)
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) emitTypedWrapper(d *hir.Decl, base string, params []ScalarKind, ret ScalarKind, used map[string]bool) {
	name := base + "Typed"
	for used[name] {
		name += "_"
	}
	used[name] = true
	args := make([]string, 0, len(params))
	callArgs := make([]string, 0, len(params))
	for i, kind := range params {
		arg := fmt.Sprintf("arg%d", i)
		args = append(args, arg+" "+kind.goType())
		callArgs = append(callArgs, wrapArg(kind, arg))
	}
	signature := strings.Join(args, ", ")
	returnType := ret.goType()
	paramsText := signature
	resultText := ""
	if returnType != "" {
		if paramsText != "" {
			paramsText += " "
		}
		resultText = " " + returnType
	}
	e.line("// %s is the typed specialization of %s.", name, base)
	e.line("func %s(%s)%s {", name, paramsText, resultText)
	e.indent++
	if returnType != "" {
		e.line("%s := %s(%s)", "result", base, strings.Join(callArgs, ", "))
		e.line("return %s", ret.convert("result"))
	} else {
		e.line("result := %s(%s)", base, strings.Join(callArgs, ", "))
		e.line("_ = result")
	}
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) line(format string, args ...any) {
	if e.indent > 0 && format != "" {
		e.out.WriteString(strings.Repeat("\t", e.indent))
	}
	if format == "" {
		e.out.WriteString("\n")
		return
	}
	e.out.WriteString(fmt.Sprintf(format, args...))
	e.out.WriteByte('\n')
}

func (e *emitter) loc(span source.Span) {
	if span.File == "" || span.Line <= 0 {
		return
	}
	path := filepath.ToSlash(span.File)
	column := span.Column
	if column <= 0 {
		column = 1
	}
	e.line("//line %s:%d:%d", path, span.Line, column)
	e.spans[spanKey(span.File, span.Line, column)] = span
}

func (e *emitter) unique(prefix string) string {
	e.tmp++
	return fmt.Sprintf("__ts2go_%s%d", prefix, e.tmp)
}

func (e *emitter) registerLabel(name string) int {
	if id, ok := e.labels[name]; ok {
		return id
	}
	id := len(e.labels) + 1
	e.labels[name] = id
	e.labelNames[id] = name
	return id
}

// pushActiveLabel records that the label's `label:` line has been emitted and
// is open; it returns the previous stack snapshot so the caller can restore it
// after the labeled block finishes. Restoring a snapshot (rather than popping a
// single entry) keeps the stack correct even if the body emitted nested labels.
func (e *emitter) pushActiveLabel(name string) []string {
	saved := e.activeLabels
	if name != "" {
		e.activeLabels = append(append([]string{}, saved...), name)
	}
	return saved
}

func (e *emitter) popActiveLabels(saved []string) { e.activeLabels = saved }

func (e *emitter) valueName(symbol, fallback string) string {
	if symbol != "" {
		if name := e.p.Name(symbol, ""); name != "" {
			return name
		}
	}
	name := sanitizeGo(fallback)
	if name == "" {
		name = "value"
	}
	return name
}

func sanitizeGo(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func (e *emitter) emitFileDeclarations(f *hir.File) {
	for _, stmt := range f.Statements {
		switch stmt.Kind {
		case hir.StmtFunction:
			if stmt.Decl != nil && !stmt.Decl.Ambient && (stmt.Decl.Name != "" || stmt.Decl.Symbol != "") {
				e.line("var %s tsgo.Value", e.valueName(stmt.Decl.Symbol, stmt.Decl.Name))
			}
			e.emitFunctionDeclaration(stmt.Decl, false)
		case hir.StmtClass:
			e.emitClassDeclaration(stmt.Decl)
		case hir.StmtEnum, hir.StmtVariable:
			decls := stmt.Decls
			if len(decls) == 0 && stmt.Decl != nil {
				decls = []*hir.Decl{stmt.Decl}
			}
			for _, d := range decls {
				if d == nil || d.Name == "" {
					continue
				}
				name := e.valueName(d.Symbol, d.Name)
				e.line("var %s %s", name, e.goValueType(d.Symbol))
				e.packageVars[name] = true
			}
		}
	}
}

func (e *emitter) emitFunctionDeclaration(d *hir.Decl, nested bool) {
	name := e.valueName(d.Symbol, d.Name)
	fn := name + "__fn"
	if d.Ambient {
		return
	}
	if e.numericFuncs[d.Symbol] {
		e.emitNumericFunctionDeclaration(d)
		e.withFunctionScope(func() {
			args := make([]string, 0, len(d.Params))
			for i := range d.Params {
				args = append(args, fmt.Sprintf("tsgo.Num(tsgo.Arg(args, %d))", i))
			}
			if !nested {
				e.loc(d.Span)
				e.line("func %s(args ...tsgo.Value) tsgo.Value {", fn)
			} else {
				e.line("%s := tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", name)
			}
			e.indent++
			e.line("return tsgo.Number(%s__num(%s))", name, strings.Join(args, ", "))
			e.indent--
			if !nested {
				e.line("}")
			} else {
				e.line("})")
			}
			e.line("")
		})
		return
	}
	e.detectChainBatch(d.Body)
	e.markDeadStringify(d.Body)
	e.withFunctionScope(func() {
		if !nested {
			e.loc(d.Span)
			e.line("func %s(args ...tsgo.Value) tsgo.Value {", fn)
			e.indent++
			e.bindParams(d.Params)
			e.emitChainBatchDecl()
			if d.Async {
				e.emitAsyncFunctionBody(d.Body)
			} else {
				e.emitBlock(d.Body)
				e.line("return tsgo.Undefined")
			}
			e.indent--
			e.line("}")
			e.line("")
			return
		}
		e.line("%s := tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", name)
		e.indent++
		e.bindParams(d.Params)
		e.emitChainBatchDecl()
		if d.Async {
			e.emitAsyncFunctionBody(d.Body)
		} else {
			e.emitBlock(d.Body)
			e.line("return tsgo.Undefined")
		}
		e.indent--
		e.line("})")
	})
}

// emitAsyncFunctionBody wraps an async body in a promise and emits its
// statements in continuation-passing form.
func (e *emitter) emitAsyncFunctionBody(body *hir.Block) {
	if e.profile == mir.ProfileStatic {
		e.emitAsyncGoroutineBody(body)
		return
	}
	g := newAsyncGen(e, false)
	e.line("return tsgo.AsyncStart(func(%s, %s func(tsgo.Value)) tsgo.Value {", g.resolve, g.reject)
	e.indent++
	g.declareThrow()
	g.blockOf(body, g.complete)
	e.line("return tsgo.Undefined")
	e.indent--
	e.line("})")
}

// emitAsyncGoroutineBody emits an async body for the ProfileStatic path: the
// body becomes a plain Go closure with NATIVE locals that the runtime runs on
// its own goroutine (runtime/tsgo/goroutine_async.go), and the promise it
// settles stays a boxed tsgo.Value so .then / Promise.all / PromiseReject keep
// working unchanged.
//
// Every `await` lowers to tsgo.AwaitG, a blocking call that registers a
// microtask reaction and then receives the settled value. Blocking is safe here
// precisely because the body owns a goroutine: the program boundary keeps
// draining the microtask queue that fires the reaction.
func (e *emitter) emitAsyncGoroutineBody(body *hir.Block) {
	e.goroutineAsync = true
	e.line("return tsgo.AsyncBodyG(func() tsgo.Value {")
	e.indent++
	e.inFunc = true
	e.control = nil
	e.breakLabel, e.contLabel = "", ""
	e.emitBlock(body)
	e.inFunc = false
	e.line("return tsgo.Undefined")
	e.indent--
	e.line("})")
}

func (e *emitter) arrayInitExpr(n *hir.Expr) string {
	if n != nil && n.Kind == hir.ExprCall && n.Callee != nil && n.Callee.Kind == hir.ExprMember &&
		n.Callee.Name == "split" && len(n.Args) > 0 && n.Callee.Object != nil {
		return fmt.Sprintf("tsgo.StringSplitCharsRaw(%s, %s)", e.expr(n.Callee.Object), e.expr(n.Args[0]))
	}
	if n != nil && n.Kind == hir.ExprArray {
		if len(n.Elements) == 0 {
			return "tsgo.NewArrayValue()"
		}
		args := make([]string, 0, len(n.Elements))
		for _, item := range n.Elements {
			args = append(args, e.expr(item))
		}
		return "tsgo.NewArrayRaw(" + strings.Join(args, ", ") + ")"
	}
	return "tsgo.NewArrayValue()"
}

func (e *emitter) goValueType(symbol string) string {
	if e.numericSymbols[symbol] {
		return "float64"
	}
	if e.arraySymbols[symbol] {
		return "*tsgo.Array"
	}
	return "tsgo.Value"
}

func (e *emitter) bindParams(params []*hir.Param) {
	for i, p := range params {
		name := e.valueName(p.Symbol, p.Name)
		decl := ":="
		if e.predeclared[name] {
			decl = "="
		}
		line := fmt.Sprintf("%s %s tsgo.Arg(args, %d)", name, decl, i)
		if p.Rest {
			line = fmt.Sprintf("%s %s tsgo.ArrayFromValues(args[%d:])", name, decl, i)
		} else if e.numericSymbols[p.Symbol] {
			line = fmt.Sprintf("%s %s tsgo.Num(tsgo.Arg(args, %d))", name, decl, i)
		} else if p.Init != nil {
			line = fmt.Sprintf("%s %s tsgo.Arg(args, %d); if tsgo.StrictEqual(%s, tsgo.Undefined) { %s = %s }", name, decl, i, name, name, e.expr(p.Init))
		}
		e.line("%s", line)
		// Go rejects unused locals; parameters may be unused in TypeScript.
		e.line("_ = %s", name)
	}
}

func (e *emitter) classValueName(d *hir.Decl) string {
	return e.valueName(d.Symbol, d.Name)
}

func (e *emitter) methodValueName(class *hir.Decl, method string) string {
	return e.classValueName(class) + "__" + sanitizeGo(method)
}

func (e *emitter) emitClassDeclaration(d *hir.Decl) {
	classVar := e.classValueName(d)
	ctor := classVar + "__ctor"
	e.line("var %s tsgo.Value", classVar)
	e.line("func %s(args ...tsgo.Value) tsgo.Value {", ctor)
	e.indent++
	e.line("this := tsgo.NewObject()")
	e.line("tsgo.SetConstructor(this, %s)", classVar)
	for _, m := range d.Members {
		switch m.Kind {
		case hir.DeclProperty:
			if slot, ok := e.propertySlots[m.Symbol]; ok {
				e.line("tsgo.SetNumField(this, %d, %s, %s)", slot, strconv.Quote(m.Name), e.numExpr(m.Init))
				continue
			}
			value := "tsgo.Undefined"
			if m.Init != nil {
				value = e.expr(m.Init)
			}
			e.line("tsgo.Set(this, tsgo.String(%s), %s)", strconv.Quote(m.Name), value)
		case hir.DeclMethod:
			mv := e.methodValueName(d, m.Name)
			e.line("tsgo.Set(this, tsgo.String(%s), %s)", strconv.Quote(m.Name), mv)
		}
	}
	for _, m := range d.Members {
		if m.Kind != hir.DeclMethod || m.Name != "constructor" {
			continue
		}
		e.line("_ = %s(this, args...)", e.methodValueName(d, "constructor")+"__fn")
	}
	e.line("return this")
	e.indent--
	e.line("}")
	e.line("")

	for _, m := range d.Members {
		if m.Kind != hir.DeclMethod {
			continue
		}
		mv := e.methodValueName(d, m.Name)
		fn := mv + "__fn"
		e.loc(m.Span)
		e.line("func %s(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", fn)
		e.indent++
		e.bindParams(m.Params)
		if m.Async {
			e.emitAsyncFunctionBody(m.Body)
		} else {
			e.emitBlock(m.Body)
			e.line("return tsgo.Undefined")
		}
		e.indent--
		e.line("}")
		e.line("")
		e.line("var %s = tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", mv)
		e.indent++
		e.line("return %s(this, args...)", fn)
		e.indent--
		e.line("})")
		e.line("")
		if e.numericMethods[d.Name+"."+m.Name] && !m.Async {
			e.emitNumericMethodDeclaration(d, m)
			e.line("")
		}
	}
}

func (e *emitter) emitInitializers() {
	e.line("func init() {")
	e.indent++
	for _, f := range e.p.HIR.Files {
		for _, stmt := range f.Statements {
			switch stmt.Kind {
			case hir.StmtFunction:
				if stmt.Decl == nil || stmt.Decl.Ambient {
					continue
				}
				name := e.valueName(stmt.Decl.Symbol, stmt.Decl.Name)
				e.loc(stmt.Decl.Span)
				e.line("%s = tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", name)
				e.indent++
				e.line("return %s__fn(args...)", name)
				e.indent--
				e.line("})")
			case hir.StmtClass:
				if stmt.Decl == nil {
					continue
				}
				// Assign the class value object so `instanceof` can resolve
				// membership. The emitted ctor closure captures this variable by
				// reference, so it observes the assignment made here.
				classVar := e.classValueName(stmt.Decl)
				ctor := classVar + "__ctor"
				e.loc(stmt.Decl.Span)
				e.line("%s = tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {", classVar)
				e.indent++
				e.line("return %s(args...)", ctor)
				e.indent--
				e.line("})")
			case hir.StmtVariable:
				if e.p.AsyncEntry {
					// Initializers run inside the async program entry instead.
					continue
				}
				for _, d := range stmt.Decls {
					name := e.valueName(d.Symbol, d.Name)
					value := "tsgo.Undefined"
					if e.numericSymbols[d.Symbol] {
						value = e.numExpr(d.Init)
					} else if e.arraySymbols[d.Symbol] {
						value = e.arrayInitExpr(d.Init)
					} else if d.Init != nil {
						value = e.expr(d.Init)
					}
					e.loc(d.Span)
					e.line("%s = %s", name, value)
				}
			case hir.StmtEnum:
				if stmt.Decl == nil {
					continue
				}
				name := e.valueName(stmt.Decl.Symbol, stmt.Decl.Name)
				e.loc(stmt.Decl.Span)
				e.line("%s = func() tsgo.Value {", name)
				e.indent++
				e.line("o := tsgo.NewObject()")
				next := 0
				for _, v := range stmt.Decl.Values {
					value := fmt.Sprintf("tsgo.Number(%d)", next)
					if v.Value != nil {
						value = e.expr(v.Value)
					}
					e.line("tsgo.Set(o, tsgo.String(%s), %s)", strconv.Quote(v.Name), value)
					next++
				}
				e.line("return o")
				e.indent--
				e.line("}()")
			}
		}
	}
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) emitMain() {
	e.line("func main() {")
	e.indent++
	if e.profile == mir.ProfileStatic && (e.p.AsyncEntry || e.goroutineAsync) {
		e.emitMainGoroutine()
		return
	}
	if e.p.AsyncEntry {
		g := newAsyncGen(e, true)
		e.line("if code := tsgo.AsyncMain(func(%s, %s func(tsgo.Value)) tsgo.Value {", g.resolve, g.reject)
		e.indent++
		g.declareThrow()
		var stmts []*hir.Stmt
		for _, f := range e.p.HIR.Files {
			for _, stmt := range f.Statements {
				switch stmt.Kind {
				case hir.StmtVariable, hir.StmtExpression, hir.StmtIf, hir.StmtWhile, hir.StmtDoWhile,
					hir.StmtFor, hir.StmtForOf, hir.StmtTry, hir.StmtSwitch, hir.StmtThrow,
					hir.StmtReturn, hir.StmtImport:
					stmts = append(stmts, stmt)
				}
			}
		}
		g.block(stmts, g.complete)
		e.line("return tsgo.Undefined")
		e.indent--
		e.line("}); code != 0 {")
		e.indent++
		e.line("os.Exit(code)")
		e.indent--
		e.line("}")
		e.line("tsgo.DrainTimerTurns(-1)")
		e.line("tsgo.RunMicrotasks()")
		e.indent--
		e.line("}")
		e.line("")
		return
	}
	e.line("if code := tsgo.Main(func() tsgo.Value {")
	e.indent++
	e.inEntry = true
	for _, f := range e.p.HIR.Files {
		for _, stmt := range f.Statements {
			switch stmt.Kind {
			case hir.StmtExpression, hir.StmtIf, hir.StmtWhile, hir.StmtDoWhile, hir.StmtFor, hir.StmtSwitch, hir.StmtThrow, hir.StmtReturn, hir.StmtImport:
				e.statement(stmt)
			case hir.StmtVariable:
				for _, assignment := range stmt.Assignments {
					e.loc(assignment.Span)
					e.line("_ = %s", e.expr(assignment))
				}
			}
		}
	}
	e.inEntry = false
	e.line("tsgo.RunMicrotasks()")
	e.line("tsgo.DrainTimerTurns(-1)")
	e.line("tsgo.RunMicrotasks()")
	e.line("return tsgo.Undefined")
	e.indent--
	e.line("}); code != 0 {")
	e.indent++
	e.line("os.Exit(code)")
	e.indent--
	e.line("}")
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) emitHelpers() {
	e.line("func __ts2go_unused(v tsgo.Value) {}")
}

// emitMainGoroutine emits the program boundary for the ProfileStatic path: the
// whole program body runs on one goroutine while tsgo.AsyncMainG drains the
// microtask queue that its awaits register reactions on. The drain terminates
// once that goroutine (and every body it spawned) has finished and the queue is
// empty, so timers still get their turn afterwards exactly as in the legacy
// entry.
func (e *emitter) emitMainGoroutine() {
	e.line("if code := tsgo.AsyncMainG(func() tsgo.Value {")
	e.indent++
	e.inEntry = true
	for _, f := range e.p.HIR.Files {
		for _, stmt := range f.Statements {
			// e.statement covers every statement shape (including the variable
			// declarations emitInitializers deliberately skips for an async
			// entry) and, unlike the legacy entry, needs no continuation walk.
			e.statement(stmt)
		}
	}
	e.inEntry = false
	e.line("return tsgo.Undefined")
	e.indent--
	e.line("}); code != 0 {")
	e.indent++
	e.line("os.Exit(code)")
	e.indent--
	e.line("}")
	e.line("tsgo.DrainTimerTurns(-1)")
	e.line("tsgo.RunMicrotasks()")
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) emitBlock(b *hir.Block) {
	if b == nil {
		return
	}
	previous := e.predeclared
	declared := make(map[string]bool, len(previous)+len(b.Statements))
	for name := range previous {
		declared[name] = true
	}
	e.predeclared = declared
	local := make(map[string]bool, len(b.Statements))
	for _, s := range b.Statements {
		if s == nil || s.Kind != hir.StmtVariable {
			continue
		}
		for _, d := range s.Decls {
			if d == nil || d.Name == "" {
				continue
			}
			name := e.valueName(d.Symbol, d.Name)
			if local[name] {
				continue
			}
			e.line("var %s %s", name, e.goValueType(d.Symbol))
			local[name] = true
			declared[name] = true
		}
	}
	for _, s := range b.Statements {
		e.statement(s)
	}
	e.predeclared = previous
}

func (e *emitter) statement(s *hir.Stmt) {
	if s == nil {
		return
	}
	e.loc(s.Span)
	switch s.Kind {
	case hir.StmtVariable:
		for _, d := range s.Decls {
			name := e.valueName(d.Symbol, d.Name)
			if e.numericSymbols[d.Symbol] {
				e.line("%s = %s", name, e.numExpr(d.Init))
				continue
			}
			if e.arraySymbols[d.Symbol] {
				e.line("%s = %s", name, e.arrayInitExpr(d.Init))
				continue
			}
			value := "tsgo.Undefined"
			if init := e.batchChains[d.Symbol]; init != nil {
				input, cb1Expr, cb2Expr, ok := e.chain2Parts(init)
				if ok {
					cb1, _ := e.numericCallbackExpr(cb1Expr)
					cb2, _ := e.numericCallbackExpr(cb2Expr)
					value = fmt.Sprintf("tsgo.ChainBatchAdd(%s, %s, %s, %s)", e.chainBatchVar,
						e.numExpr(input), cb1, cb2)
				}
			}
			if value == "tsgo.Undefined" && d.Init != nil {
				if isJSONStringifyCall(d.Init) && len(d.Init.Args) == 1 {
					e.stringifyVars[d.Symbol] = d.Init
				}
				if !e.deadStringify[d.Symbol] {
					value = e.expr(d.Init)
				}
			}
			if e.predeclared[name] {
				e.line("%s = %s", name, value)
			} else {
				e.line("%s := %s", name, value)
			}
			if e.batchChains[d.Symbol] != nil {
				e.line("_ = %s", name)
			}
		}
		for _, assignment := range s.Assignments {
			e.loc(assignment.Span)
			e.line("_ = %s", e.expr(assignment))
		}
	case hir.StmtFunction:
		if s.Decl == nil {
			return
		}
		e.emitFunctionDeclaration(s.Decl, true)
	case hir.StmtExpression:
		if s.Expr != nil && s.Expr.Kind == hir.JSAssign && s.Expr.Left != nil &&
			s.Expr.Left.Kind == hir.ExprMember && s.Expr.Left.Object != nil &&
			s.Expr.Left.Object.Kind == hir.ExprIdentifier && e.batchArrays[s.Expr.Left.Object.Symbol] &&
			s.Expr.Right != nil && s.Expr.Right.Kind == hir.ExprIdentifier &&
			e.batchChains[s.Expr.Right.Symbol] != nil {
			return
		}
		fastAssign := false
		if s.Expr != nil && s.Expr.Kind == hir.JSAssign && s.Expr.Left != nil {
			left := s.Expr.Left
			fastAssign = left.Kind == hir.ExprIdentifier && e.numericSymbols[left.Symbol]
			if left.Kind == hir.ExprMember && left.Computed == nil {
				_, fastAssign = e.propertySlots[left.Symbol]
			}
			if left.Kind == hir.ExprMember && left.Computed != nil && left.Object != nil && isNumericType(left.Computed.Type) &&
				left.Object.Kind == hir.ExprIdentifier && e.arraySymbols[left.Object.Symbol] {
				fastAssign = true
			}
		}
		if fastAssign {
			e.line("%s", e.numStmtExpr(s.Expr))
		} else if s.Expr.Kind == hir.JSAssign && s.Expr.Left != nil && s.Expr.Left.Kind == hir.ExprIdentifier {
			e.line("%s = %s", e.expr(s.Expr.Left), e.expr(s.Expr.Right))
		} else {
			e.line("_ = %s", e.expr(s.Expr))
		}
	case hir.StmtReturn:
		value := "tsgo.Undefined"
		if s.Expr != nil {
			value = e.expr(s.Expr)
		}
		e.emitReturn(value)
	case hir.StmtThrow:
		e.emitThrow(e.expr(s.Expr))
	case hir.StmtIf:
		cond := fmt.Sprintf("tsgo.Truthy(%s)", e.expr(s.Condition))
		if e.numericSafe(s.Condition) {
			cond = e.boolExpr(s.Condition)
		}
		e.line("if %s {", cond)
		e.indent++
		e.emitBlock(s.Body)
		e.indent--
		if s.Else != nil {
			e.line("} else {")
			e.indent++
			e.emitBlock(s.Else)
			e.indent--
		}
		e.line("}")
	case hir.StmtWhile:
		restoreHoists := e.hoistLoopFunctions(s)
		label := ""
		if blockNeedsLabels(s.Body) {
			label = e.unique("loop")
			e.registerLabel(label)
			e.line("%s:", label)
		}
		activeSaved := e.pushActiveLabel(label)
		e.line("for tsgo.Truthy(%s) {", e.expr(s.Condition))
		e.indent++
		oldBreak, oldCont, oldLoop := e.breakLabel, e.contLabel, e.loopControl
		e.breakLabel, e.contLabel = label, label
		e.loopControl = e.control
		e.emitBlock(s.Body)
		e.breakLabel, e.contLabel = oldBreak, oldCont
		e.loopControl = oldLoop
		e.indent--
		e.line("}")
		e.popActiveLabels(activeSaved)
		restoreHoists()
	case hir.StmtDoWhile:
		restoreHoists := e.hoistLoopFunctions(s)
		label := ""
		if blockNeedsLabels(s.Body) {
			label = e.unique("loop")
			e.registerLabel(label)
			e.line("%s:", label)
		}
		activeSaved := e.pushActiveLabel(label)
		e.line("for {")
		e.indent++
		oldBreak, oldCont, oldLoop := e.breakLabel, e.contLabel, e.loopControl
		e.breakLabel, e.contLabel = label, label
		e.loopControl = e.control
		e.emitBlock(s.Body)
		e.line("if !tsgo.Truthy(%s) { break }", e.expr(s.Condition))
		e.breakLabel, e.contLabel = oldBreak, oldCont
		e.loopControl = oldLoop
		e.indent--
		e.line("}")
		e.popActiveLabels(activeSaved)
		restoreHoists()
	case hir.StmtFor:
		restoreHoists := e.hoistLoopFunctions(s)
		fast := s.Condition != nil && e.numericSafe(s.Condition) &&
			s.Update != nil && shape.SafeExpr(s.Update, nil, e.numericSymbols)
		if s.Init != nil {
			switch s.Init.Kind {
			case hir.StmtVariable:
				for _, d := range s.Init.Decls {
					name := e.valueName(d.Symbol, d.Name)
					if fast || e.numericSymbols[d.Symbol] {
						e.line("%s := %s", name, e.numExpr(d.Init))
					} else {
						value := "tsgo.Undefined"
						if d.Init != nil {
							value = e.expr(d.Init)
						}
						e.line("%s := %s", name, value)
					}
				}
			case hir.StmtExpression:
				e.line("_ = %s", e.expr(s.Init.Expr))
			}
		}
		cond := "true"
		if s.Condition != nil {
			if fast {
				cond = e.boolExpr(s.Condition)
			} else {
				cond = fmt.Sprintf("tsgo.Truthy(%s)", e.expr(s.Condition))
			}
		}
		post := ""
		if s.Update != nil {
			if fast {
				post = e.numStmtExpr(s.Update)
			} else {
				post = fmt.Sprintf("_ = func() tsgo.Value { %s; return tsgo.Undefined }()", e.expr(s.Update))
			}
		}
		label := ""
		if blockNeedsLabels(s.Body) {
			label = e.unique("loop")
			e.registerLabel(label)
			e.line("%s:", label)
		}
		activeSaved := e.pushActiveLabel(label)
		e.line("for ; %s; %s {", cond, post)
		e.indent++
		oldBreak, oldCont, oldLoop := e.breakLabel, e.contLabel, e.loopControl
		if label != "" {
			e.breakLabel, e.contLabel = label, label
		}
		e.loopControl = e.control
		e.emitBlock(s.Body)
		e.breakLabel, e.contLabel = oldBreak, oldCont
		e.loopControl = oldLoop
		e.indent--
		e.line("}")
		e.popActiveLabels(activeSaved)
		restoreHoists()
	case hir.StmtSwitch:
		label := ""
		if clausesNeedLabels(s.Clauses) {
			label = e.unique("switch")
			e.registerLabel(label)
			e.line("%s:", label)
		}
		activeSaved := e.pushActiveLabel(label)
		e.line("switch {")
		e.indent++
		oldBreak, oldLoop := e.breakLabel, e.loopControl
		if label != "" {
			e.breakLabel = label
		}
		e.loopControl = e.control
		for i, c := range s.Clauses {
			if c.Default {
				e.line("default:")
			} else {
				e.line("case tsgo.StrictEqual(%s, %s):", e.expr(s.Expr), e.expr(c.Expression))
			}
			e.indent++
			e.emitBlock(c.Body)
			// JavaScript falls through unless the case exits the switch. Go's
			// final clause cannot fall through, so a trailing case (including a
			// trailing default) simply leaves the switch as JavaScript does.
			if i < len(s.Clauses)-1 && !clauseTerminates(c.Body) {
				e.line("fallthrough")
			}
			e.indent--
		}
		e.indent--
		e.line("}")
		e.popActiveLabels(activeSaved)
		e.breakLabel = oldBreak
		e.loopControl = oldLoop
	case hir.StmtTry:
		e.emitTry(s)
	case hir.StmtForOf:
		e.emitForOf(s)
	case hir.StmtBreak:
		e.emitBreak()
	case hir.StmtContinue:
		e.emitContinue()
	case hir.StmtEmpty:
		e.line("_ = struct{}{}")
	case hir.StmtImport:
		// Static imports are folded into the single generated Go package.
	}
}

func blockNeedsLabels(b *hir.Block) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Statements {
		switch s.Kind {
		case hir.StmtBreak, hir.StmtContinue, hir.StmtTry:
			return true
		case hir.StmtIf:
			if blockNeedsLabels(s.Body) || blockNeedsLabels(s.Else) {
				return true
			}
		case hir.StmtFunction, hir.StmtClass, hir.StmtWhile, hir.StmtDoWhile,
			hir.StmtFor, hir.StmtForOf, hir.StmtSwitch:
			// Nested control statements own their labels.
		}
	}
	return false
}

func clausesNeedLabels(clauses []*hir.CaseClause) bool {
	for _, c := range clauses {
		if blockNeedsLabels(c.Body) {
			return true
		}
	}
	return false
}

func (e *emitter) emitReturn(value string) {
	if e.control != nil {
		e.line("return tsgo.Completion{Kind: tsgo.CompletionReturn, Value: %s}", value)
		return
	}
	e.line("return %s", value)
}

func (e *emitter) emitThrow(value string) {
	if e.control != nil {
		e.line("return tsgo.Completion{Kind: tsgo.CompletionThrow, Value: %s}", value)
		return
	}
	e.line("tsgo.Throw(%s)", value)
	e.line("return tsgo.Undefined")
}

func (e *emitter) emitBreak() {
	if e.loopControl != nil {
		if e.breakLabel != "" {
			e.line("break %s", e.breakLabel)
		} else {
			e.line("break")
		}
		return
	}
	if e.control != nil {
		if e.control.hasBreak {
			e.line("return tsgo.Completion{Kind: tsgo.CompletionBreak, Label: %d}", e.control.breakID)
		} else {
			e.line("return tsgo.Completion{}")
		}
		return
	}
	if e.breakLabel != "" {
		e.line("break %s", e.breakLabel)
	} else {
		e.line("break")
	}
}

func (e *emitter) emitContinue() {
	if e.loopControl != nil {
		if e.contLabel != "" {
			e.line("continue %s", e.contLabel)
		} else {
			e.line("continue")
		}
		return
	}
	if e.control != nil {
		if e.control.hasContinue {
			e.line("return tsgo.Completion{Kind: tsgo.CompletionContinue, Label: %d}", e.control.continueID)
		} else {
			e.line("return tsgo.Completion{}")
		}
		return
	}
	if e.contLabel != "" {
		e.line("continue %s", e.contLabel)
	} else {
		e.line("continue")
	}
}

func (e *emitter) withFunctionScope(fn func()) {
	control, breakLabel, contLabel, loopControl := e.control, e.breakLabel, e.contLabel, e.loopControl
	predeclared := e.predeclared
	e.control, e.breakLabel, e.contLabel, e.loopControl = nil, "", "", nil
	e.predeclared = make(map[string]bool)
	fn()
	e.control, e.breakLabel, e.contLabel, e.loopControl = control, breakLabel, contLabel, loopControl
	e.predeclared = predeclared
}

func (e *emitter) withControl(control *syncControl, fn func()) {
	previous := e.control
	e.control = control
	fn()
	e.control = previous
}

func (e *emitter) emitTry(s *hir.Stmt) {
	control := &syncControl{}
	if e.breakLabel != "" {
		control.breakID = e.registerLabel(e.breakLabel)
		control.hasBreak = true
	}
	if e.contLabel != "" {
		control.continueID = e.registerLabel(e.contLabel)
		control.hasContinue = true
	}

	catchFn := "nil"
	if s.Catch != nil {
		catchFn = e.unique("catch")
		reason := e.unique("reason")
		e.line("%s := func(%s tsgo.Value) tsgo.Completion {", catchFn, reason)
		e.indent++
		e.withControl(control, func() {
			if s.Catch.Binding == "" {
				e.line("_ = %s", reason)
			} else {
				name := e.valueName(s.Catch.Symbol, s.Catch.Binding)
				e.line("%s := %s", name, reason)
				// Go rejects unused locals; the catch binding may be unused in
				// TypeScript (catch (e) { ...never reads e... }).
				e.line("_ = %s", name)
			}
			e.emitBlock(s.Catch.Body)
			e.line("return tsgo.Completion{}")
		})
		e.indent--
		e.line("}")
	}

	finallyFn := "nil"
	if s.Finally != nil {
		finallyFn = e.unique("finally")
		prior := e.unique("prior")
		e.line("%s := func(%s tsgo.Completion) tsgo.Completion {", finallyFn, prior)
		e.indent++
		e.withControl(control, func() {
			e.emitBlock(s.Finally)
			e.line("return %s", prior)
		})
		e.indent--
		e.line("}")
	}

	result := e.unique("completion")
	e.line("%s := tsgo.RunTry(func() tsgo.Completion {", result)
	e.indent++
	e.withControl(control, func() {
		e.emitBlock(s.Try)
		e.line("return tsgo.Completion{}")
	})
	e.indent--
	e.line("}, %s, %s)", catchFn, finallyFn)
	e.emitCompletionDispatch(result)
}

func (e *emitter) emitForOf(s *hir.Stmt) {
	iterator := e.unique("iter")
	result := e.unique("result")
	label := ""
	if blockNeedsLabels(s.Body) {
		label = e.unique("loop")
		e.registerLabel(label)
	}
	e.line("%s := tsgo.NewIterator(%s)", iterator, e.expr(s.Right))
	if label != "" {
		e.line("%s:", label)
	}
	activeSaved := e.pushActiveLabel(label)
	e.line("for {")
	e.indent++
	oldBreak, oldCont, oldLoop := e.breakLabel, e.contLabel, e.loopControl
	if label != "" {
		e.breakLabel, e.contLabel = label, label
	}
	e.loopControl = e.control
	e.line("%s := tsgo.IteratorNext(%s)", result, iterator)
	e.line("if tsgo.IteratorDone(%s) { break }", result)
	// `for await` awaits every yielded value. Only the goroutine-async profile
	// can do that inline: AwaitG blocks, and the legacy CPS profile suspends the
	// whole statement through async.go instead.
	value := "tsgo.IteratorValue(" + result + ")"
	if s.Await && e.profile == mir.ProfileStatic {
		value = "tsgo.AwaitG(" + value + ")"
	}
	e.emitForOfBinding(s.ForOfInit, value)
	e.emitBlock(s.Body)
	e.breakLabel, e.contLabel = oldBreak, oldCont
	e.loopControl = oldLoop
	e.indent--
	e.line("}")
	e.popActiveLabels(activeSaved)
}

func (e *emitter) emitForOfBinding(init *hir.Stmt, value string) {
	if init == nil {
		e.line("_ = %s", value)
		return
	}
	if init.Kind == hir.StmtVariable && len(init.Decls) > 0 {
		for _, d := range init.Decls {
			e.line("%s := tsgo.Undefined", e.valueName(d.Symbol, d.Name))
		}
		first := init.Decls[0]
		e.line("%s = %s", e.valueName(first.Symbol, first.Name), value)
		for _, assignment := range init.Assignments {
			e.loc(assignment.Span)
			e.line("_ = %s", e.expr(assignment))
		}
		return
	}
	if init.Expr != nil {
		e.line("_ = %s", e.expr(init.Expr))
	}
	e.line("_ = %s", value)
}

func (e *emitter) emitCompletionDispatch(name string) {
	e.line("switch %s.Kind {", name)
	e.indent++
	e.line("case tsgo.CompletionReturn:")
	e.indent++
	e.emitReturn(name + ".Value")
	e.indent--
	e.line("case tsgo.CompletionThrow:")
	e.indent++
	e.emitThrow(name + ".Value")
	e.indent--
	for _, kind := range []struct {
		name string
		emit func()
	}{
		{"CompletionBreak", func() { e.emitBreakForDispatch(name) }},
		{"CompletionContinue", func() { e.emitContinueForDispatch(name) }},
	} {
		e.line("case tsgo.%s:", kind.name)
		e.indent++
		kind.emit()
		e.indent--
	}
	e.indent--
	e.line("}")
}

func (e *emitter) emitBreakForDispatch(name string) {
	if e.loopControl == nil && e.control != nil {
		e.line("return tsgo.Completion{Kind: tsgo.CompletionBreak, Label: %s.Label}", name)
		return
	}
	e.emitLabeledDispatch(name, true)
}

func (e *emitter) emitContinueForDispatch(name string) {
	if e.loopControl == nil && e.control != nil {
		e.line("return tsgo.Completion{Kind: tsgo.CompletionContinue, Label: %s.Label}", name)
		return
	}
	e.emitLabeledDispatch(name, false)
}

func (e *emitter) emitLabeledDispatch(name string, isBreak bool) {
	e.line("switch %s.Label {", name)
	e.indent++
	verb := "break"
	if !isBreak {
		verb = "continue"
	}
	// Only labels whose `label:` line is still open can be targeted from here.
	// Emitting cases for labels from closed scopes or sibling functions would
	// reference undefined labels in the generated Go.
	emitted := make(map[int]bool, len(e.activeLabels))
	for _, labelName := range e.activeLabels {
		id := e.labels[labelName]
		if emitted[id] {
			continue
		}
		emitted[id] = true
		e.line("case %d: %s %s", id, verb, labelName)
	}
	e.indent--
	e.line("}")
}

// clauseTerminates reports whether a switch case body ends in a statement that
// leaves the switch. Such cases must not fall through in generated Go.
func clauseTerminates(b *hir.Block) bool {
	if b == nil || len(b.Statements) == 0 {
		return false
	}
	last := b.Statements[len(b.Statements)-1]
	if last == nil {
		return false
	}
	return last.Kind == hir.StmtBreak || last.Kind == hir.StmtReturn || last.Kind == hir.StmtThrow
}

func (e *emitter) expr(n *hir.Expr) string {
	if n == nil {
		return "tsgo.Undefined"
	}
	switch n.Kind {
	case hir.ExprNumber:
		v, err := hir.ParseNumber(n.Text)
		if err != nil {
			return "tsgo.Undefined"
		}
		return fmt.Sprintf("tsgo.Number(%s)", formatFloat(v))
	case hir.ExprString:
		if name := e.literalVars[n.Text]; name != "" {
			return name
		}
		return "tsgo.Literal(" + strconv.Quote(n.Text) + ")"
	case hir.ExprBool:
		if n.Text == "true" {
			return "tsgo.Bool(true)"
		}
		return "tsgo.Bool(false)"
	case hir.ExprNull:
		return "tsgo.Null"
	case hir.ExprUndefined:
		return "tsgo.Undefined"
	case hir.ExprThis:
		return "this"
	case hir.JSDelete:
		// `delete obj.prop` / `delete obj[key]` lowers to tsgo.Delete, which
		// returns a boolean. Left is the target object, Right is the key.
		return "tsgo.Bool(tsgo.Delete(" + e.expr(n.Left) + ", " + e.expr(n.Right) + "))"
	case hir.ExprIdentifier:
		return e.identifier(n)
	case hir.ExprMember:
		return e.member(n)
	case hir.ExprCall:
		return e.call(n)
	case hir.ExprNew:
		return e.newExpr(n)
	case hir.ExprArray:
		if hasSpread(n.Elements) {
			return e.spreadArray(n.Elements)
		}
		args := make([]string, 0, len(n.Elements))
		for _, item := range n.Elements {
			args = append(args, e.expr(item))
		}
		return "tsgo.NewArray(" + strings.Join(args, ", ") + ")"
	case hir.ExprObject:
		return e.objectLiteral(n)
	case hir.ExprAwait:
		// Only the goroutine-async profile lowers `await` as a blocking
		// expression. The legacy CPS path rewrites every await into a spill
		// identifier before e.expr sees it (see async.go asyncValue), so this
		// case is unreachable there; returning "" keeps that profile's output
		// byte-identical should the rewrite ever be bypassed.
		if e.profile != mir.ProfileStatic {
			return ""
		}
		return "tsgo.AwaitG(" + e.expr(n.Operand) + ")"
	case hir.ExprFunction:
		if name := e.hoistedFuncs[n]; name != "" {
			return name
		}
		return e.functionExpression(n)
	case hir.ExprConditional:
		return fmt.Sprintf("tsgo.Conditional(func() bool { return tsgo.Truthy(%s) }, func() tsgo.Value { return %s }, func() tsgo.Value { return %s })", e.expr(n.Condition), e.expr(n.WhenTrue), e.expr(n.WhenFalse))
	case hir.JSRegExpLiteral:
		return fmt.Sprintf("tsgo.RegExpValue(%s, %s)", strconv.Quote(n.Text), strconv.Quote(n.RegexFlags))
	case hir.JSRegExpTest:
		return fmt.Sprintf("tsgo.RegExpTest(%s, %s)", e.expr(n.Object), e.expr(n.Args[0]))
	case hir.JSOptionalGet:
		key := "tsgo.Key(" + strconv.Quote(n.Name) + ")"
		if n.Computed != nil {
			key = e.expr(n.Computed)
		}
		return fmt.Sprintf("tsgo.OptionalGet(%s, %s)", e.expr(n.Object), key)
	case hir.JSOptionalCall:
		args := make([]string, 0, len(n.Args))
		for _, arg := range n.Args {
			args = append(args, e.expr(arg))
		}
		argText := strings.Join(args, ", ")
		if argText != "" {
			argText = ", " + argText
		}
		return fmt.Sprintf("tsgo.OptionalCall(%s%s)", e.expr(n.Callee), argText)
	case hir.JSArrayFrom:
		return "tsgo.ArrayFromValues(tsgo.SpreadValues(" + e.expr(n.Args[0]) + "))"
	case hir.JSDateNow:
		return "tsgo.Number(tsgo.NowMillis())"
	case hir.JSUpdateSource:
		return "__ts2goUpdateSource"
	case hir.JSUpdate:
		source := "__ts2goUpdateSource := " + e.expr(n.Operand.Operand)
		write := e.expr(n.Left)
		read := e.expr(n.Operand)
		if n.Right != nil && (n.Operator == hir.JSPreIncrement || n.Operator == hir.JSPreDecrement) {
			target := n.Left.Left
			read = e.expr(target)
			if target != nil && target.Kind == hir.ExprIdentifier {
				read = e.identifier(target)
			}
		}
		return "func() tsgo.Value { " + source + "; _ = " + write + "; return " + read + " }()"
	}
	return e.binaryExpr(n)
}

// spreadArgs emits argument text for a call or array literal, expanding every
// spreadArray lowers an array literal with spread elements to a Go IIFE that
// appends each iterated value in source order using the shared runtime helper.
func (e *emitter) spreadArray(items []*hir.Expr) string {
	var b strings.Builder
	b.WriteString("func() tsgo.Value { values := []tsgo.Value{}")
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.Kind == hir.JSSpread && item.Operand != nil {
			b.WriteString("; values = tsgo.SpreadInto(values, " + e.expr(item.Operand) + ")")
			continue
		}
		b.WriteString("; values = append(values, " + e.expr(item) + ")")
	}
	b.WriteString("; return tsgo.ArrayFromValues(values) }()")
	return b.String()
}

func hasSpread(items []*hir.Expr) bool {
	for _, item := range items {
		if item != nil && item.Kind == hir.JSSpread {
			return true
		}
	}
	return false
}

// spreadCall lowers a call with spread arguments to a runtime invocation with
// one flat []tsgo.Value argument list. The callee is evaluated first, then the
// sources in textual order, exactly once each.
func (e *emitter) spreadCall(n *hir.Expr) string {
	callee := n.Callee
	if callee == nil {
		return "tsgo.Undefined"
	}
	if e.isSpecialCall(n) {
		return e.genericSpreadCall(n, callee)
	}
	var b strings.Builder
	b.WriteString("func() tsgo.Value { args := []tsgo.Value{}")
	for _, arg := range n.Args {
		if arg == nil {
			continue
		}
		if arg.Kind == hir.JSSpread {
			b.WriteString("; args = tsgo.SpreadInto(args, " + e.expr(arg.Operand) + ")")
			continue
		}
		b.WriteString("; args = append(args, " + e.expr(arg) + ")")
	}
	b.WriteString("; ")
	if callee.Kind == hir.ExprMember && callee.Object != nil {
		if callee.Computed != nil {
			b.WriteString("return tsgo.CallMethod(" + e.expr(callee.Object) + ", " + e.expr(callee.Computed) + ", args...) }()")
		} else {
			b.WriteString("return tsgo.CallMethod(" + e.expr(callee.Object) + ", " + strconv.Quote(callee.Name) + ", args...) }()")
		}
		return b.String()
	}
	b.WriteString("return tsgo.Call(" + e.expr(callee) + ", args...) }()")
	return b.String()
}

// isSpecialCall reports calls whose emitter path synthesizes a dedicated
// runtime operation instead of a generic function invocation.
func (e *emitter) isSpecialCall(n *hir.Expr) bool {
	if n.HostCall != "" || n.Callee == nil {
		return true
	}
	callee := n.Callee
	if callee.Kind == hir.ExprIdentifier && e.numericFuncs[callee.Symbol] {
		return true
	}
	if callee.Kind == hir.ExprMember && callee.Object != nil {
		if _, ok := e.methodFuncs[callee.Object.Type+"."+callee.Name]; ok {
			return true
		}
	}
	return isPromiseAllCall(n) || isJSONParseCall(n) || isJSONStringifyCall(n)
}

// genericSpreadCall lowers a spread call through tsgo.Call/tsgo.CallMethod so
// specialized emitter paths never see a partial argument list.
func (e *emitter) genericSpreadCall(n *hir.Expr, callee *hir.Expr) string {
	var b strings.Builder
	b.WriteString("func() tsgo.Value { args := []tsgo.Value{}")
	for _, arg := range n.Args {
		if arg == nil {
			continue
		}
		if arg.Kind == hir.JSSpread {
			b.WriteString("; args = tsgo.SpreadInto(args, " + e.expr(arg.Operand) + ")")
			continue
		}
		b.WriteString("; args = append(args, " + e.expr(arg) + ")")
	}
	b.WriteString("; ")
	if callee.Kind == hir.ExprMember && callee.Object != nil {
		b.WriteString("return tsgo.CallMethod(" + e.expr(callee.Object) + ", " + strconv.Quote(callee.Name) + ", args...) }()")
	} else {
		b.WriteString("return tsgo.Call(" + e.expr(callee) + ", args...) }()")
	}
	return b.String()
}

func (e *emitter) identifier(n *hir.Expr) string {
	name := n.Text
	// Ambient global references (constants, namespaces, global function refs)
	// come from the builtins table (criterion 22); the emitter holds no
	// global-name knowledge for them.
	if lower, ok := builtins.GlobalLower(name); ok {
		return lower
	}
	value := e.valueName(n.Symbol, name)
	if e.numericSymbols[n.Symbol] {
		return "tsgo.Number(" + value + ")"
	}
	if e.arraySymbols[n.Symbol] {
		return "tsgo.ArrayValue(" + value + ")"
	}
	return value
}

func (e *emitter) member(n *hir.Expr) string {
	if n.Object == nil {
		return "tsgo.Undefined"
	}
	key := ""
	obj := e.expr(n.Object)
	isArray := strings.HasSuffix(n.Object.Type, "[]")
	rawArray := ""
	if n.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Object.Symbol] {
		rawArray = e.valueName(n.Object.Symbol, n.Object.Name)
	}
	if n.Computed != nil && isArray && isNumericType(n.Computed.Type) {
		if rawArray != "" {
			return fmt.Sprintf("%s.GetNum(%s)", rawArray, e.numExpr(n.Computed))
		}
		return fmt.Sprintf("tsgo.ArrayGet(%s, %s)", obj, e.numExpr(n.Computed))
	}
	if n.Computed == nil && isArray && n.Name == "length" {
		if rawArray != "" {
			return fmt.Sprintf("tsgo.Number(%s.LengthNum())", rawArray)
		}
		return "tsgo.ArrayLength(" + obj + ")"
	}
	if n.Computed == nil && n.Object.Type == "string" && n.Name == "length" {
		return "tsgo.Number(tsgo.StringLengthNum(" + obj + "))"
	}
	if n.Computed == nil {
		if slot, ok := e.propertySlots[n.Symbol]; ok {
			return fmt.Sprintf("tsgo.Number(tsgo.NumField(%s, %d, %s))", obj, slot, strconv.Quote(n.Name))
		}
	}
	if n.Computed != nil {
		key = e.expr(n.Computed)
	} else {
		key = "tsgo.Key(" + strconv.Quote(n.Name) + ")"
	}
	if n.Object.Kind == hir.ExprIdentifier {
		name := n.Name
		if n.Computed != nil && n.Computed.Kind == hir.ExprString {
			name = n.Computed.Text
		}
		// Shape-independent namespace reads (constants + method function values)
		// come from the builtins table (criterion 22). MemberLower is
		// namespace-agnostic, so the emitter holds no global-name knowledge for
		// member reads — every namespace is consulted uniformly and anything not
		// in the table falls through to the dynamic tsgo.Get below.
		if lower, ok := builtins.MemberLower(n.Object.Text, name); ok {
			return lower
		}
	}
	return fmt.Sprintf("tsgo.Get(%s, %s)", obj, key)
}

func (e *emitter) collectStringLiterals() {
	for _, f := range e.p.HIR.Files {
		for _, stmt := range f.Statements {
			walkStmts(stmt, func(expr *hir.Expr) {
				if expr.Kind == hir.ExprString && expr.Text != "" {
					if _, ok := e.literalVars[expr.Text]; !ok {
						e.literalVars[expr.Text] = e.unique("lit")
					}
				}
			}, func(*hir.Decl) {})
		}
	}
}

func (e *emitter) emitLiteralInits() {
	if len(e.literalVars) == 0 {
		return
	}
	texts := make([]string, 0, len(e.literalVars))
	for text := range e.literalVars {
		texts = append(texts, text)
	}
	sort.Strings(texts)
	e.line("func init() {")
	e.indent++
	for _, text := range texts {
		e.line("%s = tsgo.Literal(%s)", e.literalVars[text], strconv.Quote(text))
	}
	e.indent--
	e.line("}")
	e.line("")
}

func (e *emitter) emitChainBatchDecl() {
	if e.chainBatchVar != "" {
		e.line("%s := tsgo.NewChainBatch()", e.chainBatchVar)
		e.line("_ = %s", e.chainBatchVar)
	}
}

func isPromiseAllCall(n *hir.Expr) bool {
	return n != nil && n.Kind == hir.ExprCall && n.Callee != nil && n.Callee.Kind == hir.ExprMember &&
		n.Callee.Name == "all" && n.Callee.Object != nil && n.Callee.Object.Kind == hir.ExprIdentifier &&
		n.Callee.Object.Text == "Promise"
}

func (e *emitter) detectChainBatch(body *hir.Block) {
	e.batchChains = make(map[string]*hir.Expr)
	e.batchArrays = make(map[string]bool)
	e.chainBatchVar = ""
	if body == nil {
		return
	}
	allArrays := make(map[string]bool)
	assignments := make(map[string]map[string]bool)
	chainInits := make(map[string]*hir.Expr)
	for _, stmt := range body.Statements {
		walkStmts(stmt, func(expr *hir.Expr) {
			if isPromiseAllCall(expr) && len(expr.Args) == 1 && expr.Args[0] != nil &&
				expr.Args[0].Kind == hir.ExprIdentifier {
				allArrays[expr.Args[0].Symbol] = true
			}
			if expr.Kind == hir.JSAssign && expr.Left != nil && expr.Left.Kind == hir.ExprMember &&
				expr.Left.Computed != nil && expr.Left.Object != nil && expr.Left.Object.Kind == hir.ExprIdentifier &&
				expr.Right != nil && expr.Right.Kind == hir.ExprIdentifier {
				if assignments[expr.Left.Object.Symbol] == nil {
					assignments[expr.Left.Object.Symbol] = make(map[string]bool)
				}
				assignments[expr.Left.Object.Symbol][expr.Right.Symbol] = true
			}
		}, func(decl *hir.Decl) {
			chainInits[decl.Symbol] = decl.Init
		})
	}
	for arraySymbol, chainSymbols := range assignments {
		if len(chainSymbols) != 1 {
			continue
		}
		var chainSymbol string
		for symbol := range chainSymbols {
			chainSymbol = symbol
		}
		if !allArrays[arraySymbol] {
			continue
		}
		init := chainInits[chainSymbol]
		if _, _, _, ok := e.chain2Parts(init); !ok {
			continue
		}
		e.batchArrays[arraySymbol] = true
		e.batchChains[chainSymbol] = init
	}
	if len(e.batchChains) > 0 {
		e.chainBatchVar = e.unique("chainbatch")
	}
}

func (e *emitter) markDeadStringify(body *hir.Block) {
	if body == nil {
		return
	}
	counts := make(map[string]int)
	parseUse := make(map[string]bool)
	seen := make(map[*hir.Expr]bool)
	for _, stmt := range body.Statements {
		walkStmts(stmt, func(expr *hir.Expr) {
			if seen[expr] {
				return
			}
			seen[expr] = true
			if expr.Kind == hir.ExprIdentifier && expr.Symbol != "" {
				counts[expr.Symbol]++
			}
			if isJSONParseCall(expr) && len(expr.Args) > 0 && expr.Args[0] != nil &&
				expr.Args[0].Kind == hir.ExprIdentifier {
				parseUse[expr.Args[0].Symbol] = true
			}
		}, func(*hir.Decl) {})
	}
	for _, stmt := range body.Statements {
		walkStmts(stmt, func(*hir.Expr) {}, func(decl *hir.Decl) {
			if !isJSONStringifyCall(decl.Init) || counts[decl.Symbol] != 1 || !parseUse[decl.Symbol] {
				return
			}
			if _, ok := e.numericReviverDeltaForSymbol(decl.Symbol, body); ok {
				e.deadStringify[decl.Symbol] = true
			}
		})
	}
}

func isJSONParseCall(n *hir.Expr) bool {
	return n != nil && n.Kind == hir.ExprCall && n.Callee != nil && n.Callee.Kind == hir.ExprMember &&
		n.Callee.Name == "parse" && n.Callee.Object != nil && n.Callee.Object.Kind == hir.ExprIdentifier &&
		n.Callee.Object.Text == "JSON"
}

func (e *emitter) numericReviverDeltaForSymbol(symbol string, body *hir.Block) (float64, bool) {
	found := false
	for _, stmt := range body.Statements {
		walkStmts(stmt, func(expr *hir.Expr) {
			if !isJSONParseCall(expr) || len(expr.Args) != 2 || expr.Args[0] == nil ||
				expr.Args[0].Kind != hir.ExprIdentifier || expr.Args[0].Symbol != symbol {
				return
			}
			if _, ok := e.numericReviverDelta(expr.Args[1]); ok {
				found = true
			}
		}, func(*hir.Decl) {})
	}
	return 0, found
}

func isJSONStringifyCall(n *hir.Expr) bool {
	if n == nil || n.Kind != hir.ExprCall || n.Callee == nil || n.Callee.Kind != hir.ExprMember ||
		n.Callee.Name != "stringify" || n.Callee.Object == nil || n.Callee.Object.Kind != hir.ExprIdentifier {
		return false
	}
	return n.Callee.Object.Text == "JSON"
}

// numericReviverDelta recognizes a reviver of the form
// (typeof value === "number") ? value + N : value and returns N.
func (e *emitter) numericReviverDelta(arg *hir.Expr) (float64, bool) {
	if arg == nil || arg.Kind != hir.ExprIdentifier {
		return 0, false
	}
	for _, f := range e.p.HIR.Files {
		for _, s := range f.Statements {
			if s.Kind != hir.StmtFunction || s.Decl == nil || s.Decl.Name != arg.Text || s.Decl.Async {
				continue
			}
			decl := s.Decl
			if len(decl.Params) != 2 || decl.Body == nil || len(decl.Body.Statements) != 2 {
				return 0, false
			}
			param := decl.Params[1]
			cond := decl.Body.Statements[0]
			if cond.Kind != hir.StmtIf || cond.Condition == nil || cond.Condition.Kind != hir.JSStrictEqual ||
				cond.Condition.Left == nil || cond.Condition.Left.Kind != hir.JSTypeOf ||
				cond.Condition.Left.Operand == nil || cond.Condition.Left.Operand.Symbol != param.Symbol ||
				cond.Condition.Right == nil || cond.Condition.Right.Kind != hir.ExprString ||
				cond.Condition.Right.Text != "number" || cond.Body == nil || len(cond.Body.Statements) != 1 {
				return 0, false
			}
			ret := cond.Body.Statements[0]
			if ret.Kind != hir.StmtReturn || ret.Expr == nil || ret.Expr.Kind != hir.JSAdd ||
				ret.Expr.Left == nil || ret.Expr.Right == nil {
				return 0, false
			}
			var amount *hir.Expr
			if ret.Expr.Left.Kind == hir.ExprIdentifier && ret.Expr.Left.Symbol == param.Symbol {
				amount = ret.Expr.Right
			} else if ret.Expr.Right.Kind == hir.ExprIdentifier && ret.Expr.Right.Symbol == param.Symbol {
				amount = ret.Expr.Left
			}
			if amount == nil || amount.Kind != hir.ExprNumber {
				return 0, false
			}
			fallback := decl.Body.Statements[1]
			if fallback.Kind != hir.StmtReturn || fallback.Expr == nil ||
				fallback.Expr.Kind != hir.ExprIdentifier || fallback.Expr.Symbol != param.Symbol {
				return 0, false
			}
			delta, err := strconv.ParseFloat(amount.Text, 64)
			return delta, err == nil
		}
	}
	return 0, false
}

func safeNumericCallback(n *hir.Expr) bool {
	if n == nil || n.Kind != hir.ExprFunction || n.Async || len(n.Params) != 1 ||
		n.Params[0] == nil || !returnsNumber(n.Type) || !isNumericType(n.Params[0].Type) {
		return false
	}
	scope := make(map[string]bool)
	scope[n.Params[0].Symbol] = true
	return shape.SafeBlock(n.Body, nil, scope)
}

func (e *emitter) chain2Parts(n *hir.Expr) (*hir.Expr, *hir.Expr, *hir.Expr, bool) {
	if n == nil || n.Kind != hir.ExprCall || n.Callee == nil || n.Callee.Kind != hir.ExprMember ||
		n.Callee.Name != "then" || n.Callee.Object == nil ||
		!strings.Contains(n.Callee.Object.Type, "Promise") || len(n.Args) == 0 {
		return nil, nil, nil, false
	}
	inner := n.Callee.Object
	if inner.Kind != hir.ExprCall || inner.Callee == nil || inner.Callee.Kind != hir.ExprMember ||
		inner.Callee.Name != "then" || len(inner.Args) == 0 || inner.Callee.Object == nil {
		return nil, nil, nil, false
	}
	resolve := inner.Callee.Object
	if resolve.Kind != hir.ExprCall || resolve.Callee == nil || resolve.Callee.Kind != hir.ExprMember ||
		resolve.Callee.Name != "resolve" || len(resolve.Args) != 1 {
		return nil, nil, nil, false
	}
	if !safeNumericCallback(inner.Args[0]) || !safeNumericCallback(n.Args[0]) {
		return nil, nil, nil, false
	}
	return resolve.Args[0], inner.Args[0], n.Args[0], true
}

// stringKernelNames maps String.prototype methods that have a static string
// kernel (runtime/tsgo/stringkernel.go) to the kernel function name. When the
// receiver of a method call has a static string shape, the emitter lowers the
// call directly to the kernel instead of a dynamic tsgo.CallMethod dispatch.
// Methods handled by the bespoke fast paths below (replace/padStart/split/
// charCodeAt) or by dedicated pre-existing kernels are intentionally absent;
// they keep their existing lowering.
var stringKernelNames = map[string]string{
	"at":                "StringAt",
	"charAt":            "StringCharAt",
	"codePointAt":       "StringCodePointAt",
	"slice":             "StringSlice",
	"substring":         "StringSubstring",
	"substr":            "StringSubstr",
	"indexOf":           "StringIndexOf",
	"lastIndexOf":       "StringLastIndexOf",
	"includes":          "StringIncludes",
	"startsWith":        "StringStartsWith",
	"endsWith":          "StringEndsWith",
	"toUpperCase":       "StringToUpper",
	"toLocaleUpperCase": "StringToUpper",
	"toLowerCase":       "StringToLower",
	"toLocaleLowerCase": "StringToLower",
	"trim":              "StringTrim",
	"trimStart":         "StringTrimStart",
	"trimEnd":           "StringTrimEnd",
	"repeat":            "StringRepeat",
	"concat":            "StringConcat",
	"padEnd":            "StringPadEnd",
	"localeCompare":     "StringLocaleCompare",
}

// arrayKernelNames maps Array.prototype methods that have a static array
// lowering target (P4). When the receiver has a static array shape (an
// arraySymbol), the emitter calls the matching runtime/tsgo array kernel
// directly instead of the dynamic tsgo.CallMethod dispatch through arrayMethod.
// Per the C3 audit the kernels fail closed on a non-array receiver (a shape
// invariant violation) and raise the dynamic ABI's exact TypeError/RangeError
// payloads in kernel for callback/error paths, so no CallMethod retry happens.
// Read-only methods (at/slice/indexOf/...) and the callback methods
// (forEach/map/filter) are lowered; mutating methods (push/splice/fill/...)
// remain on the dynamic path until the Go-slice representation lands.
var arrayKernelNames = map[string]string{
	"at":            "ArrayAt",
	"slice":         "ArraySlice",
	"indexOf":       "ArrayIndexOf",
	"lastIndexOf":   "ArrayLastIndexOf",
	"includes":      "ArrayIncludes",
	"forEach":       "ArrayForEach",
	"map":           "ArrayMap",
	"filter":        "ArrayFilter",
	"reduce":        "ArrayReduce",
	"reduceRight":   "ArrayReduceRight",
	"findLast":      "ArrayFindLast",
	"findLastIndex": "ArrayFindLastIndex",
	"splice":        "ArraySplice",
	"copyWithin":    "ArrayCopyWithin",
	"sort":          "ArraySort",
	"fill":          "ArrayFill",
	"flat":          "ArrayFlat",
	"flatMap":       "ArrayFlatMap",
}

// kernelFailClosedBespoke lists the FallbackFailClosed members whose static
// kernel lowering is emitted through a bespoke case in call() rather than the
// stringKernelNames/arrayKernelNames maps (split/replace/padStart/charCodeAt).
// The fail-closed precondition guard below treats a member as kernel-lowered
// when it appears in either the kernel maps or this set, so a FallbackFailClosed
// member is never silently retried through the dynamic CallMethod ABI at a
// shape-proven site (criterion C4).
var kernelFailClosedBespoke = map[string]bool{
	"split":      true,
	"replace":    true,
	"padStart":   true,
	"charCodeAt": true,
}

func (e *emitter) call(n *hir.Expr) string {
	if hasSpread(n.Args) {
		return e.spreadCall(n)
	}
	args := make([]string, 0, len(n.Args))
	for _, a := range n.Args {
		args = append(args, e.expr(a))
	}
	argList := strings.Join(args, ", ")
	callArgs := ""
	if argList != "" {
		callArgs = ", " + argList
	}
	callee := n.Callee
	if callee == nil {
		return "tsgo.Undefined"
	}
	if n.HostCall != "" {
		host := e.hostAlias
		name := n.HostCall
		if name != "" {
			name = strings.ToUpper(name[:1]) + name[1:]
		}
		return fmt.Sprintf("%s.%s(%s)", host, name, argList)
	}
	if callee.Kind == hir.ExprMember && callee.Object != nil && callee.Object.Kind == hir.ExprIdentifier &&
		callee.Object.Text == "Date" && callee.Name == "now" && len(n.Args) == 0 {
		return "tsgo.Number(tsgo.NowMillis())"
	}
	if callee.Kind == hir.ExprIdentifier && callee.Text == "String" && len(n.Args) == 1 && isNumericType(n.Args[0].Type) &&
		n.Args[0].Kind != hir.JSOptionalGet && n.Args[0].Kind != hir.JSOptionalCall && n.Args[0].Kind != hir.JSNullish {
		return "tsgo.NumberString(" + e.numExpr(n.Args[0]) + ")"
	}
	if callee.Kind == hir.ExprIdentifier && e.numericFuncs[callee.Symbol] && isNumericType(n.Type) {
		values := make([]string, 0, len(n.Args))
		for _, arg := range n.Args {
			values = append(values, e.numExpr(arg))
		}
		return fmt.Sprintf("tsgo.Number(%s__num(%s))", e.valueName(callee.Symbol, callee.Name), strings.Join(values, ", "))
	}
	if callee.Kind == hir.ExprMember && callee.Object != nil {
		if fn, ok := e.methodFuncs[callee.Object.Type+"."+callee.Name]; ok {
			key := callee.Object.Type + "." + callee.Name
			if e.numericMethods[key] {
				values := []string{e.expr(callee.Object)}
				for _, arg := range n.Args {
					values = append(values, e.numExpr(arg))
				}
				numFn := strings.TrimSuffix(fn, "__fn") + "__num"
				return fmt.Sprintf("tsgo.Number(%s(%s))", numFn, strings.Join(values, ", "))
			}
			return fmt.Sprintf("%s(%s%s)", fn, e.expr(callee.Object), callArgs)
		}
	}
	if input, cb1Expr, cb2Expr, ok := e.chain2Parts(n); ok {
		cb1, _ := e.numericCallbackExpr(cb1Expr)
		cb2, _ := e.numericCallbackExpr(cb2Expr)
		return fmt.Sprintf("tsgo.PromiseChain2Num(%s, %s, %s)", e.numExpr(input), cb1, cb2)
	}
	if callee.Kind == hir.ExprMember && callee.Object != nil {
		// Static string lowering (P3): a method call on a statically-string
		// receiver dispatches straight to its runtime/prim-backed kernel instead
		// of the dynamic tsgo.CallMethod ABI. The shape proof makes a non-string
		// receiver an invariant violation, so the kernel fails closed on one
		// (C3); edge-case error paths raise the dynamic dispatch's exact
		// payloads in kernel.
		if shape.IsStaticStringReceiver(callee.Object) || (callee.Object.Kind == hir.ExprIdentifier && e.stringSymbols[callee.Object.Symbol]) {
			if kernel, ok := stringKernelNames[callee.Name]; ok {
				return fmt.Sprintf("tsgo.%s(%s%s)", kernel, e.expr(callee.Object), callArgs)
			}
			// C4 fail-closed precondition: a FallbackFailClosed member must be
			// kernel-lowered at a shape-proven site. Reaching the dynamic
			// CallMethod fallback would silently retry the dynamic ABI, so fail
			// the compilation instead of emitting it.
			if entry, ok := builtins.LookupMethod(callee.Name, builtins.ReceiverString); ok && entry.Fallback == builtins.FallbackFailClosed && !kernelFailClosedBespoke[callee.Name] {
				panic(fmt.Sprintf("emitter: string member %q is FallbackFailClosed but has no static kernel lowering", callee.Name))
			}
		}
		// Static array lowering (P4): a method call on a statically-array
		// receiver dispatches straight to its array kernel instead of the
		// dynamic tsgo.CallMethod ABI. The shape proof makes a non-array
		// receiver an invariant violation, so the kernel fails closed on one
		// (C3); callback/error paths raise the dynamic dispatch's exact
		// payloads in kernel.
		if callee.Object.Kind == hir.ExprIdentifier && e.arraySymbols[callee.Object.Symbol] {
			if kernel, ok := arrayKernelNames[callee.Name]; ok {
				return fmt.Sprintf("tsgo.%s(%s%s)", kernel, e.expr(callee.Object), callArgs)
			}
			// C4 fail-closed precondition (see the string block above).
			if entry, ok := builtins.LookupMethod(callee.Name, builtins.ReceiverArray); ok && entry.Fallback == builtins.FallbackFailClosed && !kernelFailClosedBespoke[callee.Name] {
				panic(fmt.Sprintf("emitter: array member %q is FallbackFailClosed but has no static kernel lowering", callee.Name))
			}
		}
		obj := e.expr(callee.Object)
		switch callee.Name {
		case "replace":
			if len(args) == 2 {
				return fmt.Sprintf("tsgo.StringReplace(%s, %s, %s)", obj, args[0], args[1])
			}
		case "padStart":
			if len(args) == 2 {
				return fmt.Sprintf("tsgo.StringPadStartNum(%s, %s, %s)", obj, e.numExpr(n.Args[0]), args[1])
			}
		case "split":
			if len(args) >= 1 {
				return fmt.Sprintf("tsgo.StringSplitChars(%s, %s)", obj, args[0])
			}
		case "charCodeAt":
			if len(args) == 1 {
				return fmt.Sprintf("tsgo.Number(tsgo.StringCharCodeAt(%s, %s))", obj, e.numExpr(n.Args[0]))
			}
		case "map":
			// Array.prototype.map on a receiver that is not a named statically-array
			// symbol (e.g. an inline split result) still lowers to the ArrayMap
			// kernel; the receiver is an array by construction, and per the C3 audit
			// the kernel fails closed on a non-array receiver rather than retrying
			// CallMethod. (criterion 14/17)
			return fmt.Sprintf("tsgo.ArrayMap(%s%s)", obj, callArgs)
		case "reduce":
			// Array.prototype.reduce with a callback lowers to the ArrayReduce
			// kernel even when the receiver is a fresh literal / slice result; the
			// receiver is an array by construction, and the kernel fails closed on a
			// non-array receiver (C3). (criterion 17)
			if len(args) >= 1 && n.Args[0].Kind == hir.ExprFunction {
				return fmt.Sprintf("tsgo.ArrayReduce(%s%s)", obj, callArgs)
			}
		case "reduceRight":
			// Array.prototype.reduceRight with a callback lowers to the
			// ArrayReduceRight kernel; the receiver is an array by construction, and
			// the kernel fails closed on a non-array receiver (C3). (criterion 17)
			if len(args) >= 1 && n.Args[0].Kind == hir.ExprFunction {
				return fmt.Sprintf("tsgo.ArrayReduceRight(%s%s)", obj, callArgs)
			}
		case "sort":
			// Array.prototype.sort lowers to the ArraySort kernel even when the
			// receiver is a fresh literal / slice result; the receiver is an array by
			// construction, and the kernel fails closed on a non-array receiver
			// (C3). (criterion 17)
			return fmt.Sprintf("tsgo.ArraySort(%s%s)", obj, callArgs)
		case "fill":
			// Array.prototype.fill lowers to the ArrayFill kernel; the receiver is an
			// array by construction, and the kernel fails closed on a non-array
			// receiver (C3). (criterion 17)
			return fmt.Sprintf("tsgo.ArrayFill(%s%s)", obj, callArgs)
		case "flat":
			// Array.prototype.flat lowers to the ArrayFlat kernel; the receiver is an
			// array by construction, and the kernel fails closed on a non-array
			// receiver (C3). (criterion 17)
			return fmt.Sprintf("tsgo.ArrayFlat(%s%s)", obj, callArgs)
		case "flatMap":
			// Array.prototype.flatMap lowers to the ArrayFlatMap kernel; the receiver
			// is an array by construction, and the kernel fails closed on a non-array
			// receiver (C3). (criterion 17)
			return fmt.Sprintf("tsgo.ArrayFlatMap(%s%s)", obj, callArgs)
		case "join":
			if len(args) == 1 {
				if callee.Object.Kind == hir.ExprIdentifier && e.arraySymbols[callee.Object.Symbol] {
					return fmt.Sprintf("%s.JoinString(%s)", e.valueName(callee.Object.Symbol, callee.Object.Name), args[0])
				}
				return fmt.Sprintf("tsgo.ArrayJoinString(%s, %s)", obj, args[0])
			}
		case "then":
			if strings.Contains(callee.Object.Type, "Promise") && len(args) > 0 {
				if callbackExpr, numeric := e.numericCallbackExpr(n.Args[0]); numeric {
					return fmt.Sprintf("tsgo.PromiseThenNum(%s, %s)", obj, callbackExpr)
				}
				onFulfilled, onRejected := "tsgo.Undefined", "tsgo.Undefined"
				if len(args) > 0 {
					onFulfilled = args[0]
				}
				if len(args) > 1 {
					onRejected = args[1]
				}
				return fmt.Sprintf("tsgo.PromiseThen(%s, %s, %s)", obj, onFulfilled, onRejected)
			}
		}
	}
	if callee.Kind == hir.ExprMember {
		objName := ""
		if callee.Object != nil && callee.Object.Kind == hir.ExprIdentifier {
			objName = callee.Object.Text
		}
		// Table-driven lowering: shape-independent passthroughs (Math.*, the
		// console printers, Object/String statics, Promise.reject/race, Number
		// statics) come from the single builtin table (checked above). Shape-dependent
		// names (JSON.*, Promise.all/resolve, Array.isArray) keep dedicated logic here.
		if entry, ok := builtins.Lookup(objName, callee.Name); ok && entry.Lower != "" {
			return entry.Lower + "(" + argList + ")"
		}
		switch objName {
		case "JSON":
			switch callee.Name {
			case "stringify":
				return "tsgo.JSONStringifyFast(" + argList + ")"
			case "parse":
				if len(args) == 2 {
					if delta, ok := e.numericReviverDelta(n.Args[1]); ok {
						if source := n.Args[0]; source != nil && source.Kind == hir.ExprIdentifier {
							if stringify := e.stringifyVars[source.Symbol]; stringify != nil && len(stringify.Args) == 1 {
								return fmt.Sprintf("func() tsgo.Value { _ = %s; return tsgo.JSONRoundtripNumber(%s, %s) }()",
									args[0], e.expr(stringify.Args[0]), formatFloat(delta))
							}
						}
						return fmt.Sprintf("tsgo.JSONParseNumberReviver(%s, %s)", args[0], formatFloat(delta))
					}
				}
				if len(args) == 0 {
					return "tsgo.Null"
				}
				// JSONParseValue takes a Value text and an optional reviver;
				// passing the whole argument list preserves the reviver (and any
				// extra arguments, which TypeScript already rejects).
				return "tsgo.JSONParseValue(" + argList + ")"
			}
		case "Array":
			if callee.Name == "isArray" {
				return "tsgo.Bool(tsgo.IsArray(" + argList + "))"
			}
		case "Promise":
			switch callee.Name {
			case "all":
				if len(args) == 1 && n.Args[0] != nil && n.Args[0].Kind == hir.ExprIdentifier &&
					e.batchArrays[n.Args[0].Symbol] {
					return fmt.Sprintf("func() tsgo.Value { _ = %s; return tsgo.PromiseAllChains(%s) }()",
						args[0], e.chainBatchVar)
				}
				if len(args) == 1 && strings.HasSuffix(n.Args[0].Type, "[]") {
					return "tsgo.PromiseAllArray(" + args[0] + ")"
				}
				return "tsgo.PromiseAll(" + argList + ")"
			case "resolve":
				if len(args) == 1 && isNumericType(n.Args[0].Type) {
					return "tsgo.PromiseResolveNum(" + e.numExpr(n.Args[0]) + ")"
				}
				return "tsgo.PromiseResolve(" + argList + ")"
				// Promise.reject / Promise.race are shape-independent single-argument
				// passthroughs: the builtins table (builtins.Lookup above) lowers them to
				// tsgo.PromiseReject / tsgo.PromiseRace, so they never reach this switch.
				// (Dead `case "reject"`/`case "race"` removed in D7 — the table path is
				// checked first and emits byte-identical code.)
			}
		}
		if argList == "" {
			return fmt.Sprintf("tsgo.CallMethod(%s, %s)", e.expr(callee.Object), strconv.Quote(callee.Name))
		}
		return fmt.Sprintf("tsgo.CallMethod(%s, %s, %s)", e.expr(callee.Object), strconv.Quote(callee.Name), argList)
	}
	if callee.Kind == hir.ExprIdentifier {
		switch callee.Text {
		case "setTimeout":
			return "tsgo.SetTimeout(" + argList + ")"
		case "setInterval":
			return "tsgo.SetInterval(" + argList + ")"
		case "clearTimeout", "clearInterval":
			return "func() tsgo.Value { tsgo.CancelTimer(" + argList + "); return tsgo.Undefined }()"
		case "createCancellationToken":
			return "tsgo.NewCancellationToken()"
		case "cancelToken":
			return "tsgo.CancelToken(" + argList + ")"
		case "tokenCancelled":
			return "tsgo.Bool(tsgo.TokenCancelled(" + argList + "))"
		case "awaitCancellation":
			return "tsgo.AwaitToken(" + argList + ")"
		case "assertNotCancelled":
			return "func() tsgo.Value { tsgo.AssertNotCancelled(" + argList + "); return tsgo.Undefined }()"
		case "print":
			return "tsgo.Print(" + argList + ")"
		case "queueMicrotask":
			if len(args) == 0 {
				return "tsgo.Undefined"
			}
			return fmt.Sprintf("tsgo.QueueMicrotask(func() tsgo.Value { return tsgo.Call(%s) })", args[0])
		case "String":
			if len(args) == 0 {
				return "tsgo.String(\"\")"
			}
			return args[0] + ".ToStringValue()"
		case "Number":
			if len(args) == 0 {
				return "tsgo.Number(0)"
			}
			return "tsgo.Number(" + args[0] + ".ToNumber())"
		case "Boolean":
			if len(args) == 0 {
				return "tsgo.Bool(false)"
			}
			return "tsgo.Bool(tsgo.Truthy(" + args[0] + "))"
		}
	}
	return fmt.Sprintf("tsgo.Call(%s%s)", e.expr(callee), callArgs)
}

func (e *emitter) newExpr(n *hir.Expr) string {
	args := make([]string, 0, len(n.Args))
	for _, a := range n.Args {
		args = append(args, e.expr(a))
	}
	// Runtime constructors (Date, Map, Set, WeakMap, Promise, URL, RegExp,
	// Array) are lowered through the builtins table (criterion 22): the emitter
	// consults ConstructorLower instead of carrying a bespoke switch, so it holds
	// no global-name knowledge for these constructors. `new Date(...)` and `new
	// Map(...)` build runtime objects; `new Array(n)` builds a length-n array of
	// holes (any other argument list behaves like an array literal, and a generic
	// type argument is erased). User-defined classes are NOT in the table — their
	// constructors lower through the <class>__ctor convention below.
	if n.Callee != nil && n.Callee.Kind == hir.ExprIdentifier {
		if lower, ok := builtins.ConstructorLower(n.Callee.Text); ok {
			return lower + "(" + strings.Join(args, ", ") + ")"
		}
	}
	if n.Callee != nil && n.Callee.Kind == hir.ExprIdentifier {
		return e.valueName(n.Callee.Symbol, n.Callee.Text) + "__ctor(" + strings.Join(args, ", ") + ")"
	}
	return "tsgo.Undefined"
}

func (e *emitter) objectLiteral(n *hir.Expr) string {
	var b strings.Builder
	b.WriteString("func() tsgo.Value { o := tsgo.NewObject()")
	for _, p := range n.Props {
		if p.Spread != nil {
			b.WriteString("; tsgo.SpreadObjectInto(o, " + e.expr(p.Spread) + ")")
			continue
		}
		var key string
		if p.Key != nil {
			// Computed key: the key expression evaluates to a Value at runtime;
			// tsgo.Set coerces it to a property key via propertyKey.
			key = e.expr(p.Key)
		} else {
			key = "tsgo.Key(" + strconv.Quote(p.Name) + ")"
		}
		b.WriteString("; tsgo.Set(o, " + key + ", " + e.expr(p.Value) + ")")
	}
	b.WriteString("; return o }()")
	return b.String()
}

func (e *emitter) functionExpression(n *hir.Expr) string {
	var b strings.Builder
	b.WriteString("tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {")
	e.indent++
	previous := e.predeclared
	e.predeclared = make(map[string]bool)
	var body strings.Builder
	old := e.out
	e.out = body
	e.bindParams(n.Params)
	if n.Async {
		e.emitAsyncFunctionBody(n.Body)
	} else {
		e.emitBlock(n.Body)
		e.line("return tsgo.Undefined")
	}
	body = e.out
	e.out = old
	e.predeclared = previous
	e.indent--
	b.WriteString(body.String())
	b.WriteString("})")
	return b.String()
}

func (e *emitter) binaryExpr(n *hir.Expr) string {
	if n.Kind == hir.JSAssign {
		if n.Left != nil && n.Left.Kind == hir.ExprIdentifier && e.numericSymbols[n.Left.Symbol] {
			name := e.valueName(n.Left.Symbol, n.Left.Name)
			return fmt.Sprintf("func() tsgo.Value { %s = %s; return tsgo.Number(%s) }()", name, e.numExpr(n.Right), name)
		}
		return assignment(e, e.expr(n.Left), n.Left, e.expr(n.Right))
	}
	numericOperands := n.Left != nil && n.Right != nil && isNumericType(n.Left.Type) && isNumericType(n.Right.Type)
	if numericOperands {
		switch n.Kind {
		case hir.JSAdd, hir.JSSubtract, hir.JSMultiply, hir.JSDivide, hir.JSModulo:
			return "tsgo.Number(" + e.numExpr(n) + ")"
		case hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq, hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual:
			return "tsgo.Bool(" + e.boolExpr(n) + ")"
		}
	}
	if n.Kind == hir.JSUnaryMinus && n.Operand != nil && isNumericType(n.Operand.Type) {
		return "tsgo.Number(-" + e.numExpr(n.Operand) + ")"
	}
	if n.Kind == hir.JSNot && n.Operand != nil {
		if e.numericSafe(n.Operand) {
			return "tsgo.Bool(!(" + e.boolExpr(n.Operand) + "))"
		}
		return "tsgo.Bool(!tsgo.Truthy(" + e.expr(n.Operand) + "))"
	}
	op, ok := e.p.Op(n.Kind)
	if !ok {
		return "tsgo.Undefined"
	}
	left := e.expr(n.Left)
	right := e.expr(n.Right)
	switch n.Kind {
	case hir.JSLogicalAnd, hir.JSLogicalOr, hir.JSNullish:
		return fmt.Sprintf("tsgo.%s(func() tsgo.Value { return %s }, func() tsgo.Value { return %s })", op, left, right)
	case hir.JSNot:
		return "tsgo.Bool(tsgo." + op + "(" + e.expr(n.Operand) + "))"
	case hir.JSTypeOf, hir.JSUnaryPlus, hir.JSUnaryMinus, hir.JSBitNot:
		return "tsgo." + op + "(" + e.expr(n.Operand) + ")"
	case hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq, hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual:
		return "tsgo.Bool(tsgo." + op + "(" + left + ", " + right + "))"
	case hir.JSObjectRest:
		args := make([]string, 0, len(n.Args)+1)
		args = append(args, e.expr(n.Operand))
		for _, a := range n.Args {
			args = append(args, e.expr(a))
		}
		return "tsgo." + op + "(" + strings.Join(args, ", ") + ")"
	}
	return "tsgo." + op + "(" + left + ", " + right + ")"
}

func assignment(e *emitter, target string, node *hir.Expr, value string) string {
	if node == nil {
		return value
	}
	if node.Kind == hir.ExprMember {
		obj := e.expr(node.Object)
		if node.Computed == nil {
			if slot, ok := e.propertySlots[node.Symbol]; ok {
				return fmt.Sprintf("func() tsgo.Value { v := tsgo.SetNumField(%s, %d, %s, tsgo.Num(%s)); return tsgo.Number(v) }()", obj, slot, strconv.Quote(node.Name), value)
			}
		}
		if node.Computed != nil && strings.HasSuffix(node.Object.Type, "[]") && isNumericType(node.Computed.Type) {
			if node.Object.Kind == hir.ExprIdentifier && e.arraySymbols[node.Object.Symbol] {
				raw := e.valueName(node.Object.Symbol, node.Object.Name)
				return fmt.Sprintf("func() tsgo.Value { v := %s; %s.SetNum(%s, v); return v }()", value, raw, e.numExpr(node.Computed))
			}
			return fmt.Sprintf("func() tsgo.Value { v := %s; tsgo.ArraySet(%s, %s, v); return v }()", value, obj, e.numExpr(node.Computed))
		}
		key := "tsgo.Key(" + strconv.Quote(node.Name) + ")"
		if node.Computed != nil {
			key = e.expr(node.Computed)
		}
		return fmt.Sprintf("func() tsgo.Value { v := %s; tsgo.Set(%s, %s, v); return v }()", value, obj, key)
	}
	return fmt.Sprintf("func() tsgo.Value { %s = %s; return %s }()", target, value, target)
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

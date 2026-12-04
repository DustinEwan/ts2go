// Package validate enforces the supported TypeScript subset.
package validate

import (
	"strings"

	"github.com/dusti/ts2go/internal/diag"
	frontendast "github.com/dusti/ts2go/internal/frontend/ast"
	"github.com/dusti/ts2go/internal/jsapi"
	"github.com/dusti/ts2go/internal/source"
)

type DeclKind string

const (
	DeclFunction  DeclKind = "function"
	DeclClass     DeclKind = "class"
	DeclVariable  DeclKind = "variable"
	DeclParameter DeclKind = "parameter"
	DeclEnum      DeclKind = "enum"
	DeclTypeOnly  DeclKind = "type"
	DeclAmbient   DeclKind = "ambient"
	DeclMethod    DeclKind = "method"
	DeclProperty  DeclKind = "property"
)

type Decl struct {
	Symbol   string
	Name     string
	Kind     DeclKind
	File     string
	Exported bool
	Ambient  bool
}

type Result struct {
	Diagnostics  diag.Bag
	Declarations map[string]Decl
	Symbols      map[string]frontendast.Symbol
	Entry        string
}

type walker struct {
	diags          *diag.Bag
	decls          map[string]Decl
	syms           map[string]frontendast.Symbol
	depth          int
	class          bool
	method         bool
	awaitable      bool
	awaitStack     []bool
	allowedModules map[string]bool
}

var hostCallPrefix = "__ts2goHost_"

var ambientAllowed = map[string]bool{
	"print": true, "console": true, "String": true, "Number": true, "Boolean": true,
	"queueMicrotask": true,
}

var allowedGlobals = map[string]bool{
	"undefined": true, "NaN": true, "Infinity": true,
	"Math": true, "JSON": true, "Array": true,
	"String": true, "Number": true, "Boolean": true,
	"print": true, "console": true, "queueMicrotask": true,
}

// namespaceMembers is the fail-closed allowlist of members on ambient
// namespace globals. Each entry must correspond to a real runtime/tsgo export;
// anything else would lower to tsgo.Undefined or to an undeclared Go value.
var namespaceMembers = map[string]map[string]bool{
	"Math": {
		// Constants defined by Math.
		"PI": true, "E": true, "LN10": true, "LN2": true,
		"LOG10E": true, "LOG2E": true, "SQRT1_2": true, "SQRT2": true,
		// Methods implemented in runtime/tsgo/globals.go.
		"abs": true, "ceil": true, "floor": true, "max": true,
		"min": true, "pow": true, "round": true, "sqrt": true,
	},
	"JSON":    {"parse": true, "stringify": true},
	"Array":   {"isArray": true},
	"String":  {"fromCharCode": true, "raw": true},
	"console": {"log": true, "error": true, "warn": true, "info": true},
	"Promise": {"resolve": true, "reject": true, "all": true, "race": true},
	// Number and Boolean have function-call shims but no member shims.
	"Number":  {},
	"Boolean": {},
}

// unsafeMembers are reflection or prototype hooks with no conformant runtime
// support, regardless of the receiver.
var unsafeMembers = map[string]bool{
	"prototype": true, "constructor": true, "__proto__": true,
}

func Validate(snapshot *frontendast.Snapshot, entry string, allowedModules ...string) Result {

	r := Result{
		Declarations: make(map[string]Decl),
		Symbols:      snapshot.Symbols,
		Entry:        entry,
	}
	if snapshot.Symbols != nil {
		r.Symbols = snapshot.Symbols
	}
	w := &walker{diags: &r.Diagnostics, decls: r.Declarations, syms: r.Symbols, awaitable: true, allowedModules: make(map[string]bool)}
	for _, name := range allowedModules {
		w.allowedModules[name] = true
	}

	for _, d := range snapshot.Diagnostics {
		if strings.EqualFold(d.Category, "Error") {
			span := source.Span{File: d.File, Line: d.Line, Column: d.Column, Offset: d.Start, Length: d.Length}
			w.diags.Add("TSG0001", span, "TypeScript: %s", d.Message)
		}
	}

	for _, file := range snapshot.Files {
		if file.AST == nil || file.AST.Kind != "SourceFile" {
			continue
		}
		for _, stmt := range file.AST.Statements {
			w.statement(stmt)
		}
	}
	r.Diagnostics = *w.diags
	return r
}

func (w *walker) fail(code string, n *frontendast.Node, format string, args ...any) {
	w.diags.Add(code, n.Span(), format, args...)
}

func nodeName(n *frontendast.Node) string {
	if n == nil {
		return ""
	}
	if n.Text != "" {
		return n.Text
	}
	if n.Name != "" {
		return n.Name
	}
	return ""
}

func declarationName(n *frontendast.Node) *frontendast.Node {
	if n == nil {
		return nil
	}
	if n.NameNode != nil {
		return n.NameNode
	}
	if n.Name != "" {
		return &frontendast.Node{Kind: "Identifier", Text: n.Name, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End}
	}
	return nil
}

func symbolOf(n *frontendast.Node) string {
	if n == nil {
		return ""
	}
	if n.Symbol != "" {
		return n.Symbol
	}
	if name := declarationName(n); name != nil {
		return name.Symbol
	}
	return ""
}

func hasModifier(n *frontendast.Node, name string) bool {
	if n == nil {
		return false
	}
	for _, m := range n.Modifiers {
		if m == name {
			return true
		}
	}
	return false
}

func (w *walker) enterFunction(isAsync bool) {
	w.awaitStack = append(w.awaitStack, w.awaitable)
	w.depth++
	w.awaitable = isAsync
}

func (w *walker) exitFunction() {
	w.depth--
	if n := len(w.awaitStack); n > 0 {
		w.awaitable = w.awaitStack[n-1]
		w.awaitStack = w.awaitStack[:n-1]
	}
}

func (w *walker) noAwait(body func()) {
	old := w.awaitable
	w.awaitable = false
	body()
	w.awaitable = old
}

func (w *walker) declare(n *frontendast.Node, kind DeclKind) {
	if n == nil {
		return
	}
	sym := symbolOf(n)
	name := nodeName(n)
	if sym == "" || name == "" {
		return
	}
	if _, exists := w.decls[sym]; exists {
		return
	}
	w.decls[sym] = Decl{
		Symbol:   sym,
		Name:     name,
		Kind:     kind,
		File:     n.File,
		Exported: hasModifier(n, "ExportKeyword") || hasModifier(n, "DefaultKeyword"),
		Ambient:  kind == DeclAmbient,
	}
}

func (w *walker) statement(n *frontendast.Node) {
	if n == nil {
		return
	}
	switch n.Kind {
	case "VariableStatement":
		if n.DeclarationList != nil {
			for _, d := range n.DeclarationList.Declarations {
				name := declarationName(d)
				if name != nil && (name.Kind == "ObjectPattern" || name.Kind == "ArrayPattern") {
					w.fail("TSG1001", name, "destructuring declarations are unsupported")
					continue
				}
				w.declare(name, DeclVariable)
				if d.Initializer != nil {
					w.expression(d.Initializer)
				}
			}
		}
	case "FunctionDeclaration":
		isAsync := hasModifier(n, "AsyncKeyword")
		if isAsync && hasModifier(n, "AsteriskToken") {
			w.fail("TSG4001", n, "async generators are unsupported")
			return
		}
		if hasModifier(n, "DeclareKeyword") {
			if isAsync {
				w.fail("TSG4001", n, "async ambient declarations are unsupported")
				return
			}
			name := nodeName(declarationName(n))
			if !ambientAllowed[name] && !strings.HasPrefix(name, hostCallPrefix) {
				w.fail("TSG1003", n, "ambient declaration %q is not whitelisted", name)
				return
			}
			w.declare(declarationName(n), DeclAmbient)
			return
		}
		w.declare(declarationName(n), DeclFunction)
		w.parameters(n.Parameters)
		w.enterFunction(isAsync)
		if n.Body != nil {
			w.statement(n.Body)
		}
		w.exitFunction()
	case "ClassDeclaration":
		if len(n.Heritage) > 0 {
			w.fail("TSG2001", n, "class inheritance is unsupported")
			return
		}
		w.declare(declarationName(n), DeclClass)
		oldClass, oldMethod := w.class, w.method
		w.class, w.method = true, false
		for _, m := range n.Members {
			switch m.Kind {
			case "PropertyDeclaration":
				if m.Initializer != nil {
					w.noAwait(func() { w.expression(m.Initializer) })
				}
				w.declare(declarationName(m), DeclProperty)
			case "Method":
				isAsync := hasModifier(m, "AsyncKeyword")
				if isAsync && hasModifier(m, "AsteriskToken") {
					w.fail("TSG4001", m, "async generators are unsupported")
					continue
				}
				if hasModifier(m, "GetAccessorKeyword") || hasModifier(m, "SetAccessorKeyword") {
					w.fail("TSG2001", m, "getters and setters are unsupported")
					continue
				}
				w.declare(declarationName(m), DeclMethod)
				w.parameters(m.Parameters)
				w.method = true
				w.enterFunction(isAsync)
				if m.Body != nil {
					w.statement(m.Body)
				}
				w.exitFunction()
				w.method = false
			default:
				w.fail("TSG1003", m, "class member %q is unsupported", m.Kind)
			}
		}
		w.class, w.method = oldClass, oldMethod
	case "EnumDeclaration":
		w.declare(declarationName(n), DeclEnum)
		for _, m := range n.Members {
			if m.Initializer != nil {
				w.noAwait(func() { w.expression(m.Initializer) })
			}
		}
	case "TypeOnlyDeclaration":
		w.declare(declarationName(n), DeclTypeOnly)
	case "Import":
		if n.Module != "" && !strings.HasPrefix(n.Module, "./") && !strings.HasPrefix(n.Module, "../") && !w.allowedModules[n.Module] {
			w.fail("TSG1004", n, "import %q is not a relative local module or configured module alias", n.Module)
			return
		}

		if n.DefaultName != nil && symbolOf(n.DefaultName) != "" {
			sym := symbolOf(n.DefaultName)
			w.decls[sym] = Decl{Symbol: sym, Name: nodeName(n.DefaultName), Kind: DeclVariable, File: n.File}
		}
		for _, spec := range n.Named {
			if spec.Kind != "ImportSpecifier" {
				w.fail("TSG1004", spec, "unsupported import specifier")
				continue
			}
			if sym := symbolOf(declarationName(spec)); sym != "" {
				w.decls[sym] = Decl{Symbol: sym, Name: nodeName(declarationName(spec)), Kind: DeclVariable, File: n.File}
			}
		}
	case "ExportDeclaration":
		if n.Module != "" && !strings.HasPrefix(n.Module, ".") && !w.allowedModules[n.Module] {
			w.fail("TSG1004", n, "re-export %q is not a relative local module or configured module alias", n.Module)
			return
		}

	case "ExpressionStatement":
		w.expression(n.Expression)
	case "Return":
		if n.Expression != nil {
			w.expression(n.Expression)
		}
	case "Throw":
		w.expression(n.Expression)
	case "Try":
		w.statement(n.Block)
		if n.Catch != nil {
			if n.Catch.Text != "" {
				w.fail("TSG1002", n.Catch, "catch guards are unsupported")
				return
			}
			if n.Catch.Variable != nil {
				name := declarationName(n.Catch.Variable)
				if name != nil && (name.Kind == "ObjectPattern" || name.Kind == "ArrayPattern") {
					w.fail("TSG1002", name, "destructuring catch bindings are unsupported")
					return
				}
				w.declare(name, DeclVariable)
			}
			w.statement(n.Catch.Body)
		}
		w.statement(n.Finally)
	case "Block":
		for _, s := range n.Statements {
			w.statement(s)
		}
	case "If":
		w.expression(n.Condition)
		w.statement(n.Then)
		if n.Else != nil {
			w.statement(n.Else)
		}
	case "While":
		w.expression(n.Condition)
		w.statement(n.Body)
	case "DoWhile":
		w.statement(n.Body)
		w.expression(n.Condition)
	case "For":
		if n.DeclarationList != nil {
			w.statement(&frontendast.Node{Kind: "VariableStatement", DeclarationList: n.DeclarationList, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End})
		} else if n.Initializer != nil && n.Initializer.Kind == "VariableDeclarationList" {
			w.statement(&frontendast.Node{Kind: "VariableStatement", DeclarationList: n.Initializer, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End})
		} else if n.Initializer != nil {
			w.expression(n.Initializer)
		}
		if n.Condition != nil {
			w.expression(n.Condition)
		}
		if n.Incrementor != nil {
			w.expression(n.Incrementor)
		}
		w.statement(n.Body)
	case "ForIn":
		w.fail("TSG4001", n, "for-in is unsupported; use for-of")
	case "ForOf":
		if n.Await && !w.awaitable {
			w.fail("TSG4001", n, "for await is only supported in async functions or at program top level")
			return
		}
		switch n.Left.Kind {
		case "VariableDeclarationList":
			for _, d := range n.Left.Declarations {
				name := declarationName(d)
				if name != nil && (name.Kind == "ObjectPattern" || name.Kind == "ArrayPattern") {
					w.fail("TSG1002", name, "destructuring for-of bindings are unsupported")
					return
				}
				w.declare(name, DeclVariable)
			}
		case "Identifier":
			w.expression(n.Left)
		default:
			w.fail("TSG1002", n.Left, "for-of left-hand side must be an identifier or variable declaration")
			return
		}
		w.expression(n.Right)
		w.statement(n.Body)
	case "Switch":
		w.expression(n.Expression)
		for _, c := range n.Clauses {
			if c.Expression != nil {
				w.expression(c.Expression)
			}
			for _, s := range c.Statements {
				w.statement(s)
			}
		}
	case "Break", "Continue", "Empty":
		// No operands.
	default:
		w.fail("TSG1001", n, "statement kind %q is unsupported (%s)", n.Kind, n.OriginalKind)
	}
}

func (w *walker) parameters(params []*frontendast.Node) {
	for _, p := range params {
		if p.Rest {
			w.fail("TSG1001", p, "rest parameters are unsupported")
			continue
		}
		name := declarationName(p)
		if name != nil && (name.Kind == "ObjectPattern" || name.Kind == "ArrayPattern") {
			w.fail("TSG1001", name, "destructured parameters are unsupported")
			continue
		}
		w.declare(name, DeclParameter)
		if p.Initializer != nil {
			w.noAwait(func() { w.expression(p.Initializer) })
		}
	}
}

func (w *walker) expression(n *frontendast.Node) {
	if n == nil {
		return
	}
	switch n.Kind {
	case "NumericLiteral", "StringLiteral", "BooleanLiteral", "NullLiteral", "UndefinedLiteral":
	case "Identifier":
		name := nodeName(n)
		if name == "this" && !w.class && !w.method {
			w.fail("TSG2001", n, "`this` has no receiver in this context")
			return
		}
		if name == "eval" || name == "require" || name == "process" || name == "globalThis" {
			w.fail("TSG3001", n, "global %q is unsupported", name)
			return
		}
		if n.Symbol == "" && !allowedGlobals[name] {
			w.fail("TSG3001", n, "unresolved global %q is unsupported", name)
		}
	case "This":
		if !w.class && !w.method {
			w.fail("TSG2001", n, "`this` has no receiver in this context")
		}
	case "Binary":
		switch n.Operator {
		case "+", "-", "*", "/", "%", "**", "===", "!==", "==", "!=", "<", "<=", ">", ">=", "&&", "||",
			"&", "|", "^", "<<", ">>", ">>>":
		case "=":
			w.expression(n.Left)
		default:
			w.fail("TSG1002", n, "binary operator %q is unsupported", n.Operator)
			return
		}
		w.expression(n.Left)
		w.expression(n.Right)
	case "Unary":
		switch n.Operator {
		case "!", "-", "+", "~", "typeof":
		default:
			w.fail("TSG1002", n, "unary operator %q is unsupported", n.Operator)
			return
		}
		w.expression(n.Operand)
	case "Await":
		if !w.awaitable {
			w.fail("TSG4001", n, "await is only supported in async functions or at program top level")
			return
		}
		if n.Expression == nil {
			w.fail("TSG5001", n, "await without operand")
			return
		}
		// PromiseLike values are assimilated at runtime by the deterministic
		// thenable authority; no static rejection is needed.
		w.expression(n.Expression)
	case "Parenthesized", "TypeWrapper":
		w.expression(n.Expression)
	case "Conditional":
		w.expression(n.Condition)
		w.expression(n.WhenTrue)
		w.expression(n.WhenFalse)
	case "Call":
		w.call(n)
	case "New":
		target := n.Callee
		if target == nil || target.Symbol == "" || w.decls[target.Symbol].Kind != DeclClass {
			w.fail("TSG2001", n, "`new` is only supported for local class declarations")
			return
		}
		for _, a := range n.Arguments {
			w.expression(a)
		}
	case "Member":
		w.member(n)
	case "ArrayLiteral":
		for _, e := range n.Elements {
			if e.Kind == "Spread" {
				w.fail("TSG1001", e, "spread elements are unsupported")
				continue
			}
			w.expression(e)
		}
	case "ObjectLiteral":
		for _, p := range n.Properties {
			switch p.Kind {
			case "PropertyAssignment":
				if p.Computed {
					w.fail("TSG2001", p, "computed property keys are unsupported")
					continue
				}
				w.expression(p.Initializer)
			case "ShorthandPropertyAssignment":
				w.expression(p.NameNode)
			default:
				w.fail("TSG1001", p, "object property kind %q is unsupported", p.Kind)
			}
		}
	case "FunctionExpression":
		isAsync := hasModifier(n, "AsyncKeyword")
		if isAsync && hasModifier(n, "AsteriskToken") {
			w.fail("TSG4001", n, "async generators are unsupported")
			return
		}
		w.parameters(n.Parameters)
		w.enterFunction(isAsync)
		if n.Body != nil {
			if n.Body.Kind == "Block" {
				w.statement(n.Body)
			} else {
				w.expression(n.Body)
			}
		}
		w.exitFunction()
	case "Template":
		w.fail("TSG1001", n, "template expressions are unsupported; use string concatenation")
	case "Spread", "ObjectPattern", "ArrayPattern":
		w.fail("TSG1001", n, "%s is unsupported", n.Kind)
	case "Unsupported":
		w.fail("TSG1001", n, "unsupported syntax: %s", n.Text)
	default:
		w.fail("TSG1001", n, "expression kind %q is unsupported (%s)", n.Kind, n.OriginalKind)
	}
}

// namespaceOf reports the ambient namespace a member receiver refers to.
// The emitter dispatches on the receiver's spelling, so wrappers and local
// names that shadow a namespace must still be treated as namespace access.
func namespaceOf(n *frontendast.Node) string {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	if n == nil || n.Kind != "Identifier" {
		return ""
	}
	name := nodeName(n)
	if _, ok := namespaceMembers[name]; ok {
		return name
	}
	return ""
}

// member validates a property read and its operands.
func (w *walker) member(n *frontendast.Node) {
	w.expression(n.Object)
	if n.Computed {
		w.expression(n.ComputedExpr)
	}
	w.memberName(n)
}

// memberName rejects members that have no conformant lowering. Reads on user
// values remain dynamic; only ambient namespace globals are restricted to the
// allowlist above.
func (w *walker) memberName(n *frontendast.Node) {
	if n.Optional {
		w.fail("TSG1001", n, "optional member access is unsupported")
		return
	}
	if n.Computed {
		if ns := namespaceOf(n.Object); ns != "" {
			w.fail("TSG1001", n, "computed member access on namespace %q is unsupported", ns)
			return
		}
		if key := n.ComputedExpr; key != nil && key.Kind == "StringLiteral" && unsafeMembers[key.Text] {
			w.fail("TSG3002", n, "member %q is unsupported", key.Text)
		}
		return
	}
	name := n.Name
	if unsafeMembers[name] {
		w.fail("TSG3002", n, "member %q is unsupported", name)
		return
	}
	if ns := namespaceOf(n.Object); ns != "" {
		if !namespaceMembers[ns][name] {
			w.fail("TSG3002", n, "%s.%s is not supported", ns, name)
		}
		return
	}
	// Property reads stay dynamic; unsupported *method calls* are checked in
	// call(). User-defined class methods are discovered from declarations.
}

func (w *walker) hasDeclaredMethod(name string) bool {
	for _, d := range w.decls {
		if d.Kind == DeclMethod && d.Name == name {
			return true
		}
	}
	return false
}

func (w *walker) call(n *frontendast.Node) {
	callee := n.Callee
	if callee == nil {
		w.fail("TSG5001", n, "call without callee")
		return
	}
	for _, a := range n.Arguments {
		if a.Kind == "Spread" {
			w.fail("TSG1001", a, "spread arguments are unsupported")
			continue
		}
		w.expression(a)
	}

	if callee.Kind == "Member" {
		if callee.Computed {
			w.expression(callee.Object)
			w.expression(callee.ComputedExpr)
			w.fail("TSG1001", callee, "computed method calls are unsupported")
			return
		}
		w.member(callee)
		if ns := namespaceOf(callee.Object); ns == "" {
			typeText := ""
			if callee.Object != nil {
				typeText = callee.Object.TypeText
			}
			if !jsapi.Allows(typeText, callee.Name) && !w.hasDeclaredMethod(callee.Name) {
				w.fail("TSG3002", callee, "method %q is unsupported", callee.Name)
			}
		}
		return
	}

	w.expression(callee)
	if callee.Kind == "Identifier" {
		name := nodeName(callee)
		if callee.Symbol != "" {
			if d, ok := w.decls[callee.Symbol]; ok && d.Kind == DeclClass {
				w.fail("TSG2001", callee, "class %q must be instantiated with `new`", name)
			}
			return
		}
		if !allowedGlobals[name] {
			w.fail("TSG3001", callee, "global function %q is unsupported", name)
		}
	}
}

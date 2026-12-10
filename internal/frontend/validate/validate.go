// Package validate enforces the supported TypeScript subset.
package validate

import (
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/diag"
	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/jsapi"
	"github.com/DustinEwan/ts2go/internal/lower"
	"github.com/DustinEwan/ts2go/internal/source"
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
	// Imported marks a binding introduced by an import declaration. Member
	// access and calls on such a receiver are lowered against the imported
	// module's real implementation, so the validator must not gate them the way
	// it gates built-in JS surface (TSG3002).
	Imported bool
}

type Result struct {
	Diagnostics      diag.Bag
	Declarations     map[string]Decl
	Symbols          map[string]frontendast.Symbol
	HostDeclarations map[string]lower.HostSignature
	Entry            string
}

type walker struct {
	diags            *diag.Bag
	decls            map[string]Decl
	syms             map[string]frontendast.Symbol
	depth            int
	class            bool
	method           bool
	awaitable        bool
	awaitStack       []bool
	allowedModules   map[string]bool
	hostDeclarations map[string]lower.HostSignature
}

var hostCallPrefix = "__ts2goHost_"

var ambientAllowed = map[string]bool{
	"print": true, "console": true, "String": true, "Number": true, "Boolean": true,
	"queueMicrotask": true, "setTimeout": true, "setInterval": true,
	"clearTimeout": true, "clearInterval": true, "createCancellationToken": true,
	"cancelToken": true, "tokenCancelled": true, "awaitCancellation": true,
	"assertNotCancelled": true,
}

var allowedGlobals = map[string]bool{
	"undefined": true, "NaN": true, "Infinity": true,
	"Math": true, "JSON": true, "Array": true,
	"String": true, "Number": true, "Boolean": true,
	"print": true, "console": true, "queueMicrotask": true,
	"process": true,
}

var helperNamespaces = map[string]bool{
	"TS2GO_TIMERS": true, "TS2GO_CONFORMANCE": true, "TS2GO_CANCELLATION": true,
}

// namespaceMemberAccess reports whether n is a member read whose receiver is an
// ambient namespace global (Date, Math, JSON, ...) or a namespace member itself
// (Date.now). Those receivers are intrinsic/runtime values with no conformant
// Function.prototype surface, so Function.prototype methods (call/apply/bind)
// read on them must stay fail-closed.
func namespaceMemberAccess(n *frontendast.Node) bool {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	if n == nil {
		return false
	}
	if n.Kind == "Member" {
		return namespaceOf(n.Object) != "" || namespaceMemberAccess(n.Object)
	}
	return false
}

// unsafeMembers is the fail-closed blocklist of property reads with no conformant
// lowering on any receiver. Function.prototype methods (call/apply/bind) are NOT
// listed here: they are catalogued in the JS API registry and implemented in the
// runtime, so they are gated per-receiver instead (see memberName).
var unsafeMembers = map[string]bool{
	"prototype": true, "constructor": true, "__proto__": true,
}

// functionPrototypeMembers are Function.prototype methods. They are legal on real
// function values but must be rejected on ambient-namespace receivers.
var functionPrototypeMembers = map[string]bool{
	"call": true, "apply": true, "bind": true,
}

// closedHelpers are runtime entry points with no conformant JavaScript object
// semantics. Only direct calls are allowed; reading them as values, passing
// them as callbacks, or accessing their members is rejected.
var closedHelpers = map[string]bool{
	"setTimeout": true, "setInterval": true, "clearTimeout": true,
	"clearInterval": true, "createCancellationToken": true, "cancelToken": true,
	"tokenCancelled": true, "awaitCancellation": true, "assertNotCancelled": true,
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
		"abs": true, "ceil": true, "exp": true, "floor": true, "log": true, "max": true,
		"min": true, "pow": true, "random": true, "round": true, "sqrt": true, "trunc": true,
	},
	"Date":    {"now": true},
	"process": {"env": true, "platform": true, "cwd": true, "exit": true, "argv": true, "pid": true, "version": true},
	"JSON":    {"parse": true, "stringify": true},
	"Array":   {"isArray": true, "from": true},
	"String":  {"fromCharCode": true, "raw": true},
	"console": {"log": true, "error": true, "warn": true, "info": true},
	"Promise": {"resolve": true, "reject": true, "all": true, "race": true, "allSettled": true, "any": true},
	// Number exposes static predicate/parse members and the standard numeric
	// constants; Boolean has none.
	"Number": {
		"isNaN": true, "isInteger": true, "isFinite": true, "isSafeInteger": true,
		"parseInt": true, "parseFloat": true,
		"MAX_SAFE_INTEGER": true, "MIN_SAFE_INTEGER": true,
		"POSITIVE_INFINITY": true, "NEGATIVE_INFINITY": true, "NaN": true,
		"EPSILON": true, "MAX_VALUE": true, "MIN_VALUE": true,
	},
	"Boolean": {},
}

func Validate(snapshot *frontendast.Snapshot, entry string, allowedModules ...string) Result {

	r := Result{
		Declarations:     make(map[string]Decl),
		Symbols:          snapshot.Symbols,
		HostDeclarations: make(map[string]lower.HostSignature),
		Entry:            entry,
	}
	if snapshot.Symbols != nil {
		r.Symbols = snapshot.Symbols
	}
	w := &walker{diags: &r.Diagnostics, decls: r.Declarations, syms: r.Symbols, awaitable: true, allowedModules: make(map[string]bool), hostDeclarations: r.HostDeclarations}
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

// bindingElements validates an object binding pattern, returning its elements
// in source order. Only plain identifier bindings and explicit source keys are
// accepted; defaults, rest, and nested patterns stay unsupported.
func (w *walker) bindingElements(n *frontendast.Node, context string, code string) []*frontendast.Node {
	if n == nil || n.Kind != "ObjectPattern" {
		return nil
	}
	var elements []*frontendast.Node
	for _, element := range n.Elements {
		if element == nil || element.Kind != "BindingElement" {
			if element != nil {
				w.fail(code, element, "%s binding element %q is unsupported", context, element.Kind)
			}
			continue
		}
		name := declarationName(element)
		if name == nil || name.Kind != "Identifier" {
			w.fail(code, element, "%s binding requires an identifier property", context)
			continue
		}
		if element.Rest {
			// A rest binding captures the remaining properties into a plain
			// identifier (already validated above); it must be the final element.
			elements = append(elements, element)
			continue
		}
		if element.Computed {
			w.fail(code, element, "computed source keys are unsupported in %s", context)
			continue
		}
		if element.Initializer != nil {
			w.fail(code, element, "default values are unsupported in %s", context)
			continue
		}
		elements = append(elements, element)
	}
	return elements
}

// arrayBindingElements validates an array binding pattern, declaring each
// positional identifier binding. Rest bindings are allowed (they capture the
// tail); default values are lowered by the HIR builder; nested patterns and
// computed targets stay unsupported.
func (w *walker) arrayBindingElements(n *frontendast.Node, context string) {
	if n == nil || n.Kind != "ArrayPattern" {
		return
	}
	for _, element := range n.Elements {
		if element == nil || element.Kind != "BindingElement" {
			// Elision (hole) or unsupported element: no binding, but it still
			// occupies a positional slot, which the index-based lowering accounts
			// for by element position.
			continue
		}
		name := declarationName(element)
		if element.Initializer != nil {
			// A default value is allowed; the HIR builder lowers it to a
			// conditional so the default only applies when the slot is undefined.
			w.expression(element.Initializer)
		}
		if name == nil || name.Kind != "Identifier" {
			w.fail("TSG1001", element, "%s array binding requires an identifier", context)
			continue
		}
		w.declare(name, DeclVariable)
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
				switch {
				case name != nil && name.Kind == "ArrayPattern":
					w.arrayBindingElements(name, "declaration")
				case name != nil && name.Kind == "ObjectPattern":
					for _, element := range w.bindingElements(name, "declaration", "TSG1001") {
						w.declare(declarationName(element), DeclVariable)
					}
				default:
					w.declare(name, DeclVariable)
				}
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
			if strings.HasPrefix(name, hostCallPrefix) {
				hostName := strings.TrimPrefix(name, hostCallPrefix)
				params := make([]string, 0, len(n.Parameters))
				for _, param := range n.Parameters {
					params = append(params, param.TypeText)
				}
				w.hostDeclarations[hostName] = lower.HostSignature{
					Params: params,
					Return: n.TypeText,
					Span:   n.Span(),
				}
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
		// A method is visible across the whole class body, so declare every one
		// of them before walking any member body. Declaring during the walk makes
		// call resolution depend on member order: a call in an earlier member to a
		// method declared later would look undeclared and raise TSG3002.
		for _, m := range n.Members {
			if m.Kind == "Method" {
				w.declare(declarationName(m), DeclMethod)
			}
		}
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
				if hasModifier(m, "GetAccessorKeyword") || hasModifier(m, "SetAccessorKeyword") ||
					hasModifier(m, "GetAccessor") || hasModifier(m, "SetAccessor") {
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
			w.decls[sym] = Decl{Symbol: sym, Name: nodeName(n.DefaultName), Kind: DeclVariable, File: n.File, Imported: true}
		}
		if n.NameNode != nil && symbolOf(n.NameNode) != "" {
			// import * as Name — namespace binding; track the local symbol.
			sym := symbolOf(n.NameNode)
			w.decls[sym] = Decl{Symbol: sym, Name: nodeName(n.NameNode), Kind: DeclVariable, File: n.File, Imported: true}
		}
		for _, spec := range n.Named {
			if spec.Kind != "ImportSpecifier" {
				w.fail("TSG1004", spec, "unsupported import specifier")
				continue
			}
			if sym := symbolOf(declarationName(spec)); sym != "" {
				w.decls[sym] = Decl{Symbol: sym, Name: nodeName(declarationName(spec)), Kind: DeclVariable, File: n.File, Imported: true}
			}
		}
	case "ExportDeclaration":
		if n.Module != "" && !strings.HasPrefix(n.Module, ".") && !w.allowedModules[n.Module] {
			w.fail("TSG1004", n, "re-export %q is not a relative local module or configured module alias", n.Module)
			return
		}

	case "ExportAssignment":
		// JSON modules are materialized by the resolver as virtual sources with
		// `export const value = <literal> as const; export default value;`.
		// Only that exact shape is accepted; arbitrary default exports stay
		// unsupported.
		if nodeName(n.Expression) == "value" && strings.Contains(n.File, "node_modules/") {
			break
		}
		w.fail("TSG1004", n, "default export assignment is unsupported")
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
				if name != nil && name.Kind == "ArrayPattern" {
					w.arrayBindingElements(name, "for-of")
					continue
				}
				for _, element := range w.bindingElements(name, "for-of", "TSG1002") {
					w.declare(declarationName(element), DeclVariable)
				}
				if name == nil || name.Kind != "ObjectPattern" {
					w.declare(name, DeclVariable)
				}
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
	case "Unsupported":
		if n.OriginalKind == "ExportAssignment" {
			if strings.Contains(n.File, "node_modules/") {
				break
			}
			w.fail("TSG1004", n, "default export assignment is unsupported")
			break
		}
		w.fail("TSG1001", n, "unsupported statement: %s", n.Text)
	case "Break", "Continue", "Empty":
		// No operands.
	default:
		w.fail("TSG1001", n, "statement kind %q is unsupported (%s)", n.Kind, n.OriginalKind)
	}
}

func (w *walker) parameters(params []*frontendast.Node) {
	for _, p := range params {
		name := declarationName(p)
		if name != nil && name.Kind == "ArrayPattern" {
			w.arrayBindingElements(name, "parameter")
			continue
		}
		if name != nil && name.Kind == "ObjectPattern" {
			for _, element := range name.Elements {
				if element == nil {
					continue
				}
				if element.Initializer != nil {
					w.fail("TSG1001", element, "destructured parameters with defaults are unsupported")
					continue
				}
				if element.Computed {
					w.fail("TSG1001", element, "computed destructured parameter keys are unsupported")
					continue
				}
				if element.Rest {
					w.fail("TSG1001", element, "rest destructured parameters are unsupported")
					continue
				}
				if inner := declarationName(element); inner != nil && inner.Kind != "Identifier" {
					w.fail("TSG1001", inner, "nested destructured parameters are unsupported")
					continue
				}
				w.declare(declarationName(element), DeclParameter)
			}
			if p.Initializer != nil {
				w.noAwait(func() { w.expression(p.Initializer) })
			}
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
	case "NumericLiteral", "StringLiteral", "BooleanLiteral", "NullLiteral", "UndefinedLiteral", "RegularExpressionLiteral":
	case "Identifier":
		name := nodeName(n)
		if name == "this" && !w.class && !w.method {
			w.fail("TSG2001", n, "`this` has no receiver in this context")
			return
		}
		if helper := helperName(n); helper != "" {
			w.fail("TSG3002", n, "runtime helper %q must be called directly", helper)
			return
		}
		if name == "require" {
			w.fail("TSG1004", n, "dynamic %s is unsupported; use a static local import", describeModuleForm("require", ""))
			return
		}
		if name == "eval" || name == "globalThis" {
			w.fail("TSG3001", n, "global %q is unsupported", name)
			return
		}
		if name == "__dirname" || name == "__filename" {
			w.fail("TSG1004", n, "CommonJS global %q is unsupported; use a static local import", name)
			return
		}
		if n.Symbol == "" && !allowedGlobals[name] && !closedHelpers[name] {
			w.fail("TSG3001", n, "unresolved global %q is unsupported", name)
		}
	case "This":
		if !w.class && !w.method {
			w.fail("TSG2001", n, "`this` has no receiver in this context")
		}
	case "Binary":
		switch n.Operator {
		case "+", "-", "*", "/", "%", "**", "===", "!==", "==", "!=", "<", "<=", ">", ">=", "&&", "||", "??",
			"&", "|", "^", "<<", ">>", ">>>", "+=", "instanceof", "in", "??=", "||=", "&&=":
		case "=":
			w.expression(n.Left)
		default:
			w.fail("TSG1002", n, "binary operator %q is unsupported", n.Operator)
			return
		}
		if n.Operator == "+=" && !compoundAddTarget(n.Left) {
			w.fail("TSG1002", n, "compound assignment %q requires an identifier or a side-effect-free member target", n.Operator)
			return
		}
		w.expression(n.Left)
		w.expression(n.Right)
	case "Unary":
		if n.Operator == "++" || n.Operator == "--" {
			if !updateTarget(n.Operand) {
				w.fail("TSG1002", n, "%s requires an identifier or a side-effect-free member target", n.Operator)
				return
			}
			w.expression(n.Operand)
			return
		}
		switch n.Operator {
		case "!", "-", "+", "~", "typeof":
		default:
			w.fail("TSG1002", n, "unary operator %q is unsupported", n.Operator)
			return
		}
		w.expression(n.Operand)
	case "Delete":
		// `delete obj.prop` / `delete obj[key]` is supported; the operand must
		// be a member or element access (handled by the HIR lowering).
		if n.Expression == nil {
			w.fail("TSG1001", n, "delete requires an operand")
			return
		}
		if n.Expression.Kind != "Member" {
			w.fail("TSG1001", n, "delete requires a property or element access operand")
			return
		}
		w.expression(n.Expression)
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
		if target == nil || target.Symbol == "" {
			w.fail("TSG2001", n, "`new` requires a constructor target")
			return
		}
		// Local class declarations validate through the scope table; imported
		// classes arrive as DeclVariable, so consult the symbol table's
		// declaration kind (resolved across module boundaries) for those.
		// The runtime global Date is constructable without either.
		if n.Callee.Kind == "Identifier" && nodeName(n.Callee) == "Date" {
			// Allowed: Date is the runtime's Date constructor.
		} else if n.Callee.Kind == "Identifier" && runtimeConstructable(nodeName(n.Callee)) {
			// Allowed: Map/Set/WeakMap/URL/RegExp/Promise are runtime constructors.
		} else if d, ok := w.decls[target.Symbol]; ok && d.Kind == DeclClass {
			// Local class: allowed.
		} else if sym, ok := w.syms[target.Symbol]; ok && sym.Kind == "class" {
			// Imported class: allowed.
		} else {
			w.fail("TSG2001", n, "`new` is only supported for class declarations")
			return
		}
		for _, a := range n.Arguments {
			w.expression(a)
		}
	case "Member":
		w.member(n)
	case "ArrayLiteral":
		for _, e := range n.Elements {
			w.spreadExpression(e)
		}
	case "ObjectLiteral":
		for _, p := range n.Properties {
			switch p.Kind {
			case "PropertyAssignment":
				if p.Computed {
					// Computed key: the bracketed expression is evaluated at
					// runtime to build the key. Walk it for nested diagnostics.
					if p.NameNode != nil && p.NameNode.Expression != nil {
						w.expression(p.NameNode.Expression)
					}
				}
				w.expression(p.Initializer)
			case "ShorthandPropertyAssignment":
				w.expression(p.NameNode)
			case "Spread":
				w.spreadExpression(p)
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
		w.expression(n.Head)
		for _, span := range n.Spans {
			if span == nil || span.Kind != "TemplateSpan" {
				w.fail("TSG1001", span, "unsupported template span")
				continue
			}
			w.expression(span.Expression)
			w.expression(span.Literal)
		}
	case "TemplateSpan":
		w.fail("TSG1001", n, "unsupported template span")
	case "ObjectPattern", "ArrayPattern":
		w.fail("TSG1001", n, "%s is unsupported", n.Kind)
	case "Unsupported":
		// The TS bridge serializes `export default value` as an Unsupported
		// expression. Virtual JSON modules generated by the package resolver
		// are the only sources allowed to use that exact form.
		if strings.HasPrefix(n.Text, "export default ") && strings.Contains(n.File, "node_modules/") {
			break
		}
		if strings.Contains(n.Text, "import.meta") {
			w.fail("TSG1004", n, "import.meta property %q is unsupported; module metadata must come from the host", n.Text)
			return
		}
		if strings.Contains(n.Text, "import(") {
			w.fail("TSG1004", n, "dynamic %s is unsupported; use a static local import", describeModuleForm("import", moduleSpecifier(n.Arguments)))
			return
		}
		if strings.Contains(n.Text, "require(") {
			w.fail("TSG1004", n, "dynamic %s is unsupported; use a static local import", describeModuleForm("require", moduleSpecifier(n.Arguments)))
			return
		}
		w.fail("TSG1001", n, "unsupported syntax: %s", n.Text)
	default:
		w.fail("TSG1001", n, "expression kind %q is unsupported (%s)", n.Kind, n.OriginalKind)
	}
}

// compoundAddTarget accepts references that can be read and written twice
// without re-evaluating side effects: identifiers, this, and member chains
// with literal or identifier computed keys. Non-null assertions and
// parentheses wrapping the target are transparent.
func compoundAddTarget(n *frontendast.Node) bool {
	n = unwrapAssignmentTarget(n)
	if n == nil {
		return false
	}
	switch n.Kind {
	case "Identifier", "This":
		return true
	case "Member":
		if !compoundAddTarget(n.Object) {
			return false
		}
		if !n.Computed {
			return true
		}
		key := unwrapAssignmentTarget(n.ComputedExpr)
		return key != nil && (key.Kind == "NumericLiteral" || key.Kind == "StringLiteral" || key.Kind == "Identifier")
	}
	return false
}

// unwrapAssignmentTarget removes non-null assertions and parentheses. They are
// transparent to assignment targets and do not introduce side effects, so the
// emitted read/write lands on the expression they wrap.
func unwrapAssignmentTarget(n *frontendast.Node) *frontendast.Node {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	return n
}

// updateTarget accepts assignment targets that can be read and written without
// re-evaluating side effects: identifiers and member chains rooted at an
// identifier with literal computed keys.
func updateTarget(n *frontendast.Node) bool { return compoundAddTarget(n) }

// helperName reports the compiler-visible runtime helper a node refers to.
// Closed helpers are callable only directly; reflection on the value is
// rejected so helper objects cannot escape into user code.
func helperName(n *frontendast.Node) string {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	if n == nil || n.Kind != "Identifier" {
		return ""
	}
	name := nodeName(n)
	if closedHelpers[name] || helperNamespaces[name] {
		return name
	}
	return ""
}

// moduleSpecifier names the first string argument of a module-loading form
// so diagnostics identify the rejected form and specifier precisely.
func moduleSpecifier(args []*frontendast.Node) string {
	for _, arg := range args {
		if arg != nil && arg.Kind == "StringLiteral" {
			return arg.Text
		}
	}
	return ""
}

func describeModuleForm(form, specifier string) string {
	if specifier == "" {
		return form + "()"
	}
	return form + "(" + strconv.Quote(specifier) + ")"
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
	if _, ok := namespaceMembers[name]; ok || helperNamespaces[name] {
		return name
	}
	return ""
}

// member validates a property read and its operands.
func (w *walker) member(n *frontendast.Node) {
	if n.Object != nil && n.Object.Kind == "Unsupported" && strings.Contains(nodeName(n.Object), "import.meta") {
		w.fail("TSG1004", n, "import.meta property %q is unsupported; module metadata must come from the host", "import.meta."+n.Name)
		return
	}
	if namespaceOf(n.Object) == "" {
		w.expression(n.Object)
	}
	if n.Computed {
		w.expression(n.ComputedExpr)
	}
	w.memberName(n)
}

// memberName rejects members that have no conformant lowering. Reads on user
// values remain dynamic; only ambient namespace globals are restricted to the
// allowlist above.
func (w *walker) memberName(n *frontendast.Node) {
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
	if functionPrototypeMembers[name] && namespaceMemberAccess(n.Object) {
		w.fail("TSG3002", n, "member %q is unsupported", name)
		return
	}
	if ns := namespaceOf(n.Object); ns != "" {
		if !jsapi.GlobalNamespaceMember(ns, name) && !namespaceMembers[ns][name] {
			w.fail("TSG3002", n, "%s.%s is not supported", ns, name)
		}
		return
	}
	if obj := helperName(n.Object); obj != "" && !helperNamespaces[obj] {
		w.fail("TSG3002", n, "member %q of runtime helper %q is unsupported", name, obj)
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

// isImportedReceiver reports whether n refers to a binding introduced by an
// import declaration. Member access and calls on such a receiver are lowered
// against the imported module's real implementation, so they must not be gated
// by the built-in JS surface allowlist.
func (w *walker) isImportedReceiver(n *frontendast.Node) bool {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	if n == nil || n.Kind != "Identifier" || n.Symbol == "" {
		return false
	}
	d, ok := w.decls[n.Symbol]
	return ok && d.Imported
}

// isRegexReceiver reports whether a member receiver is a regex literal or a
// value whose declared TypeScript type is RegExp.
func isRegexReceiver(n *frontendast.Node) bool {
	for n != nil && (n.Kind == "Parenthesized" || n.Kind == "TypeWrapper") {
		n = n.Expression
	}
	if n == nil {
		return false
	}
	return n.Kind == "RegularExpressionLiteral" || strings.Contains(strings.ToLower(n.Type), "regexp")
}

func (w *walker) call(n *frontendast.Node) {
	callee := n.Callee
	if callee == nil {
		w.fail("TSG5001", n, "call without callee")
		return
	}
	for _, a := range n.Arguments {
		w.spreadExpression(a)
	}

	if n.Optional {
		if callee.Kind == "Member" {
			w.member(callee)
			if callee.Computed {
				w.fail("TSG1001", n, "optional computed call is unsupported")
			}
			return
		}
		w.expression(callee)
		return
	}
	if callee.Kind == "Member" {
		if callee.Computed {
			w.expression(callee.Object)
			w.expression(callee.ComputedExpr)
			w.fail("TSG1001", callee, "computed method calls are unsupported")
			return
		}
		w.member(callee)
		if callee.Name == "test" && isRegexReceiver(callee.Object) {
			if len(n.Arguments) != 1 {
				w.fail("TSG3002", callee, "RegExp.test requires exactly one argument")
			}
			return
		}
		if ns := namespaceOf(callee.Object); ns == "" {
			if !w.isImportedReceiver(callee.Object) {
				typeText := ""
				if callee.Object != nil {
					typeText = callee.Object.TypeText
				}
				if !jsapi.Allows(typeText, callee.Name) && !w.hasDeclaredMethod(callee.Name) {
					w.fail("TSG3002", callee, "method %q is unsupported", callee.Name)
				}
			}
		}
		return
	}

	form := ""
	if callee.Kind == "Unsupported" && nodeName(callee) == "import" {
		form = "import"
	} else if callee.Kind == "Identifier" && nodeName(callee) == "require" {
		form = "require"
	}
	if form != "" {
		spec := moduleSpecifier(n.Arguments)
		if form == "require" && strings.HasSuffix(spec, ".node") {
			w.fail("TSG1004", callee, "require() of the native addon %s is unsupported; native addons have no Go lowering", describeModuleForm("require", spec))
			return
		}
		w.fail("TSG1004", callee, "dynamic %s is unsupported; use a static local import", describeModuleForm(form, spec))
		return
	}
	if callee.Kind == "Identifier" {
		if helper := helperName(callee); helper != "" {
			if !jsapi.GlobalSupported(helper) {
				w.fail("TSG3001", callee, "runtime helper %q is unsupported", helper)
			}
			return
		}
	}
	w.expression(callee)
	if callee.Kind == "Identifier" {
		name := nodeName(callee)
		if name == "import" || callee.OriginalKind == "ImportKeyword" {
			w.fail("TSG1004", callee, "dynamic %s is unsupported; use a static local import", describeModuleForm("import", moduleSpecifier(n.Arguments)))
			return
		}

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

// spreadExpression validates the source of a spread element exactly once.
// HIR and the backend lower it into an iterable expansion; other uses of
// Spread nodes stay unsupported.
func (w *walker) spreadExpression(n *frontendast.Node) {
	if n == nil {
		return
	}
	if n.Kind == "Spread" {
		if n.Expression == nil {
			w.fail("TSG1001", n, "spread without operand")
			return
		}
		w.expression(n.Expression)
		return
	}
	w.expression(n)
}

// runtimeConstructable reports whether name is a runtime-provided constructor
// that `new X(...)` may target without a local/imported class declaration.
func runtimeConstructable(name string) bool {
	switch name {
	case "Map", "Set", "WeakMap", "Promise", "URL", "RegExp", "Array":
		return true
	}
	return false
}

package hir

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/source"
)

var builtinTypes = []string{"number", "string", "boolean", "null", "undefined", "void", "any", "unknown", "object", "never"}

// Builder converts a validated TypeScript snapshot into typed HIR.
type Builder struct {
	types     map[string]*Type
	typeOrder []string
	symbols   map[string]SymbolInfo
}

func NewBuilder() *Builder {
	b := &Builder{types: make(map[string]*Type), symbols: make(map[string]SymbolInfo)}
	for _, name := range builtinTypes {
		b.typeID(name)
	}
	return b
}

func (b *Builder) typeID(name string) int {
	if name == "" {
		name = "unknown"
	}
	if t, ok := b.types[name]; ok {
		return t.ID
	}
	t := &Type{ID: len(b.types) + 1, Name: name}
	b.types[name] = t
	b.typeOrder = append(b.typeOrder, name)
	return t.ID
}

// Build converts the snapshot to HIR.
func Build(snapshot *ast.Snapshot, entry string) *Program {
	b := NewBuilder()
	for id, info := range snapshot.Symbols {
		b.symbols[id] = SymbolInfo{Name: info.Name, File: info.File}
	}
	p := &Program{
		Entry:     entry,
		Symbols:   b.symbols,
		Types:     b.types,
		TypeOrder: b.typeOrder,
	}
	for _, file := range snapshot.Files {
		if file.AST == nil || file.AST.Kind != "SourceFile" {
			continue
		}
		f := &File{Path: file.Path, Span: source.Span{File: file.Path, Line: 1, Column: 1}}
		for _, stmt := range file.AST.Statements {
			if built := b.statement(stmt); built != nil {
				f.Statements = append(f.Statements, built)
			}
		}
		p.Files = append(p.Files, f)
	}
	p.Types = b.types
	p.TypeOrder = b.typeOrder
	return p
}

func nodeName(n *ast.Node) string {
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
func declaredType(n *ast.Node) string {
	if n == nil {
		return ""
	}
	if n.Type != "" {
		return n.Type
	}
	return n.TypeText
}

func declarationName(n *ast.Node) *ast.Node {
	if n == nil {
		return nil
	}
	if n.NameNode != nil {
		return n.NameNode
	}
	if n.Name != "" {
		return &ast.Node{Kind: "Identifier", Text: n.Name, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End}
	}
	return nil
}

func symbolOf(n *ast.Node) string {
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

// computedPropertyKey extracts the bracketed expression of a computed object
// property key (`{ [expr]: value }`). The property's NameNode is a
// ComputedPropertyName node whose Expression holds the key; for non-computed
// or shorthand properties this returns nil.
func (b *Builder) computedPropertyKey(prop *ast.Node) *Expr {
	name := declarationName(prop)
	if name == nil || !prop.Computed {
		return nil
	}
	if name.Expression == nil {
		return nil
	}
	return b.expr(name.Expression)
}

// deleteExpr lowers `delete obj.prop` / `delete obj[key]` to a JS.Delete
// expression. The operand must be a member or element access; anything else
// returns nil so the validator can fail closed.
func (b *Builder) deleteExpr(operand *ast.Node) *Expr {
	if operand == nil || operand.Kind != "Member" {
		return nil
	}
	target := &Expr{Kind: JSDelete, Operator: "delete"}
	// Reuse the member lowering to build the object and key, then split them.
	member := b.expr(operand)
	if member == nil {
		return nil
	}
	// member.Object is the target; the key is either Name (static) or
	// Computed (dynamic).
	var key *Expr
	if member.Computed != nil {
		key = member.Computed
	} else if member.Name != "" {
		key = &Expr{Kind: ExprString, Text: member.Name, Type: "string"}
	} else {
		return nil
	}
	target.Left = member.Object
	target.Right = key
	return target
}

func (b *Builder) exprWithType(e *Expr, n *ast.Node, defaultType string) *Expr {
	if e == nil || n == nil {
		return e
	}
	e.Span = n.Span()
	e.Type = n.Type
	if e.Type == "" {
		e.Type = defaultType
	}
	e.TypeID = b.typeID(e.Type)
	e.Symbol = n.Symbol
	return e
}

func (b *Builder) expr(n *ast.Node) *Expr {
	if n == nil {
		return nil
	}
	var e *Expr
	switch n.Kind {
	case "NumericLiteral":
		e = &Expr{Kind: ExprNumber, Text: n.Text}
	case "StringLiteral":
		e = &Expr{Kind: ExprString, Text: n.Text}
	case "BooleanLiteral":
		e = &Expr{Kind: ExprBool, Text: n.Text}
	case "RegularExpressionLiteral":
		e = &Expr{Kind: JSRegExpLiteral, Text: n.Text, RegexFlags: n.RegexFlags}
	case "NullLiteral":
		e = &Expr{Kind: ExprNull}
	case "Identifier":
		name := nodeName(n)
		if name == "undefined" {
			e = &Expr{Kind: ExprUndefined}
		} else {
			e = &Expr{Kind: ExprIdentifier, Text: name, Symbol: n.Symbol}
		}
	case "This":
		e = &Expr{Kind: ExprThis}
	case "Binary":
		if n.Operator == "+=" {
			return b.compoundAdd(n)
		}
		// Logical assignment operators desugar to the matching logical operator
		// applied to an assignment: the left operand is tested, and when it
		// passes the gate it is assigned the right-hand value. The result is the
		// surviving left value (or the assigned value when the gate passes).
		switch n.Operator {
		case "??=", "||=", "&&=":
			left := b.expr(n.Left)
			assign := &Expr{Kind: JSAssign, Operator: "=", Left: b.expr(n.Left), Right: b.expr(n.Right)}
			logical := map[string]string{"??=": JSNullish, "||=": JSLogicalOr, "&&=": JSLogicalAnd}[n.Operator]
			return &Expr{Kind: logical, Operator: n.Operator[:2], Left: left, Right: assign}
		}
		kind, ok := BinaryKind(n.Operator)
		if !ok {
			return nil
		}
		e = &Expr{Kind: kind, Operator: n.Operator, Left: b.expr(n.Left), Right: b.expr(n.Right)}
	case "Unary":
		if kind, ok := UpdateKind(n.Operator, n.Prefix); ok {
			return b.update(n, kind)
		}
		kind, ok := UnaryKind(n.Operator)
		if !ok {
			return nil
		}
		e = &Expr{Kind: kind, Operator: n.Operator, Operand: b.expr(n.Operand)}
	case "Delete":
		// `delete obj.prop` / `delete obj[key]` lowers to tsgo.Delete. The
		// operand is split into the target object and the property key.
		e = b.deleteExpr(n.Expression)
		if e == nil {
			return nil
		}
	case "Conditional":
		e = &Expr{
			Kind:      ExprConditional,
			Condition: b.expr(n.Condition),
			WhenTrue:  b.expr(n.WhenTrue),
			WhenFalse: b.expr(n.WhenFalse),
		}
	case "Call":
		if isArrayFromCall(n) {
			return b.exprWithType(&Expr{Kind: JSArrayFrom, Args: []*Expr{b.expr(n.Arguments[0])}}, n, "unknown[]")
		}
		if isDateNowCall(n) {
			return b.exprWithType(&Expr{Kind: JSDateNow}, n, "number")
		}
		if isRegExpTestCall(n) {
			return b.exprWithType(&Expr{
				Kind:   JSRegExpTest,
				Object: b.expr(n.Callee.Object),
				Args:   []*Expr{b.expr(n.Arguments[0])},
			}, n, "boolean")
		}
		callee := b.expr(n.Callee)
		if n.Optional {
			e = &Expr{Kind: JSOptionalCall, Callee: callee}
		} else {
			e = &Expr{Kind: ExprCall, Callee: callee}
		}
		if n.Callee != nil && n.Callee.Kind == "Identifier" && strings.HasPrefix(n.Callee.Text, "__ts2goHost_") {
			e.HostCall = strings.TrimPrefix(n.Callee.Text, "__ts2goHost_")
		}
		for _, arg := range n.Arguments {
			if arg != nil && arg.Kind == "Spread" {
				e.Args = append(e.Args, b.spreadExpr(arg.Expression))
				continue
			}
			e.Args = append(e.Args, b.expr(arg))
		}
	case "New":
		e = &Expr{Kind: ExprNew, Callee: b.expr(n.Callee)}
		for _, arg := range n.Arguments {
			e.Args = append(e.Args, b.expr(arg))
		}
	case "Parenthesized", "TypeWrapper":
		return b.expr(n.Expression)
	case "Member":
		kind := ExprMember
		if n.Optional {
			kind = JSOptionalGet
		}
		e = &Expr{Kind: kind, Object: b.expr(n.Object), Name: n.Name, Computed: b.expr(n.ComputedExpr)}
	case "ArrayLiteral":
		e = &Expr{Kind: ExprArray}
		for _, item := range n.Elements {
			if item != nil && item.Kind == "Spread" {
				e.Elements = append(e.Elements, b.spreadExpr(item.Expression))
				continue
			}
			e.Elements = append(e.Elements, b.expr(item))
		}
	case "ObjectLiteral":
		e = &Expr{Kind: ExprObject}
		for _, prop := range n.Properties {
			if prop.Kind == "Spread" {
				e.Props = append(e.Props, Property{
					Spread: b.expr(prop.Expression),
					Span:   prop.Span(),
				})
				continue
			}
			name := nodeName(declarationName(prop))
			if name == "" {
				name = prop.Name
			}
			value := prop.Initializer
			if prop.Kind == "ShorthandPropertyAssignment" {
				value = prop.NameNode
				if value != nil && prop.Symbol != "" {
					value.Symbol = prop.Symbol
				}
			}
			computedKey := b.computedPropertyKey(prop)
			e.Props = append(e.Props, Property{
				Name:     name,
				Symbol:   symbolOf(declarationName(prop)),
				Value:    b.expr(value),
				Computed: prop.Computed,
				Key:      computedKey,
				Span:     prop.Span(),
			})
		}
	case "Await":
		e = &Expr{Kind: ExprAwait, Operand: b.expr(n.Expression)}
	case "FunctionExpression":
		body := b.block(n.Body)
		if n.Body != nil && n.Body.Kind != "Block" {
			body = &Block{Span: n.Body.Span(), Statements: []*Stmt{{Kind: StmtReturn, Span: n.Body.Span(), Expr: b.expr(n.Body)}}}
		}
		funcParams, funcPrelude := b.paramsWithDestructuring(n.Parameters)
		body = prependStatements(body, funcPrelude)
		e = &Expr{Kind: ExprFunction, Async: n.HasModifier("AsyncKeyword"), Params: funcParams, Body: body}
	case "Template":
		return b.template(n)
	default:
		e = &Expr{Kind: "Unsupported", Text: n.Text}
	}
	return b.exprWithType(e, n, defaultTypeFor(n.Kind))
}

// spreadExpr wraps the spread source in an explicit JS.Spread operation so
// the backend can expand it exactly once into a runtime argument list.
func (b *Builder) spreadExpr(n *ast.Node) *Expr {
	if n == nil {
		return nil
	}
	return b.exprWithType(&Expr{Kind: JSSpread, Operand: b.expr(n), Span: n.Span()}, n, declaredType(n))
}

// template lowers a template literal to a left-associative chain of JS.Add
// operations over its cooked literal segments and substitution expressions.
func (b *Builder) template(n *ast.Node) *Expr {
	var parts []*Expr
	if n.Head != nil {
		parts = append(parts, b.expr(n.Head))
	}
	for _, span := range n.Spans {
		parts = append(parts, b.expr(span.Expression))
		if span.Literal != nil && span.Literal.Text != "" {
			parts = append(parts, b.expr(span.Literal))
		}
	}
	var out *Expr
	for _, part := range parts {
		if part == nil {
			continue
		}
		if out == nil {
			out = part
			continue
		}
		out = &Expr{Kind: JSAdd, Operator: "+", Left: out, Right: part, Type: "string"}
	}
	if out == nil {
		out = &Expr{Kind: ExprString, Text: ""}
	}
	return b.exprWithType(out, n, "string")
}

// compoundAdd lowers `left += right` to `left = left + right`. The left
// expression is built twice so the read and write operands are independent.
func (b *Builder) compoundAdd(n *ast.Node) *Expr {
	if n.Left == nil || n.Right == nil {
		return &Expr{Kind: "Unsupported", Text: n.Text}
	}
	left := b.expr(n.Left)
	read := b.expr(n.Left)
	if left == nil || read == nil {
		return &Expr{Kind: "Unsupported", Text: n.Text}
	}
	sum := &Expr{Kind: JSAdd, Operator: "+", Left: read, Right: b.expr(n.Right), Type: "string"}
	return b.exprWithType(&Expr{Kind: JSAssign, Operator: "=", Left: left, Right: sum}, n, "unknown")
}

// isArrayFromCall recognizes Array.from(iterable) with exactly one argument.
func isArrayFromCall(n *ast.Node) bool {
	if n == nil || n.Kind != "Call" || len(n.Arguments) != 1 || n.Callee == nil ||
		n.Callee.Kind != "Member" || n.Callee.Computed || n.Callee.Name != "from" {
		return false
	}
	obj := n.Callee.Object
	for obj != nil && (obj.Kind == "Parenthesized" || obj.Kind == "TypeWrapper") {
		obj = obj.Expression
	}
	return obj != nil && obj.Kind == "Identifier" && nodeName(obj) == "Array"
}

// isDateNowCall recognizes the closed Date.now() call shape.
func isDateNowCall(n *ast.Node) bool {
	if n == nil || n.Kind != "Call" || len(n.Arguments) != 0 || n.Callee == nil ||
		n.Callee.Kind != "Member" || n.Callee.Computed || n.Callee.Name != "now" {
		return false
	}
	obj := n.Callee.Object
	for obj != nil && (obj.Kind == "Parenthesized" || obj.Kind == "TypeWrapper") {
		obj = obj.Expression
	}
	return obj != nil && obj.Kind == "Identifier" && nodeName(obj) == "Date"
}

// isRegExpTestCall recognizes test() calls whose receiver is a regex literal
// or a value annotated as RegExp. Only the closed deterministic regex subset
// is lowered; the validator rejects other receivers.
func isRegExpTestCall(n *ast.Node) bool {
	if n == nil || n.Kind != "Call" || len(n.Arguments) != 1 || n.Callee == nil ||
		n.Callee.Computed || n.Callee.Name != "test" {
		return false
	}
	obj := n.Callee.Object
	for obj != nil && (obj.Kind == "Parenthesized" || obj.Kind == "TypeWrapper") {
		obj = obj.Expression
	}
	if obj == nil {
		return false
	}
	return obj.Kind == "RegularExpressionLiteral" || strings.Contains(strings.ToLower(obj.Type), "regexp")
}

// update lowers `target++`, `target--`, `++target`, and `--target` to JS
// numeric reads and assignments. The read operand is built once; the write
// assignment and the expression result both reference that same operand. A
// postfix expression yields the original value, a prefix expression the
// assigned value. The emitter guards the read side to avoid re-evaluation.
func (b *Builder) update(n *ast.Node, kind string) *Expr {
	target := n.Operand
	for target != nil && (target.Kind == "Parenthesized" || target.Kind == "TypeWrapper") {
		target = target.Expression
	}
	if target == nil || (target.Kind != "Identifier" && target.Kind != "Member") {
		return &Expr{Kind: "Unsupported", Text: n.Text}
	}
	write := b.expr(target)
	source := &Expr{Kind: JSUpdateSource, Operand: b.expr(target), Type: "number"}
	read := source
	if write == nil || source.Operand == nil {
		return &Expr{Kind: "Unsupported", Text: n.Text}
	}
	sumKind := JSSubtract
	op := "-"
	if kind == JSPostIncrement || kind == JSPreIncrement {
		op = "+"
		sumKind = JSAdd
	}
	updated := &Expr{Kind: JSAssign, Operator: "=", Left: write, Right: &Expr{
		Kind: sumKind, Operator: op, Left: read, Right: &Expr{Kind: ExprNumber, Text: "1"}, Type: "number",
	}, Type: "number"}
	result := read
	if kind == JSPreIncrement || kind == JSPreDecrement {
		result = updated
	}
	return b.exprWithType(&Expr{
		Kind:     JSUpdate,
		Operator: kind,
		Left:     updated,
		Right:    result,
		Operand:  source,
		Type:     "number",
	}, n, "number")
}

func defaultTypeFor(kind string) string {
	switch kind {
	case "NumericLiteral":
		return "number"
	case "StringLiteral":
		return "string"
	case "BooleanLiteral":
		return "boolean"
	case "NullLiteral":
		return "null"
	case "Identifier":
		return "unknown"
	case "Binary":
		return "unknown"
	default:
		return "object"
	}
}

func (b *Builder) params(nodes []*ast.Node) []*Param {
	var out []*Param
	for _, n := range nodes {
		out = append(out, &Param{
			Name:     nodeName(declarationName(n)),
			Symbol:   symbolOf(declarationName(n)),
			Type:     declaredType(n),
			Optional: n.Optional,
			Rest:     n.Rest,
			Init:     b.expr(n.Initializer),
			Span:     n.Span(),
		})
	}
	return out
}

// paramsWithDestructuring rewrites binding patterns into positional
// parameters. A pattern parameter becomes a parameter bound to a fresh
// temporary name, and the returned prelude statements declare the pattern's
// identifiers and read them off the temporary. The caller must prepend the
// prelude to the function body. Computed keys stay unsupported (the validator
// rejects them); object and array patterns are both lowered here.
func (b *Builder) paramsWithDestructuring(nodes []*ast.Node) (params []*Param, prelude []*Stmt) {
	for i, n := range nodes {
		name := declarationName(n)
		if name == nil || (name.Kind != "ObjectPattern" && name.Kind != "ArrayPattern") {
			params = append(params, &Param{
				Name:     nodeName(name),
				Symbol:   symbolOf(name),
				Type:     declaredType(n),
				Optional: n.Optional,
				Rest:     n.Rest,
				Init:     b.expr(n.Initializer),
				Span:     n.Span(),
			})
			continue
		}
		temp := fmt.Sprintf("__ts2goDestructuredParam%d", i)
		params = append(params, &Param{
			Name:     temp,
			Symbol:   temp,
			Type:     declaredType(n),
			Optional: n.Optional,
			Span:     n.Span(),
		})
		init := &Expr{
			Kind:   ExprIdentifier,
			Text:   temp,
			Symbol: temp,
			Span:   n.Span(),
		}
		var decls []*Decl
		var assignments []*Expr
		if name.Kind == "ArrayPattern" {
			decls = b.arrayBindingDeclarations(name, false)
			assignments = b.arrayBindingAssignments(name, name, init, n.Span())
		} else {
			decls = b.bindingDeclarations(name, false)
			assignments = b.bindingAssignments(name, name, init, n.Span())
		}
		prelude = append(prelude, &Stmt{
			Kind:        StmtVariable,
			Span:        n.Span(),
			Decls:       decls,
			Assignments: assignments,
		})
	}
	return params, prelude
}

// prependStatements puts statements at the front of a function body block.
func prependStatements(body *Block, statements []*Stmt) *Block {
	if body == nil || len(statements) == 0 {
		return body
	}
	body.Statements = append(append([]*Stmt{}, statements...), body.Statements...)
	return body
}

func (b *Builder) block(n *ast.Node) *Block {
	if n == nil {
		return nil
	}
	blk := &Block{Span: n.Span()}
	if n.Kind != "Block" {
		if built := b.statement(n); built != nil {
			blk.Statements = append(blk.Statements, built)
		}
		return blk
	}
	for _, s := range n.Statements {
		if built := b.statement(s); built != nil {
			blk.Statements = append(blk.Statements, built)
		}
	}
	return blk
}

// bindingAssignments lowers an object binding pattern into assignments that
// read each property from the source expression. The caller builds the source
// expression exactly once (e.g. into a loop temporary); every assignment reads
// that same expression.
func (b *Builder) bindingAssignments(pattern, source *ast.Node, init *Expr, span source.Span) []*Expr {
	var assignments []*Expr
	var namedKeys []*Expr
	for _, element := range pattern.Elements {
		if element == nil || element.Kind != "BindingElement" {
			continue
		}
		name := declarationName(element)
		if element.Rest {
			// A rest binding captures every named key seen so far minus those
			// already destructured; rest is the final element in valid JS.
			rest := &Expr{
				Kind:    JSObjectRest,
				Operand: init,
				Args:    namedKeys,
				Type:    declaredType(element),
				Span:    element.Span(),
			}
			rest.TypeID = b.typeID(rest.Type)
			assignments = append(assignments, &Expr{
				Kind:     JSAssign,
				Operator: "=",
				Left: &Expr{
					Kind:   ExprIdentifier,
					Text:   nodeName(name),
					Symbol: symbolOf(name),
					Type:   declaredType(element),
					Span:   element.Span(),
				},
				Right: rest,
				Type:  declaredType(element),
				Span:  element.Span(),
			})
			continue
		}
		key := element.Imported
		if key == "" {
			key = nodeName(name)
		}
		namedKeys = append(namedKeys, &Expr{Kind: ExprString, Text: key, Type: "string", Span: element.Span()})
		member := &Expr{
			Kind:   ExprMember,
			Name:   key,
			Object: init,
			Type:   declaredType(element),
			Span:   element.Span(),
		}
		member.TypeID = b.typeID(member.Type)
		assignments = append(assignments, &Expr{
			Kind:     JSAssign,
			Operator: "=",
			Left: &Expr{
				Kind:   ExprIdentifier,
				Text:   nodeName(name),
				Symbol: symbolOf(name),
				Type:   declaredType(element),
				Span:   element.Span(),
			},
			Right: member,
			Type:  declaredType(element),
			Span:  element.Span(),
		})
	}
	return assignments
}

// bindingDeclarations declares the identifiers bound by an object pattern.
func (b *Builder) bindingDeclarations(pattern *ast.Node, exported bool) []*Decl {
	var decls []*Decl
	for _, element := range pattern.Elements {
		if element == nil || element.Kind != "BindingElement" {
			continue
		}
		name := declarationName(element)
		decls = append(decls, &Decl{
			Kind:     DeclVariable,
			Name:     nodeName(name),
			Symbol:   symbolOf(name),
			Type:     declaredType(element),
			Span:     element.Span(),
			Exported: exported,
		})
	}
	return decls
}

// arrayBindingDeclarations declares the identifiers bound by an array pattern.
func (b *Builder) arrayBindingDeclarations(pattern *ast.Node, exported bool) []*Decl {
	var decls []*Decl
	for _, element := range pattern.Elements {
		if element == nil || element.Kind != "BindingElement" {
			continue
		}
		name := declarationName(element)
		if name == nil || name.Kind != "Identifier" {
			continue
		}
		decls = append(decls, &Decl{
			Kind:     DeclVariable,
			Name:     nodeName(name),
			Symbol:   symbolOf(name),
			Type:     declaredType(element),
			Span:     element.Span(),
			Exported: exported,
		})
	}
	return decls
}

// arrayBindingAssignments lowers an array binding pattern into positional
// assignments source[i]; a rest element captures source.slice(i). Holes advance
// the index without producing a binding. The caller builds the source
// expression once; each assignment reads that same expression.
func (b *Builder) arrayBindingAssignments(pattern, source *ast.Node, init *Expr, span source.Span) []*Expr {
	var assignments []*Expr
	for i, element := range pattern.Elements {
		if element == nil || element.Kind != "BindingElement" {
			continue // elision: no binding, but the positional slot still counts
		}
		name := declarationName(element)
		if name == nil || name.Kind != "Identifier" {
			continue
		}
		var right *Expr
		if element.Rest {
			callee := &Expr{Kind: ExprMember, Object: init, Name: "slice", Type: "Array<any>", Span: element.Span()}
			callee.TypeID = b.typeID(callee.Type)
			right = &Expr{
				Kind:   ExprCall,
				Callee: callee,
				Args:   []*Expr{{Kind: ExprNumber, Text: strconv.Itoa(i), Type: "number", Span: element.Span()}},
				Type:   declaredType(element),
				Span:   element.Span(),
			}
		} else {
			member := &Expr{
				Kind:     ExprMember,
				Object:   init,
				Computed: &Expr{Kind: ExprNumber, Text: strconv.Itoa(i), Type: "number", Span: element.Span()},
				Type:     declaredType(element),
				Span:     element.Span(),
			}
			if element.Initializer != nil {
				// A default applies only when the slot is undefined, matching JS
				// destructuring: left = (init[i] === undefined) ? <default> : init[i].
				// The source is read twice; the caller already re-reads it per element
				// and array sources are side-effect-free in practice.
				cond := &Expr{
					Kind: JSStrictEqual,
					Left: &Expr{
						Kind:     ExprMember,
						Object:   init,
						Computed: &Expr{Kind: ExprNumber, Text: strconv.Itoa(i), Type: "number", Span: element.Span()},
						Type:     declaredType(element),
						Span:     element.Span(),
					},
					Right: &Expr{Kind: ExprUndefined, Type: "undefined", Span: element.Span()},
					Type:  "boolean",
					Span:  element.Span(),
				}
				cond.TypeID = b.typeID(cond.Type)
				cond.Left.TypeID = b.typeID(cond.Left.Type)
				right = &Expr{
					Kind:      ExprConditional,
					Condition: cond,
					WhenTrue:  b.expr(element.Initializer),
					WhenFalse: member,
					Type:      declaredType(element),
					Span:      element.Span(),
				}
			} else {
				right = member
			}
		}
		right.TypeID = b.typeID(right.Type)
		left := &Expr{
			Kind:   ExprIdentifier,
			Text:   nodeName(name),
			Symbol: symbolOf(name),
			Type:   declaredType(element),
			Span:   element.Span(),
		}
		left.TypeID = b.typeID(left.Type)
		assign := &Expr{
			Kind:     JSAssign,
			Operator: "=",
			Left:     left,
			Right:    right,
			Type:     declaredType(element),
			Span:     element.Span(),
		}
		assign.TypeID = b.typeID(assign.Type)
		assignments = append(assignments, assign)
	}
	return assignments
}

// forOfBinding lowers a for-of initializer. Object patterns declare the loop
// value once and bind each property in the loop body through assignments.
func (b *Builder) forOfBinding(left *ast.Node, right *ast.Node, span source.Span) *Stmt {
	if left == nil {
		return nil
	}
	if left.Kind != "VariableDeclarationList" {
		return b.statement(left)
	}
	var decls []*Decl
	var assignments []*Expr
	for _, d := range left.Declarations {
		name := declarationName(d)
		if name != nil && name.Kind == "ArrayPattern" {
			loopValue := &Decl{
				Kind: DeclVariable,
				Name: "__ts2goLoopValue",
				Type: declaredType(name),
				Span: d.Span(),
			}
			decls = append(decls, loopValue)
			decls = append(decls, b.arrayBindingDeclarations(name, false)...)
			init := &Expr{Kind: ExprIdentifier, Text: loopValue.Name, Span: d.Span()}
			assignments = append(assignments, b.arrayBindingAssignments(name, nil, init, d.Span())...)
			continue
		}
		if name == nil || name.Kind != "ObjectPattern" {
			decls = append(decls, &Decl{
				Kind:   DeclVariable,
				Name:   nodeName(name),
				Symbol: symbolOf(name),
				Type:   declaredType(d),
				Span:   d.Span(),
			})
			continue
		}
		loopValue := &Decl{
			Kind: DeclVariable,
			Name: "__ts2goLoopValue",
			Type: declaredType(name),
			Span: d.Span(),
		}
		decls = append(decls, loopValue)
		decls = append(decls, b.bindingDeclarations(name, false)...)
		init := &Expr{Kind: ExprIdentifier, Text: loopValue.Name, Span: d.Span()}
		assignments = append(assignments, b.bindingAssignments(name, right, init, d.Span())...)
	}
	if len(decls) == 0 {
		return nil
	}
	return &Stmt{Kind: StmtVariable, Span: span, Decls: decls, Assignments: assignments, Decl: decls[0]}
}

func (b *Builder) statement(n *ast.Node) *Stmt {
	if n == nil {
		return nil
	}
	s := &Stmt{Kind: StmtEmpty, Span: n.Span()}
	switch n.Kind {
	case "VariableStatement":
		s.Kind = StmtVariable
		if n.DeclarationList != nil {
			for _, d := range n.DeclarationList.Declarations {
				name := declarationName(d)
				exported := n.HasModifier("ExportKeyword") || n.HasModifier("DefaultKeyword")
				if name != nil && name.Kind == "ObjectPattern" {
					init := b.expr(d.Initializer)
					s.Decls = append(s.Decls, b.bindingDeclarations(name, exported)...)
					s.Assignments = append(s.Assignments, b.bindingAssignments(name, d.Initializer, init, d.Span())...)
					continue
				}
				if name != nil && name.Kind == "ArrayPattern" {
					init := b.expr(d.Initializer)
					s.Decls = append(s.Decls, b.arrayBindingDeclarations(name, exported)...)
					s.Assignments = append(s.Assignments, b.arrayBindingAssignments(name, d.Initializer, init, d.Span())...)
					continue
				}
				decl := &Decl{
					Kind:     DeclVariable,
					Name:     nodeName(name),
					Symbol:   symbolOf(name),
					Type:     declaredType(d),
					Init:     b.expr(d.Initializer),
					Span:     d.Span(),
					Exported: exported,
				}
				s.Decls = append(s.Decls, decl)
			}
			if len(s.Decls) > 0 {
				s.Decl = s.Decls[0]
			}
		}
	case "FunctionDeclaration":
		kind := DeclFunction
		if n.HasModifier("DeclareKeyword") {
			kind = DeclAmbient
		}
		if n.Body == nil && kind != DeclAmbient {
			// An overload signature (no body) has no runtime presence; the
			// implementation with the body is the only emitted declaration.
			return nil
		}
		s.Kind = StmtFunction
		declParams, declPrelude := b.paramsWithDestructuring(n.Parameters)
		declBody := prependStatements(b.block(n.Body), declPrelude)
		// An anonymous `export default function` has no name node, so the symbol
		// must come from the declaration node itself; otherwise the function is
		// emitted under the fallback name while importers resolve the real symbol.
		declSymbol := symbolOf(declarationName(n))
		if declSymbol == "" {
			declSymbol = symbolOf(n)
		}
		s.Decl = &Decl{
			Kind:     kind,
			Name:     nodeName(declarationName(n)),
			Symbol:   declSymbol,
			Type:     declaredType(n),
			Async:    n.HasModifier("AsyncKeyword"),
			Params:   declParams,
			Body:     declBody,
			Span:     n.Span(),
			Exported: n.HasModifier("ExportKeyword") || n.HasModifier("DefaultKeyword"),
			Ambient:  kind == DeclAmbient,
		}
	case "ClassDeclaration":
		s.Kind = StmtClass
		decl := &Decl{
			Kind:     DeclClass,
			Name:     nodeName(declarationName(n)),
			Symbol:   symbolOf(declarationName(n)),
			Span:     n.Span(),
			Exported: n.HasModifier("ExportKeyword") || n.HasModifier("DefaultKeyword"),
		}
		for _, m := range n.Members {
			member := &Decl{
				Name:   nodeName(declarationName(m)),
				Symbol: symbolOf(declarationName(m)),
				Type:   m.Type,
				Span:   m.Span(),
			}
			switch m.Kind {
			case "PropertyDeclaration":
				member.Kind = DeclProperty
				member.Init = b.expr(m.Initializer)
			case "Method":
				member.Kind = DeclMethod
				member.Async = m.HasModifier("AsyncKeyword")
				methodParams, methodPrelude := b.paramsWithDestructuring(m.Parameters)
				member.Params = methodParams
				member.Body = prependStatements(b.block(m.Body), methodPrelude)
			default:
				continue
			}
			decl.Members = append(decl.Members, member)
		}
		s.Decl = decl
	case "EnumDeclaration":
		s.Kind = StmtEnum
		decl := &Decl{
			Kind:     DeclEnum,
			Name:     nodeName(declarationName(n)),
			Symbol:   symbolOf(declarationName(n)),
			Span:     n.Span(),
			Exported: n.HasModifier("ExportKeyword") || n.HasModifier("DefaultKeyword"),
		}
		for _, m := range n.Members {
			decl.Values = append(decl.Values, EnumValue{
				Name:  nodeName(declarationName(m)),
				Value: b.expr(m.Initializer),
				Span:  m.Span(),
			})
		}
		s.Decl = decl
	case "TypeOnlyDeclaration":
		s.Kind = StmtTypeOnly
		s.Decl = &Decl{Kind: DeclTypeOnly, Name: nodeName(declarationName(n)), Symbol: symbolOf(declarationName(n)), Span: n.Span()}
	case "Import":
		s.Kind = StmtImport
	case "ExpressionStatement":
		s.Kind = StmtExpression
		s.Expr = b.expr(n.Expression)
	case "Return":
		s.Kind = StmtReturn
		s.Expr = b.expr(n.Expression)
	case "Throw":
		s.Kind = StmtThrow
		s.Expr = b.expr(n.Expression)
	case "If":
		s.Kind = StmtIf
		s.Condition = b.expr(n.Condition)
		s.Body = b.block(n.Then)
		s.Else = b.block(n.Else)
	case "While":
		s.Kind = StmtWhile
		s.Condition = b.expr(n.Condition)
		s.Body = b.block(n.Body)
	case "DoWhile":
		s.Kind = StmtDoWhile
		s.Body = b.block(n.Body)
		s.Condition = b.expr(n.Condition)
	case "For":
		s.Kind = StmtFor
		s.Init = b.statement(n.Initializer)
		if n.DeclarationList != nil {
			s.Init = b.statement(&ast.Node{Kind: "VariableStatement", DeclarationList: n.DeclarationList, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End})
		} else if n.Initializer != nil && n.Initializer.Kind == "VariableDeclarationList" {
			s.Init = b.statement(&ast.Node{Kind: "VariableStatement", DeclarationList: n.Initializer, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End})
		}
		s.Condition = b.expr(n.Condition)
		s.Update = b.expr(n.Incrementor)
		s.Body = b.block(n.Body)
	case "ForOf":
		s.Kind = StmtForOf
		s.Await = n.Await
		s.ForOfInit = b.forOfBinding(n.Left, n.Right, s.Span)
		s.Right = b.expr(n.Right)
		s.Body = b.block(n.Body)
	case "Try":
		s.Kind = StmtTry
		s.Try = b.block(n.Block)
		s.Finally = b.block(n.Finally)
		if n.Catch != nil {
			varName := declarationName(n.Catch.Variable)
			s.Catch = &CatchClause{
				Binding: nodeName(varName),
				Symbol:  symbolOf(varName),
				Body:    b.block(n.Catch.Body),
				Span:    n.Catch.Span(),
			}
		}
	case "Switch":
		s.Kind = StmtSwitch
		s.Expr = b.expr(n.Expression)
		for _, c := range n.Clauses {
			clause := &CaseClause{Expression: b.expr(c.Expression), Body: b.blockFromStatements(c.Statements, c.Span()), Default: c.Kind == "DefaultClause", Span: c.Span()}
			s.Clauses = append(s.Clauses, clause)
		}
	case "Break":
		s.Kind = StmtBreak
	case "Continue":
		s.Kind = StmtContinue
	case "Block":
		s.Kind = StmtEmpty
		s.Body = b.block(n)
	default:
		s.Kind = StmtEmpty
	}
	return s
}

func (b *Builder) blockFromStatements(stmts []*ast.Node, span source.Span) *Block {
	blk := &Block{Span: span}
	for _, stmt := range stmts {
		if built := b.statement(stmt); built != nil {
			blk.Statements = append(blk.Statements, built)
		}
	}
	return blk
}

// ParseNumber parses a TypeScript numeric literal, including hex and binary forms.
func ParseNumber(text string) (float64, error) {
	text = strings.ReplaceAll(text, "_", "")
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		v, err := strconv.ParseUint(text[2:], 16, 64)
		return float64(v), err
	}
	if strings.HasPrefix(text, "0b") || strings.HasPrefix(text, "0B") {
		v, err := strconv.ParseUint(text[2:], 2, 64)
		return float64(v), err
	}
	if strings.HasPrefix(text, "0o") || strings.HasPrefix(text, "0O") {
		v, err := strconv.ParseUint(text[2:], 8, 64)
		return float64(v), err
	}
	return strconv.ParseFloat(text, 64)
}

package hir

import (
	"strconv"
	"strings"

	"github.com/dusti/ts2go/internal/frontend/ast"
	"github.com/dusti/ts2go/internal/source"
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
		kind, ok := BinaryKind(n.Operator)
		if !ok {
			return nil
		}
		e = &Expr{Kind: kind, Operator: n.Operator, Left: b.expr(n.Left), Right: b.expr(n.Right)}
	case "Unary":
		kind, ok := UnaryKind(n.Operator)
		if !ok {
			return nil
		}
		e = &Expr{Kind: kind, Operator: n.Operator, Operand: b.expr(n.Operand)}
	case "Parenthesized", "TypeWrapper":
		return b.expr(n.Expression)
	case "Conditional":
		e = &Expr{
			Kind:      ExprConditional,
			Condition: b.expr(n.Condition),
			WhenTrue:  b.expr(n.WhenTrue),
			WhenFalse: b.expr(n.WhenFalse),
		}
	case "Call":
		e = &Expr{Kind: ExprCall, Callee: b.expr(n.Callee)}
		if n.Callee != nil && n.Callee.Kind == "Identifier" && strings.HasPrefix(n.Callee.Text, "__ts2goHost_") {
			e.HostCall = strings.TrimPrefix(n.Callee.Text, "__ts2goHost_")
		}
		for _, arg := range n.Arguments {
			e.Args = append(e.Args, b.expr(arg))
		}
	case "New":
		e = &Expr{Kind: ExprNew, Callee: b.expr(n.Callee)}
		for _, arg := range n.Arguments {
			e.Args = append(e.Args, b.expr(arg))
		}
	case "Member":
		e = &Expr{Kind: ExprMember, Object: b.expr(n.Object), Name: n.Name, Computed: b.expr(n.ComputedExpr)}
	case "ArrayLiteral":
		e = &Expr{Kind: ExprArray}
		for _, item := range n.Elements {
			e.Elements = append(e.Elements, b.expr(item))
		}
	case "ObjectLiteral":
		e = &Expr{Kind: ExprObject}
		for _, prop := range n.Properties {
			name := nodeName(declarationName(prop))
			if name == "" {
				name = prop.Name
			}
			value := prop.Initializer
			if prop.Kind == "ShorthandPropertyAssignment" {
				value = prop.NameNode
			}
			e.Props = append(e.Props, Property{
				Name:     name,
				Symbol:   symbolOf(declarationName(prop)),
				Value:    b.expr(value),
				Computed: prop.Computed,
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
		e = &Expr{Kind: ExprFunction, Async: n.HasModifier("AsyncKeyword"), Params: b.params(n.Parameters), Body: body}
	case "Template":
		e = &Expr{Kind: ExprString, Text: ""}
	default:
		e = &Expr{Kind: "Unsupported", Text: n.Text}
	}
	return b.exprWithType(e, n, defaultTypeFor(n.Kind))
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
				decl := &Decl{
					Kind:     DeclVariable,
					Name:     nodeName(declarationName(d)),
					Symbol:   symbolOf(declarationName(d)),
					Type:     declaredType(d),
					Init:     b.expr(d.Initializer),
					Span:     d.Span(),
					Exported: n.HasModifier("ExportKeyword") || n.HasModifier("DefaultKeyword"),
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
		s.Kind = StmtFunction
		s.Decl = &Decl{
			Kind:     kind,
			Name:     nodeName(declarationName(n)),
			Symbol:   symbolOf(declarationName(n)),
			Type:     declaredType(n),
			Async:    n.HasModifier("AsyncKeyword"),
			Params:   b.params(n.Parameters),
			Body:     b.block(n.Body),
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
				member.Params = b.params(m.Parameters)
				member.Body = b.block(m.Body)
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
		s.ForOfInit = b.statement(n.Left)
		if n.Left != nil && n.Left.Kind == "VariableDeclarationList" {
			s.ForOfInit = b.statement(&ast.Node{Kind: "VariableStatement", DeclarationList: n.Left, File: n.File, Line: n.Line, Column: n.Column, Pos: n.Pos, End: n.End})
		}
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

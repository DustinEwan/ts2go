// Package hir defines a typed, JavaScript-semantic intermediate representation.
package hir

import (
	"strings"

	"github.com/DustinEwan/ts2go/internal/source"
)

// Expression kinds. JS-prefixed kinds are explicit semantic operations; the Go
// backend must lower them to runtime calls rather than native Go operators.
const (
	ExprNumber      = "NumberLiteral"
	ExprString      = "StringLiteral"
	ExprBool        = "BoolLiteral"
	ExprNull        = "NullLiteral"
	ExprUndefined   = "UndefinedLiteral"
	ExprIdentifier  = "Identifier"
	ExprThis        = "This"
	ExprMember      = "MemberGet"
	ExprCall        = "Call"
	ExprNew         = "New"
	ExprArray       = "ArrayLiteral"
	ExprObject      = "ObjectLiteral"
	ExprFunction    = "FunctionExpression"
	ExprConditional = "Conditional"
	ExprAwait       = "Await"

	JSArrayFrom     = "JS.ArrayFrom"
	JSAdd           = "JS.Add"
	JSSubtract      = "JS.Subtract"
	JSMultiply      = "JS.Multiply"
	JSDivide        = "JS.Divide"
	JSModulo        = "JS.Modulo"
	JSPower         = "JS.Power"
	JSStrictEqual   = "JS.StrictEqual"
	JSNotStrictEq   = "JS.NotStrictEqual"
	JSLooseEqual    = "JS.LooseEqual"
	JSNotLooseEq    = "JS.NotLooseEqual"
	JSLess          = "JS.Less"
	JSLessEqual     = "JS.LessEqual"
	JSGreater       = "JS.Greater"
	JSGreaterEqual  = "JS.GreaterEqual"
	JSLogicalAnd    = "JS.LogicalAnd"
	JSLogicalOr     = "JS.LogicalOr"
	JSNot           = "JS.Not"
	JSUnaryPlus     = "JS.UnaryPlus"
	JSUnaryMinus    = "JS.UnaryMinus"
	JSBitNot        = "JS.BitNot"
	JSBitAnd        = "JS.BitAnd"
	JSBitOr         = "JS.BitOr"
	JSBitXor        = "JS.BitXor"
	JSLeftShift     = "JS.LeftShift"
	JSRightShift    = "JS.RightShift"
	JSUnsignedShift = "JS.UnsignedRightShift"
	JSTypeOf        = "JS.TypeOf"
	JSAssign        = "JS.Assign"
	JSSpread        = "JS.Spread"
	JSPostIncrement = "JS.PostIncrement"
	JSPostDecrement = "JS.PostDecrement"
	JSPreIncrement  = "JS.PreIncrement"
	JSPreDecrement  = "JS.PreDecrement"
	JSUpdate        = "JS.Update"
	JSDateNow       = "JS.DateNow"
	JSUpdateSource  = "JS.UpdateSource"
	JSRegExpLiteral = "JS.RegExpLiteral"
	JSRegExpTest    = "JS.RegExpTest"
	JSNullish       = "JS.NullishCoalesce"
	JSInstanceOf    = "JS.InstanceOf"
	JSIn            = "JS.In"
	JSObjectRest    = "JS.ObjectRest"
	JSOptionalGet   = "JS.OptionalGet"
	JSOptionalCall  = "JS.OptionalCall"
	JSDelete        = "JS.Delete"
)

var binaryOps = map[string]string{
	"+": JSAdd, "-": JSSubtract, "*": JSMultiply, "/": JSDivide, "%": JSModulo, "**": JSPower,
	"===": JSStrictEqual, "!==": JSNotStrictEq, "==": JSLooseEqual, "!=": JSNotLooseEq,
	"<": JSLess, "<=": JSLessEqual, ">": JSGreater, ">=": JSGreaterEqual,
	"&&": JSLogicalAnd, "||": JSLogicalOr, "??": JSNullish, "=": JSAssign,
	"&": JSBitAnd, "|": JSBitOr, "^": JSBitXor,
	"<<": JSLeftShift, ">>": JSRightShift, ">>>": JSUnsignedShift,
	"instanceof": JSInstanceOf,
	"in":         JSIn,
}

var unaryOps = map[string]string{
	"!": JSNot, "+": JSUnaryPlus, "-": JSUnaryMinus, "~": JSBitNot, "typeof": JSTypeOf,
}

// BinaryKind returns the explicit HIR operation for a TypeScript binary operator.
func BinaryKind(op string) (string, bool) { k, ok := binaryOps[op]; return k, ok }

// UnaryKind returns the explicit HIR operation for a TypeScript unary operator.
func UnaryKind(op string) (string, bool) { k, ok := unaryOps[op]; return k, ok }

// UpdateKind maps a numeric ++/-- operator and its position to the explicit
// HIR update operation.
func UpdateKind(op string, prefix bool) (string, bool) {
	switch {
	case op == "++" && prefix:
		return JSPreIncrement, true
	case op == "++":
		return JSPostIncrement, true
	case op == "--" && prefix:
		return JSPreDecrement, true
	case op == "--":
		return JSPostDecrement, true
	}
	return "", false
}

type Type struct {
	ID   int
	Name string
}

type Expr struct {
	Kind       string
	Span       source.Span
	TypeID     int
	Type       string
	Symbol     string
	RegexFlags string
	Text       string
	Name       string
	Operator   string
	Async      bool
	HostCall   string

	Left        *Expr
	Right       *Expr
	Operand     *Expr
	Object      *Expr
	Computed    *Expr
	Callee      *Expr
	Condition   *Expr
	WhenTrue    *Expr
	WhenFalse   *Expr
	Args        []*Expr
	Elements    []*Expr
	Props       []Property
	Params      []*Param
	Body        *Block
	SourceIndex int
}

type Property struct {
	Name     string
	Symbol   string
	Value    *Expr
	Computed bool
	// Key, when non-nil, is the computed key expression for a computed
	// property assignment (`{ [expr]: value }`). It takes precedence over Name
	// when emitting the object literal.
	Key    *Expr
	// Spread, when non-nil, marks this entry as an object spread of the
	// given expression rather than a named property assignment.
	Spread *Expr
	Span   source.Span
}

type Param struct {
	Name     string
	Symbol   string
	Type     string
	Optional bool
	Rest     bool
	Init     *Expr
	Span     source.Span
}

type DeclKind string

const (
	DeclVariable DeclKind = "variable"
	DeclFunction DeclKind = "function"
	DeclClass    DeclKind = "class"
	DeclEnum     DeclKind = "enum"
	DeclMethod   DeclKind = "method"
	DeclProperty DeclKind = "property"
	DeclTypeOnly DeclKind = "type"
	DeclImport   DeclKind = "import"
	DeclAmbient  DeclKind = "ambient"
)

type Decl struct {
	Kind     DeclKind
	Name     string
	Symbol   string
	Type     string
	Async    bool
	Init     *Expr
	Params   []*Param
	Body     *Block
	Members  []*Decl
	Values   []EnumValue
	Exported bool
	Ambient  bool
	Span     source.Span
}

type EnumValue struct {
	Name  string
	Value *Expr
	Span  source.Span
}

type StmtKind string

const (
	StmtVariable   StmtKind = "variable"
	StmtFunction   StmtKind = "function"
	StmtClass      StmtKind = "class"
	StmtEnum       StmtKind = "enum"
	StmtTypeOnly   StmtKind = "type"
	StmtImport     StmtKind = "import"
	StmtExpression StmtKind = "expression"
	StmtReturn     StmtKind = "return"
	StmtThrow      StmtKind = "throw"
	StmtIf         StmtKind = "if"
	StmtWhile      StmtKind = "while"
	StmtDoWhile    StmtKind = "do-while"
	StmtFor        StmtKind = "for"
	StmtForOf      StmtKind = "for-of"
	StmtSwitch     StmtKind = "switch"
	StmtTry        StmtKind = "try"
	StmtBreak      StmtKind = "break"
	StmtContinue   StmtKind = "continue"
	StmtEmpty      StmtKind = "empty"
)

type Stmt struct {
	Kind        StmtKind
	Span        source.Span
	Decl        *Decl
	Decls       []*Decl
	Assignments []*Expr
	Body        *Block
	Else        *Block
	Expr        *Expr
	Condition   *Expr
	Update      *Expr
	Init        *Stmt
	Clauses     []*CaseClause

	// Try statements.
	Try     *Block
	Catch   *CatchClause
	Finally *Block

	// For-of statements. Init holds the loop variable declaration or
	// expression; Right is the iterable and Await marks `for await`.
	Right     *Expr
	Await     bool
	ForOfInit *Stmt
}

type CatchClause struct {
	Binding string
	Symbol  string
	Body    *Block
	Span    source.Span
}

type CaseClause struct {
	Expression *Expr
	Body       *Block
	Default    bool
	Span       source.Span
}

type Block struct {
	Span       source.Span
	Statements []*Stmt
}

type File struct {
	Path       string
	Span       source.Span
	Statements []*Stmt
}

type SymbolInfo struct {
	Name string
	File string
}

type Program struct {
	Files     []*File
	Entry     string
	Symbols   map[string]SymbolInfo
	Types     map[string]*Type
	TypeOrder []string
}

func (p *Program) TypeByID(id int) *Type {
	for _, t := range p.Types {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// ExportName resolves the effective exported name of a declaration. A
// `default` export uses its source file stem; an anonymous default function
// uses the literal name "default".
func (p *Program) ExportName(d *Decl) string {
	if p == nil || d == nil {
		return ""
	}
	if d.Name != "" && d.Name != "default" {
		return d.Name
	}
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt == nil {
				continue
			}
			decls := stmt.Decls
			if len(decls) == 0 && stmt.Decl != nil {
				decls = []*Decl{stmt.Decl}
			}
			for _, candidate := range decls {
				if candidate == d {
					return exportNameFromFile(f.Path)
				}
			}
		}
	}
	if d.Name != "" {
		return d.Name
	}
	return "default"
}

func exportNameFromFile(path string) string {
	base := path
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	base = strings.TrimSuffix(base, ".d.ts")
	base = strings.TrimSuffix(base, ".ts")
	var out strings.Builder
	for i := 0; i < len(base); i++ {
		c := base[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' {
			out.WriteByte(c)
		} else {
			out.WriteByte('_')
		}
	}
	if out.Len() == 0 {
		return "default"
	}
	return out.String()
}

// ExportedFunctions returns exported, non-ambient function declarations in
// source order. Library emission uses this as its single wrapper inventory.
func (p *Program) ExportedFunctions() []*Decl {
	if p == nil {
		return nil
	}
	var out []*Decl
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt == nil || stmt.Kind != StmtFunction || stmt.Decl == nil {
				continue
			}
			d := stmt.Decl
			if d.Exported && !d.Ambient && d.Kind != DeclAmbient {
				out = append(out, d)
			}
		}
	}
	return out
}

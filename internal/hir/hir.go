// Package hir defines a typed, JavaScript-semantic intermediate representation.
package hir

import "github.com/dusti/ts2go/internal/source"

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
)

var binaryOps = map[string]string{
	"+": JSAdd, "-": JSSubtract, "*": JSMultiply, "/": JSDivide, "%": JSModulo, "**": JSPower,
	"===": JSStrictEqual, "!==": JSNotStrictEq, "==": JSLooseEqual, "!=": JSNotLooseEq,
	"<": JSLess, "<=": JSLessEqual, ">": JSGreater, ">=": JSGreaterEqual,
	"&&": JSLogicalAnd, "||": JSLogicalOr, "=": JSAssign,
	"&": JSBitAnd, "|": JSBitOr, "^": JSBitXor,
	"<<": JSLeftShift, ">>": JSRightShift, ">>>": JSUnsignedShift,
}

var unaryOps = map[string]string{
	"!": JSNot, "+": JSUnaryPlus, "-": JSUnaryMinus, "~": JSBitNot, "typeof": JSTypeOf,
}

// BinaryKind returns the explicit HIR operation for a TypeScript binary operator.
func BinaryKind(op string) (string, bool) { k, ok := binaryOps[op]; return k, ok }

// UnaryKind returns the explicit HIR operation for a TypeScript unary operator.
func UnaryKind(op string) (string, bool) { k, ok := unaryOps[op]; return k, ok }

type Type struct {
	ID   int
	Name string
}

type Expr struct {
	Kind     string
	Span     source.Span
	TypeID   int
	Type     string
	Symbol   string
	Text     string
	Name     string
	Operator string
	Async    bool
	HostCall string

	Left      *Expr
	Right     *Expr
	Operand   *Expr
	Object    *Expr
	Computed  *Expr
	Callee    *Expr
	Condition *Expr
	WhenTrue  *Expr
	WhenFalse *Expr

	Args     []*Expr
	Elements []*Expr
	Props    []Property
	Params   []*Param
	Body     *Block
}

type Property struct {
	Name     string
	Symbol   string
	Value    *Expr
	Computed bool
	Span     source.Span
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
	Kind      StmtKind
	Span      source.Span
	Decl      *Decl
	Decls     []*Decl
	Expr      *Expr
	Condition *Expr
	Update    *Expr
	Init      *Stmt
	Body      *Block
	Else      *Block
	Clauses   []*CaseClause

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

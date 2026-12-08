// Package ast contains the normalized TypeScript AST snapshot format.
package ast

import "github.com/DustinEwan/ts2go/internal/source"

// SchemaVersion is the frontend snapshot schema produced by bridge.js.
// Bump it whenever the AST shape changes so stale snapshots are discarded.
const SchemaVersion = 3

// Snapshot is produced by tools/tsapi/bridge.js.
type Snapshot struct {
	SchemaVersion     int               `json:"schemaVersion"`
	TypeScriptVersion string            `json:"typescriptVersion"`
	Diagnostics       []TSDiagnostic    `json:"diagnostics"`
	Files             []File            `json:"files"`
	Symbols           map[string]Symbol `json:"symbols"`
}

type Symbol struct {
	Name string `json:"name"`
	File string `json:"file"`
	// Kind is the declaration shape the symbol names ("class" for classes
	// today). `new` expressions use it to accept imported classes.
	Kind string `json:"kind,omitempty"`
}

type TSDiagnostic struct {
	File     string `json:"file"`
	Start    int    `json:"start"`
	Length   int    `json:"length"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Code     int    `json:"code"`
	Category string `json:"category"`
	Message  string `json:"message"`
}

type File struct {
	Path string `json:"path"`
	AST  *Node  `json:"ast"`
}

// Node is a language-neutral subset of the TypeScript AST. Unused fields are nil.
type Node struct {
	Kind         string   `json:"kind"`
	OriginalKind string   `json:"originalKind"`
	File         string   `json:"-"`
	Pos          int      `json:"pos"`
	End          int      `json:"end"`
	Line         int      `json:"line"`
	Column       int      `json:"column"`
	Type         string   `json:"type"`
	TypeText     string   `json:"typeText"`
	Symbol       string   `json:"symbol"`
	Text         string   `json:"text"`
	Name         string   `json:"name"`
	NameNode     *Node    `json:"nameNode"`
	Operator     string   `json:"operator"`
	Module       string   `json:"module"`
	Imported     string   `json:"imported"`
	Local        string   `json:"local"`
	Flags        int      `json:"flags"`
	Async        bool     `json:"async"`
	Await        bool     `json:"await"`
	Thenable     bool     `json:"thenable"`
	Computed     bool     `json:"computed"`
	Optional     bool     `json:"optional"`
	Rest         bool     `json:"rest"`
	Prefix       bool     `json:"prefix"`
	Private      bool     `json:"private"`
	Raw          bool     `json:"raw"`
	RegexFlags   string   `json:"regexFlags"`
	Modifiers    []string `json:"modifiers"`

	Statements   []*Node `json:"statements"`
	Parameters   []*Node `json:"parameters"`
	Arguments    []*Node `json:"arguments"`
	Elements     []*Node `json:"elements"`
	Properties   []*Node `json:"properties"`
	Declarations []*Node `json:"declarations"`
	Named        []*Node `json:"named"`
	Members      []*Node `json:"members"`
	Heritage     []*Node `json:"heritage"`
	Clauses      []*Node `json:"clauses"`
	Spans        []*Node `json:"spans"`

	DeclarationList *Node `json:"declarationList"`
	Initializer     *Node `json:"initializer"`
	Expression      *Node `json:"expression"`
	Body            *Node `json:"body"`
	Left            *Node `json:"left"`
	Right           *Node `json:"right"`
	Operand         *Node `json:"operand"`
	Callee          *Node `json:"callee"`
	Object          *Node `json:"object"`
	ComputedExpr    *Node `json:"computedExpression"`
	Condition       *Node `json:"condition"`
	Then            *Node `json:"then"`
	Else            *Node `json:"else"`
	Incrementor     *Node `json:"incrementor"`
	WhenTrue        *Node `json:"whenTrue"`
	WhenFalse       *Node `json:"whenFalse"`
	Head            *Node `json:"head"`
	Literal         *Node `json:"literal"`
	Block           *Node `json:"block"`
	Catch           *Node `json:"catch"`
	Finally         *Node `json:"finally"`
	Variable        *Node `json:"variable"`
	DefaultName     *Node `json:"defaultName"`
}

func (n *Node) Span() source.Span {
	if n == nil {
		return source.Span{}
	}
	return source.Span{
		File:   n.File,
		Line:   n.Line,
		Column: n.Column,
		Offset: n.Pos,
		Length: n.End - n.Pos,
	}
}

func (n *Node) HasModifier(name string) bool {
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

// AnnotateFile recursively records the containing file path on every node.
func AnnotateFile(file File) File {
	if file.AST != nil {
		annotate(file.AST, file.Path)
	}
	return file
}

func annotate(n *Node, path string) {
	if n == nil {
		return
	}
	n.File = path
	for _, list := range [][]*Node{
		n.Statements, n.Parameters, n.Arguments, n.Elements, n.Properties,
		n.Declarations, n.Named, n.Members, n.Heritage, n.Clauses, n.Spans,
	} {
		for _, child := range list {
			annotate(child, path)
		}
	}
	for _, child := range []*Node{
		n.NameNode, n.DeclarationList, n.Initializer, n.Expression, n.Body, n.Left, n.Right,
		n.Operand, n.Callee, n.Object, n.ComputedExpr, n.Condition, n.Then,
		n.Else, n.Incrementor, n.WhenTrue, n.WhenFalse, n.Head, n.Literal,
		n.Block, n.Catch, n.Finally, n.Variable, n.DefaultName,
	} {
		annotate(child, path)
	}
}

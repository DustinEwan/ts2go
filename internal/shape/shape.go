// Package shape computes the static shape facts the Go backend uses to decide
// which symbols and expressions can be lowered to native Go representations.
//
// Phase A of the migration-enabler plan consolidates the previously
// hand-rolled, duplicated HIR walkers in internal/back/golang/numeric.go into
// this single package. The analysis is behavior-preserving: shape.Compute
// reproduces the exact symbol sets the old detectNumericSymbols /
// detectStringSymbols / detectArraySymbols detectors produced (pinned by
// TestLegacyDetectorEquivalence), including their historical quirks:
//
//   - numeric and array specialization are each suppressed by their own async
//     kill-switch, accumulated only from the positions the respective legacy
//     walker observed (the two walkers had different reach: the array family
//     never descends into function-expression or class-member bodies and skips
//     Init/Right/Assignments/Try/Finally), made explicit here as
//     Program.Async/Program.NumericAsync/Program.ArrayAsync so a later phase
//     can remove the kill-switch without changing the walk,
//   - array symbols that are reassigned in array-observable positions are
//     dropped,
//   - the string family has no async kill-switch (string kernels fall back to
//     dynamic dispatch for edge cases, so lowering is safe in any shape).
package shape

import (
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/hir"
)

// Shape classifies the static shape of a symbol or expression. The enum is
// the single vocabulary for shape facts; the per-family symbol sets in Program
// are the sets of symbols whose shape is the corresponding family.
type Shape int

const (
	// ShapeUnknown means the shape could not be proven statically; emission
	// falls back to the dynamic tsgo.Value ABI.
	ShapeUnknown Shape = iota
	ShapeNumber
	ShapeString
	ShapeBoolean
	ShapeArray
	ShapeObject
	ShapeFunction
)

// String returns a human-readable name for the shape (for diagnostics/tests).
func (s Shape) String() string {
	switch s {
	case ShapeNumber:
		return "number"
	case ShapeString:
		return "string"
	case ShapeBoolean:
		return "boolean"
	case ShapeArray:
		return "array"
	case ShapeObject:
		return "object"
	case ShapeFunction:
		return "function"
	default:
		return "unknown"
	}
}

// Program is the result of one shape-analysis pass over a HIR program. Each
// family set lists the symbols whose declarations prove a static shape; the
// emitter consults these sets instead of carrying bespoke detectors.
type Program struct {
	// Numeric holds symbols provably holding JS numbers (declared number or a
	// numeric-literal type), eligible for float64 specialization. Empty when
	// NumericAsync is true (legacy kill-switch, preserved verbatim in Phase A).
	Numeric map[string]bool
	// String holds variables declared string or initialized from a string
	// literal / string-typed expression. Never killed by async.
	String map[string]bool
	// Array holds variables declared T[] and initialized from an array literal
	// or a split(...) call, and not reassigned in array-observable positions.
	// Empty when ArrayAsync is true (legacy kill-switch).
	Array map[string]bool
	// Async reports whether the program contains an async construct observed
	// by the shape walk (union of the per-family observations). Carried as
	// explicit data so downstream phases can make shape decisions async-aware
	// instead of relying on the kill-switches.
	Async bool
	// NumericAsync / ArrayAsync are the per-family legacy kill-switch inputs:
	// async observed within the reach of the respective legacy walker. They
	// differ only when async appears in positions the legacy array walker
	// never visited (function-expression bodies, class-member bodies,
	// Init/Right/Assignments/Try/Finally).
	NumericAsync bool
	ArrayAsync   bool
}

// walker carries the per-family results and async observations through the
// single traversal.
type walker struct {
	numeric      map[string]bool
	strings      map[string]bool
	arrays       map[string]bool
	assigned     map[string]bool
	numericAsync bool
	arrayAsync   bool
}

// walkCtx threads the per-family visibility gates through the traversal:
//
//   - arrayBlind: positions the legacy array walker never observed (inside
//     function-expression bodies, class-member bodies, s.Init recursion,
//     s.Right/s.Assignments slots, Try/Finally): no array marking, no
//     assignment collection, no async observation.
//   - numericMemberAsync: inside an async class-member body, where the legacy
//     numeric walker skipped the member entirely (no numeric marking, no
//     async observation). The string family still observed these bodies.
type walkCtx struct {
	arrayBlind         bool
	numericMemberAsync bool
}

// Compute runs the single shape-analysis pass over the program.
func Compute(p *hir.Program) *Program {
	w := &walker{
		numeric:  make(map[string]bool),
		strings:  make(map[string]bool),
		arrays:   make(map[string]bool),
		assigned: make(map[string]bool),
	}
	for _, f := range p.Files {
		for _, s := range f.Statements {
			w.stmt(s, walkCtx{})
		}
	}
	prog := &Program{
		Numeric:      w.numeric,
		String:       w.strings,
		Array:        w.arrays,
		Async:        w.numericAsync || w.arrayAsync,
		NumericAsync: w.numericAsync,
		ArrayAsync:   w.arrayAsync,
	}
	// Legacy kill-switches: numeric and array specialization are each
	// suppressed by their own async observation (the old detectors returned
	// empty maps). These are load-bearing, not legacy conservatism: a D1
	// investigation measured that removing them makes the async example
	// diverge from the Node oracle under both lowering profiles (the async
	// Promise/generator machinery operates on boxed Values, so native scalar
	// specialization of symbols in async programs is unsound). Removing them
	// requires per-function async-aware specialization plus golden/oracle
	// re-baselining; until then they stay.
	if w.numericAsync {
		prog.Numeric = make(map[string]bool)
	}
	if w.arrayAsync {
		prog.Array = make(map[string]bool)
	}
	for symbol := range w.assigned {
		delete(prog.Array, symbol)
	}
	return prog
}

// stmt walks one statement, applying every family's marking rule at the AST
// positions the corresponding legacy walker could reach.
func (w *walker) stmt(s *hir.Stmt, ctx walkCtx) {
	if s == nil {
		return
	}
	// Variable/function declaration lists.
	if len(s.Decls) > 0 {
		w.declsFromList(s.Decls, ctx)
	}
	if s.Decl != nil {
		d := s.Decl
		if d.Async {
			// Legacy numeric/array walkers flagged async and RETURNED from the
			// decl statement; the string walker descended. Since the kill-
			// switches erase numeric/array results whenever async was observed
			// at a decl, the only family whose descent is observable here is
			// string, which the uniform descent below covers.
			w.numericAsync = true
			w.arrayAsync = true
		}
		w.declFromDecl(d, ctx)
		w.block(d.Body, ctx)
		if d.Kind == hir.DeclClass {
			for _, member := range d.Members {
				if member == nil {
					continue
				}
				mctx := walkCtx{arrayBlind: true, numericMemberAsync: member.Async}
				if !member.Async {
					// Legacy numeric walker: non-async members contributed
					// their params.
					w.addNumericParams(member.Params)
				}
				w.block(member.Body, mctx)
			}
		}
	}
	if s.Init != nil {
		// Legacy numeric/string recursed into s.Init; the array walker did not.
		w.stmt(s.Init, walkCtx{arrayBlind: true})
	}
	// Assignment collection: legacy array walker observed JSAssign identifiers
	// only in statement Expr slots of statements it reached.
	if s.Expr != nil && s.Expr.Kind == hir.JSAssign && s.Expr.Left != nil && s.Expr.Left.Kind == hir.ExprIdentifier && !ctx.arrayBlind {
		w.assigned[s.Expr.Left.Symbol] = true
	}
	// Expression slots. Legacy numeric/string visited Expr/Condition/Update/
	// Right plus Assignments; the array walker visited only Expr/Condition/
	// Update (async observed there counts for array; elsewhere it does not).
	for _, e := range []*hir.Expr{s.Expr, s.Condition, s.Update} {
		w.expr(e, ctx)
	}
	rctx := walkCtx{arrayBlind: true}
	w.expr(s.Right, rctx)
	for _, e := range s.Assignments {
		w.expr(e, rctx)
	}
	w.block(s.Body, ctx)
	w.block(s.Else, ctx)
	// Try/Finally: legacy numeric/string walked them; the array walker did not.
	tctx := walkCtx{arrayBlind: true}
	w.block(s.Try, tctx)
	w.block(s.Finally, tctx)
}

func (w *walker) block(b *hir.Block, ctx walkCtx) {
	if b == nil {
		return
	}
	for _, s := range b.Statements {
		w.stmt(s, ctx)
	}
}

func (w *walker) expr(n *hir.Expr, ctx walkCtx) {
	if n == nil {
		return
	}
	if n.Async || n.Kind == hir.ExprAwait {
		if !ctx.numericMemberAsync {
			w.numericAsync = true
		}
		if !ctx.arrayBlind {
			w.arrayAsync = true
		}
	}
	if n.Kind == hir.ExprFunction {
		if !n.Async {
			// Legacy numeric walker: non-async function expressions contributed
			// their numeric params. (For async ones the kill-switch erases the
			// numeric result anyway.)
			w.addNumericParams(n.Params)
		}
		// Legacy string walker descended into every function body; legacy
		// numeric skipped async ones (unobservable via kill-switch); legacy
		// array never descended. Inside, the array family is blind.
		w.block(n.Body, walkCtx{arrayBlind: true})
	}
	for _, child := range []*hir.Expr{n.Left, n.Right, n.Operand, n.Object, n.Computed, n.Callee, n.Condition, n.WhenTrue, n.WhenFalse} {
		w.expr(child, ctx)
	}
	for _, child := range n.Args {
		w.expr(child, ctx)
	}
}

// declsFromList applies the marking rules the legacy walkers applied to a
// statement's Decls list (variable declarations and destructuring preludes):
// numeric addDecls (any numeric-typed decl), string markDecl (DeclVariable
// only), and array T[]-with-literal/split-init marking (no kind check).
func (w *walker) declsFromList(list []*hir.Decl, ctx walkCtx) {
	for _, d := range list {
		if d == nil || d.Symbol == "" {
			continue
		}
		if !ctx.numericMemberAsync && isNumericType(d.Type) {
			w.numeric[d.Symbol] = true
		}
		if d.Kind == hir.DeclVariable {
			if d.Type == "string" || isStringExpr(d.Init) {
				w.strings[d.Symbol] = true
			}
		}
		if !ctx.arrayBlind && strings.HasSuffix(d.Type, "[]") && d.Init != nil {
			w.markArray(d)
		}
	}
}

// declFromDecl applies the marking rules the legacy walkers applied to a
// statement's single Decl (functions, classes, and the first variable decl):
// numeric DeclVariable-only marking + params, string markDecl, and NO array
// marking (the legacy array walker never marked from the s.Decl path).
func (w *walker) declFromDecl(d *hir.Decl, ctx walkCtx) {
	if d == nil || d.Symbol == "" {
		return
	}
	if ctx.numericMemberAsync {
		// Legacy numeric walker skipped async class-member bodies entirely.
		return
	}
	if d.Kind == hir.DeclVariable && isNumericType(d.Type) {
		w.numeric[d.Symbol] = true
	}
	w.addNumericParams(d.Params)
	if d.Kind == hir.DeclVariable {
		if d.Type == "string" || isStringExpr(d.Init) {
			w.strings[d.Symbol] = true
		}
	}
}

// markArray applies the array family's literal/split initialization rule.
func (w *walker) markArray(d *hir.Decl) {
	arrayLiteral := d.Init.Kind == hir.ExprArray
	splitCall := d.Init.Kind == hir.ExprCall && d.Init.Callee != nil &&
		d.Init.Callee.Kind == hir.ExprMember && d.Init.Callee.Name == "split" && len(d.Init.Args) > 0
	if arrayLiteral || splitCall {
		w.arrays[d.Symbol] = true
	}
}

func (w *walker) addNumericParams(params []*hir.Param) {
	for _, p := range params {
		if p != nil && p.Symbol != "" && p.Init == nil && isNumericType(p.Type) {
			w.numeric[p.Symbol] = true
		}
	}
}

func isNumericType(t string) bool {
	if t == "number" {
		return true
	}
	_, err := strconv.ParseFloat(t, 64)
	return err == nil
}

func isStringExpr(n *hir.Expr) bool {
	return n != nil && (n.Kind == hir.ExprString || n.Type == "string")
}

// IsNumericType reports whether a HIR type string denotes a JS number (the
// "number" keyword or a numeric-literal type). Exported for the emitter's
// expression-level checks.
func IsNumericType(t string) bool { return isNumericType(t) }

// ReturnsNumber reports whether a HIR type string is number or a function
// type returning number.
func ReturnsNumber(t string) bool {
	return t == "number" || strings.HasSuffix(t, "=> number")
}

// IsStaticStringReceiver reports whether an expression has a static string
// shape: a string literal, or an expression whose resolved type is string.
// Type-alias shapes are not resolved here and conservatively fall back to the
// dynamic dispatch.
func IsStaticStringReceiver(n *hir.Expr) bool {
	if n == nil {
		return false
	}
	return n.Kind == hir.ExprString || n.Type == "string"
}

// DetectNumericMethods collects class methods ("Class.method" keys) whose
// return type is number and every parameter is numeric.
func DetectNumericMethods(p *hir.Program) map[string]bool {
	result := make(map[string]bool)
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt.Kind != hir.StmtClass || stmt.Decl == nil {
				continue
			}
			for _, m := range stmt.Decl.Members {
				if m == nil || m.Kind != hir.DeclMethod || m.Ambient || !ReturnsNumber(m.Type) {
					continue
				}
				numeric := true
				for _, p := range m.Params {
					if p == nil || !isNumericType(p.Type) {
						numeric = false
						break
					}
				}
				if numeric {
					result[stmt.Decl.Name+"."+m.Name] = true
				}
			}
		}
	}
	return result
}

// DetectPropertySlots assigns dense numeric slots to numeric class properties,
// per class, in declaration order.
func DetectPropertySlots(p *hir.Program) map[string]int {
	result := make(map[string]int)
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt.Kind != hir.StmtClass || stmt.Decl == nil {
				continue
			}
			slot := 0
			for _, member := range stmt.Decl.Members {
				if member == nil || member.Kind != hir.DeclProperty || !isNumericType(member.Type) {
					continue
				}
				result[member.Symbol] = slot
				slot++
			}
		}
	}
	return result
}

// DetectNumericFunctions collects top-level function and class-method symbols
// that are safe to specialize to float64: a number (or number-returning
// function) return type, only plain numeric parameters (no rest/optional/
// init), and a body that only uses number-safe operations over its parameters
// and calls to other collected functions.
func DetectNumericFunctions(p *hir.Program) map[string]bool {
	candidates := make(map[*hir.Decl]bool)
	collect := func(d *hir.Decl) {
		if d == nil || d.Ambient || d.Async || d.Type == "" || !ReturnsNumber(d.Type) || len(d.Params) == 0 {
			return
		}
		for _, param := range d.Params {
			if !isNumericType(param.Type) || param.Init != nil || param.Rest || param.Optional {
				return
			}
		}
		candidates[d] = true
	}
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			switch stmt.Kind {
			case hir.StmtFunction:
				collect(stmt.Decl)
			case hir.StmtClass:
				for _, member := range stmt.Decl.Members {
					collect(member)
				}
			}
		}
	}

	valid := make(map[string]bool)
	for d := range candidates {
		scope := make(map[string]bool)
		for _, param := range d.Params {
			scope[param.Symbol] = true
		}
		if SafeBlock(d.Body, candidates, scope) {
			valid[d.Symbol] = true
		}
	}
	return valid
}

// DetectMethodFunctions maps "ClassName.method" to the emitted Go symbol of
// the method's JS-visible function value. nameFn is supplied by the emitter so
// this package holds no naming knowledge.
func DetectMethodFunctions(p *hir.Program, nameFn func(class *hir.Decl, member string) string) map[string]string {
	result := make(map[string]string)
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt.Kind != hir.StmtClass || stmt.Decl == nil {
				continue
			}
			for _, member := range stmt.Decl.Members {
				if member == nil || member.Kind != hir.DeclMethod || member.Ambient || member.Name == "" {
					continue
				}
				result[stmt.Decl.Name+"."+member.Name] = nameFn(stmt.Decl, member.Name) + "__fn"
			}
		}
	}
	return result
}

// SafeBlock reports whether a function body only uses number-safe operations:
// numeric-typed variable declarations, arithmetic/comparison over numeric
// values, and calls to candidate functions. scope tracks numeric-typed
// symbols in scope (parameters and previously declared locals).
func SafeBlock(block *hir.Block, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
	if block == nil {
		return false
	}
	for _, stmt := range block.Statements {
		switch stmt.Kind {
		case hir.StmtVariable:
			if len(stmt.Decls) == 0 && stmt.Decl == nil {
				return false
			}
			decls := stmt.Decls
			if len(decls) == 0 {
				decls = []*hir.Decl{stmt.Decl}
			}
			for _, d := range decls {
				if d == nil || d.Name == "" || !isNumericType(d.Type) || !SafeExpr(d.Init, candidates, scope) {
					return false
				}
				scope[d.Symbol] = true
			}
		case hir.StmtExpression:
			if !SafeExpr(stmt.Expr, candidates, scope) {
				return false
			}
		case hir.StmtReturn:
			if !SafeExpr(stmt.Expr, candidates, scope) {
				return false
			}
		case hir.StmtIf:
			if !SafeBool(stmt.Condition, candidates, scope) ||
				!SafeBlock(stmt.Body, candidates, scope) ||
				(stmt.Else != nil && !SafeBlock(stmt.Else, candidates, scope)) {
				return false
			}
		case hir.StmtWhile, hir.StmtDoWhile:
			if !SafeBool(stmt.Condition, candidates, scope) || !SafeBlock(stmt.Body, candidates, scope) {
				return false
			}
		case hir.StmtFor:
			if stmt.Init != nil && stmt.Init.Kind == hir.StmtVariable {
				decls := stmt.Init.Decls
				if len(decls) == 0 && stmt.Init.Decl != nil {
					decls = []*hir.Decl{stmt.Init.Decl}
				}
				for _, d := range decls {
					if d == nil || !isNumericType(d.Type) || !SafeExpr(d.Init, candidates, scope) {
						return false
					}
					scope[d.Symbol] = true
				}
			} else if stmt.Init != nil && stmt.Init.Expr != nil && !SafeExpr(stmt.Init.Expr, candidates, scope) {
				return false
			}
			if !SafeBool(stmt.Condition, candidates, scope) ||
				(stmt.Update != nil && !SafeExpr(stmt.Update, candidates, scope)) ||
				!SafeBlock(stmt.Body, candidates, scope) {
				return false
			}
		case hir.StmtEmpty:
			// no-op
		default:
			return false
		}
	}
	return true
}

// SafeExpr reports whether an expression is number-safe given the candidate
// function set and the numeric scope.
func SafeExpr(n *hir.Expr, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case hir.ExprNumber:
		return true
	case hir.ExprIdentifier:
		return isNumericType(n.Type) && scope[n.Symbol]
	case hir.JSAdd, hir.JSSubtract, hir.JSMultiply, hir.JSDivide, hir.JSModulo, hir.JSUnaryMinus:
		if n.Kind == hir.JSUnaryMinus {
			return SafeExpr(n.Operand, candidates, scope)
		}
		return SafeExpr(n.Left, candidates, scope) && SafeExpr(n.Right, candidates, scope)
	case hir.JSAssign:
		if n.Left != nil && n.Left.Kind == hir.ExprIdentifier && scope[n.Left.Symbol] &&
			isNumericType(n.Left.Type) {
			return SafeExpr(n.Right, candidates, scope)
		}
		if n.Left != nil && n.Left.Kind == hir.ExprMember && n.Left.Computed != nil &&
			n.Left.Object != nil && strings.HasSuffix(n.Left.Object.Type, "[]") &&
			n.Left.Computed.Kind == hir.ExprMember && n.Left.Computed.Name == "length" {
			return SafeExpr(n.Right, candidates, scope)
		}
		return false
	case hir.ExprCall:
		if n.Callee == nil || n.Callee.Kind != hir.ExprIdentifier || !candidatesBySymbol(candidates, n.Callee.Symbol) {
			return false
		}
		if !isNumericType(n.Type) {
			return false
		}
		for _, arg := range n.Args {
			if !SafeExpr(arg, candidates, scope) {
				return false
			}
		}
		return true
	}
	return false
}

// SafeBool reports whether a boolean expression is built only from number-safe
// comparisons and boolean combinations thereof.
func SafeBool(n *hir.Expr, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual,
		hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq:
		return SafeExpr(n.Left, candidates, scope) && SafeExpr(n.Right, candidates, scope)
	case hir.JSNot:
		return SafeBool(n.Operand, candidates, scope)
	case hir.JSLogicalAnd, hir.JSLogicalOr:
		return SafeBool(n.Left, candidates, scope) && SafeBool(n.Right, candidates, scope)
	}
	return false
}

func candidatesBySymbol(candidates map[*hir.Decl]bool, symbol string) bool {
	for d, ok := range candidates {
		if ok && d.Symbol == symbol {
			return true
		}
	}
	return false
}

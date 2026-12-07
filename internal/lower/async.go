package lower

import "github.com/DustinEwan/ts2go/internal/hir"

// hasTopLevelAwait reports whether any await executes as part of program
// initialization. Awaits inside function bodies belong to those functions and
// must not make the synthetic program entry asynchronous.
func hasTopLevelAwait(p *hir.Program) bool {
	if p == nil {
		return false
	}
	for _, f := range p.Files {
		if f == nil {
			continue
		}
		for _, s := range f.Statements {
			if stmtHasAwait(s) {
				return true
			}
		}
	}
	return false
}

func stmtHasAwait(s *hir.Stmt) bool {
	if s == nil {
		return false
	}
	// Function declarations and classes introduce their own async scopes;
	// their bodies are not evaluated as part of top-level control flow.
	if s.Kind == hir.StmtFunction || s.Kind == hir.StmtClass {
		return false
	}
	for _, d := range s.Decls {
		if exprHasAwait(d.Init) {
			return true
		}
	}
	if exprHasAwait(s.Expr) || exprHasAwait(s.Condition) || exprHasAwait(s.Update) ||
		exprHasAwait(s.Right) || stmtHasAwait(s.Init) || stmtHasAwait(s.ForOfInit) {
		return true
	}
	if blockHasAwait(s.Body) || blockHasAwait(s.Else) || blockHasAwait(s.Try) || blockHasAwait(s.Finally) {
		return true
	}
	if s.Catch != nil && blockHasAwait(s.Catch.Body) {
		return true
	}
	for _, c := range s.Clauses {
		if exprHasAwait(c.Expression) || blockHasAwait(c.Body) {
			return true
		}
	}
	return false
}

func blockHasAwait(b *hir.Block) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Statements {
		if stmtHasAwait(s) {
			return true
		}
	}
	return false
}

func exprHasAwait(e *hir.Expr) bool {
	if e == nil {
		return false
	}
	if e.Kind == hir.ExprAwait {
		return true
	}
	// Nested functions have their own async scope, even when the outer
	// function is async.
	if e.Kind == hir.ExprFunction {
		return false
	}
	return exprHasAwait(e.Left) || exprHasAwait(e.Right) || exprHasAwait(e.Operand) ||
		exprHasAwait(e.Object) || exprHasAwait(e.Computed) || exprHasAwait(e.Callee) ||
		exprHasAwait(e.Condition) || exprHasAwait(e.WhenTrue) || exprHasAwait(e.WhenFalse) ||
		exprListHasAwait(e.Args) || exprListHasAwait(e.Elements) || exprPropsHaveAwait(e.Props)
}

func exprListHasAwait(list []*hir.Expr) bool {
	for _, e := range list {
		if exprHasAwait(e) {
			return true
		}
	}
	return false
}

func exprPropsHaveAwait(props []hir.Property) bool {
	for _, p := range props {
		if exprHasAwait(p.Value) {
			return true
		}
	}
	return false
}

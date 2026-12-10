package golang

import (
	"strings"

	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/shape"
)

func (e *emitter) numericCallbackExpr(n *hir.Expr) (string, bool) {
	if n == nil {
		return "", false
	}
	if name := e.hoistedFuncs[n]; name != "" && e.hoistedNumeric[n] {
		return name, true
	}
	if n.Kind != hir.ExprFunction || !shape.SafeBlock(n.Body, nil, nil) {
		return "", false
	}
	value, ok := e.emitNumericCallback(n)
	if ok && strings.HasSuffix(value, "\n") {
		value = strings.TrimRight(value, "\n") + ","
	}
	return value, ok
}

// hoistLoopFunctions emits loop-invariant function expressions before a loop
// and returns a function that removes the temporary mappings afterwards.
func (e *emitter) hoistLoopFunctions(s *hir.Stmt) func() {
	locals := loopLocals(s)
	added := make(map[*hir.Expr]string)
	for _, fn := range loopFunctionExprs(s) {
		if e.hoistedFuncs[fn] != "" {
			continue
		}
		captures := functionCaptures(fn)
		unsafe := false
		for symbol := range captures {
			if locals[symbol] {
				unsafe = true
				break
			}
		}
		if unsafe {
			continue
		}
		name := e.unique("fn")
		value, numeric := e.emitNumericCallback(fn)
		if !numeric {
			value = e.expr(fn)
		}
		e.line("%s := %s", name, value)
		e.hoistedFuncs[fn] = name
		e.hoistedNumeric[fn] = numeric
		added[fn] = name
	}
	return func() {
		for fn := range added {
			delete(e.hoistedFuncs, fn)
			delete(e.hoistedNumeric, fn)
		}
	}
}

// This file implements a small loop-invariant function-expression hoist. It is
// used by the emitter to avoid rebuilding closures whose captured values are
// fixed for the duration of a loop.

func walkExprs(n *hir.Expr, visit func(*hir.Expr)) {
	if n == nil {
		return
	}
	visit(n)
	for _, child := range []*hir.Expr{
		n.Left, n.Right, n.Operand, n.Object, n.Computed, n.Callee,
		n.Condition, n.WhenTrue, n.WhenFalse,
	} {
		walkExprs(child, visit)
	}
	for _, child := range n.Args {
		walkExprs(child, visit)
	}
	for _, child := range n.Elements {
		walkExprs(child, visit)
	}
	for i := range n.Props {
		walkExprs(n.Props[i].Value, visit)
	}
}

func walkStmts(s *hir.Stmt, visitExpr func(*hir.Expr), visitDecl func(*hir.Decl)) {
	if s == nil {
		return
	}
	for _, d := range s.Decls {
		walkDecl(d, visitExpr, visitDecl)
	}
	if s.Decl != nil {
		walkDecl(s.Decl, visitExpr, visitDecl)
	}
	walkStmts(s.Init, visitExpr, visitDecl)
	walkStmts(s.ForOfInit, visitExpr, visitDecl)
	for _, e := range []*hir.Expr{s.Expr, s.Condition, s.Update, s.Right} {
		walkExprs(e, visitExpr)
	}
	for _, e := range s.Assignments {
		walkExprs(e, visitExpr)
	}
	for _, b := range []*hir.Block{s.Body, s.Else, s.Try, s.Finally} {
		walkBlock(b, visitExpr, visitDecl)
	}
	for _, c := range s.Clauses {
		walkExprs(c.Expression, visitExpr)
		walkBlock(c.Body, visitExpr, visitDecl)
	}
	if s.Catch != nil {
		walkBlock(s.Catch.Body, visitExpr, visitDecl)
	}
}

func walkDecl(d *hir.Decl, visitExpr func(*hir.Expr), visitDecl func(*hir.Decl)) {
	if d == nil {
		return
	}
	visitDecl(d)
	walkExprs(d.Init, visitExpr)
	for _, p := range d.Params {
		if p != nil {
			walkExprs(p.Init, visitExpr)
		}
	}
	for _, m := range d.Members {
		walkDecl(m, visitExpr, visitDecl)
	}
	walkBlock(d.Body, visitExpr, visitDecl)
}

func walkBlock(b *hir.Block, visitExpr func(*hir.Expr), visitDecl func(*hir.Decl)) {
	if b == nil {
		return
	}
	for _, s := range b.Statements {
		walkStmts(s, visitExpr, visitDecl)
	}
}

// functionCaptures returns symbols referenced by a function expression that
// are not declared inside it.
func functionCaptures(fn *hir.Expr) map[string]bool {
	local := make(map[string]bool)
	for _, p := range fn.Params {
		if p != nil && p.Symbol != "" {
			local[p.Symbol] = true
		}
	}
	walkBlock(fn.Body, func(n *hir.Expr) {
		if n.Kind == hir.ExprFunction || n.Kind == hir.ExprIdentifier {
			if n.Symbol != "" && !local[n.Symbol] {
				local[n.Symbol] = true
			}
		}
	}, func(d *hir.Decl) {
		if d != nil && d.Symbol != "" {
			local[d.Symbol] = true
		}
	})
	return local
}

// loopLocals returns symbols declared or assigned inside the loop body. A
// function that captures one of these cannot be hoisted out of the loop.
func loopLocals(s *hir.Stmt) map[string]bool {
	result := make(map[string]bool)
	visitExpr := func(n *hir.Expr) {
		if n == nil || n.Kind == hir.ExprFunction || n.Kind == hir.ExprMember {
			return
		}
		if n.Kind == hir.JSAssign && n.Left != nil && n.Left.Kind == hir.ExprIdentifier && n.Left.Symbol != "" {
			result[n.Left.Symbol] = true
		}
	}
	visitDecl := func(d *hir.Decl) {
		if d == nil || d.Symbol == "" {
			return
		}
		result[d.Symbol] = true
	}
	walkStmts(s, visitExpr, visitDecl)
	return result
}

func loopFunctionExprs(s *hir.Stmt) []*hir.Expr {
	var result []*hir.Expr
	visitExpr := func(n *hir.Expr) {
		if n != nil && n.Kind == hir.ExprFunction && !n.Async {
			result = append(result, n)
		}
	}
	walkStmts(s, visitExpr, func(*hir.Decl) {})
	return result
}

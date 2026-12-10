package shape_test

// Verbatim copies of the legacy detectors from internal/back/golang/numeric.go
// as they existed before Phase A (A2/A3). These pin the exact behavior that
// internal/shape.Compute must reproduce; they are deliberately kept verbatim
// (including historical quirks) so the equivalence test in
// equivalence_test.go can detect any drift.

import (
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/hir"
)

func legacyIsNumericType(t string) bool {
	if t == "number" {
		return true
	}
	_, err := strconv.ParseFloat(t, 64)
	return err == nil
}

func legacyReturnsNumber(t string) bool {
	return t == "number" || strings.HasSuffix(t, "=> number")
}

func legacyAddParams(params []*hir.Param, out map[string]bool) {
	for _, p := range params {
		if p != nil && p.Init == nil && legacyIsNumericType(p.Type) {
			out[p.Symbol] = true
		}
	}
}

func legacyDetectNumericSymbols(p *hir.Program) map[string]bool {
	result := make(map[string]bool)
	hasAsync := false
	addDecls := func(decls []*hir.Decl) {
		for _, d := range decls {
			if d != nil && legacyIsNumericType(d.Type) {
				result[d.Symbol] = true
			}
		}
	}
	var walkExpr func(*hir.Expr)
	var walkBlock func(*hir.Block, map[string]bool, func(*hir.Expr))
	var walkStmt func(*hir.Stmt)
	walkBlock = func(block *hir.Block, out map[string]bool, we func(*hir.Expr)) {
		if block == nil {
			return
		}
		for _, s := range block.Statements {
			walkStmt(s)
		}
	}
	walkStmt = func(s *hir.Stmt) {
		if s == nil {
			return
		}
		if len(s.Decls) > 0 {
			addDecls(s.Decls)
		}
		if s.Decl != nil {
			if s.Decl.Async {
				hasAsync = true
				return
			}
			if s.Decl.Kind == hir.DeclVariable && legacyIsNumericType(s.Decl.Type) {
				result[s.Decl.Symbol] = true
			}
			legacyAddParams(s.Decl.Params, result)
			walkBlock(s.Decl.Body, result, walkExpr)
			if s.Decl.Kind == hir.DeclClass {
				for _, member := range s.Decl.Members {
					if member != nil && !member.Async {
						legacyAddParams(member.Params, result)
						walkBlock(member.Body, result, walkExpr)
					}
				}
			}
		}
		if s.Init != nil {
			walkStmt(s.Init)
		}
		for _, expr := range []*hir.Expr{s.Expr, s.Condition, s.Update, s.Right} {
			walkExpr(expr)
		}
		for _, expr := range s.Assignments {
			walkExpr(expr)
		}
		walkBlock(s.Body, result, walkExpr)
		walkBlock(s.Else, result, walkExpr)
		walkBlock(s.Try, result, walkExpr)
		walkBlock(s.Finally, result, walkExpr)
	}
	walkExpr = func(n *hir.Expr) {
		if n == nil {
			return
		}
		if n.Async || n.Kind == hir.ExprAwait {
			hasAsync = true
		}
		if n.Kind == hir.ExprFunction {
			if n.Async {
				return
			}
			legacyAddParams(n.Params, result)
			walkBlock(n.Body, result, walkExpr)
		}
		walkExpr(n.Left)
		walkExpr(n.Right)
		walkExpr(n.Operand)
		walkExpr(n.Object)
		walkExpr(n.Computed)
		walkExpr(n.Callee)
		walkExpr(n.Condition)
		walkExpr(n.WhenTrue)
		walkExpr(n.WhenFalse)
		for _, arg := range n.Args {
			walkExpr(arg)
		}
	}
	for _, f := range p.Files {
		for _, s := range f.Statements {
			walkStmt(s)
		}
	}
	if hasAsync {
		return make(map[string]bool)
	}
	return result
}

func legacyDetectStringSymbols(p *hir.Program) map[string]bool {
	result := make(map[string]bool)
	isStringExpr := func(n *hir.Expr) bool {
		return n != nil && (n.Kind == hir.ExprString || n.Type == "string")
	}
	var walkExpr func(*hir.Expr)
	var walkBlock func(*hir.Block)
	var walkStmt func(*hir.Stmt)
	markDecl := func(d *hir.Decl) {
		if d == nil || d.Symbol == "" || d.Kind != hir.DeclVariable {
			return
		}
		if d.Type == "string" || isStringExpr(d.Init) {
			result[d.Symbol] = true
		}
	}
	walkBlock = func(block *hir.Block) {
		if block == nil {
			return
		}
		for _, s := range block.Statements {
			walkStmt(s)
		}
	}
	walkStmt = func(s *hir.Stmt) {
		if s == nil {
			return
		}
		for _, d := range s.Decls {
			markDecl(d)
		}
		if s.Decl != nil {
			markDecl(s.Decl)
			walkBlock(s.Decl.Body)
			if s.Decl.Kind == hir.DeclClass {
				for _, member := range s.Decl.Members {
					if member != nil {
						walkBlock(member.Body)
					}
				}
			}
		}
		if s.Init != nil {
			walkStmt(s.Init)
		}
		for _, expr := range []*hir.Expr{s.Expr, s.Condition, s.Update, s.Right} {
			walkExpr(expr)
		}
		for _, expr := range s.Assignments {
			walkExpr(expr)
		}
		walkBlock(s.Body)
		walkBlock(s.Else)
		walkBlock(s.Try)
		walkBlock(s.Finally)
	}
	walkExpr = func(n *hir.Expr) {
		if n == nil {
			return
		}
		if n.Kind == hir.ExprFunction {
			walkBlock(n.Body)
		}
		walkExpr(n.Left)
		walkExpr(n.Right)
		walkExpr(n.Operand)
		walkExpr(n.Object)
		walkExpr(n.Computed)
		walkExpr(n.Callee)
		walkExpr(n.Condition)
		walkExpr(n.WhenTrue)
		walkExpr(n.WhenFalse)
		for _, arg := range n.Args {
			walkExpr(arg)
		}
	}
	for _, f := range p.Files {
		for _, s := range f.Statements {
			walkStmt(s)
		}
	}
	return result
}

func legacyDetectArraySymbols(p *hir.Program) map[string]bool {
	result := make(map[string]bool)
	assigned := make(map[string]bool)
	hasAsync := false
	var walkExpr func(*hir.Expr)
	var walkBlock func(*hir.Block)
	var walkStmt func(*hir.Stmt)
	walkBlock = func(block *hir.Block) {
		if block == nil {
			return
		}
		for _, s := range block.Statements {
			walkStmt(s)
		}
	}
	walkStmt = func(s *hir.Stmt) {
		if s == nil {
			return
		}
		for _, d := range s.Decls {
			if d == nil || d.Symbol == "" || !strings.HasSuffix(d.Type, "[]") || d.Init == nil {
				continue
			}
			arrayLiteral := d.Init.Kind == hir.ExprArray
			splitCall := d.Init.Kind == hir.ExprCall && d.Init.Callee != nil &&
				d.Init.Callee.Kind == hir.ExprMember && d.Init.Callee.Name == "split" && len(d.Init.Args) > 0
			if arrayLiteral || splitCall {
				result[d.Symbol] = true
			}
		}
		if s.Decl != nil {
			if s.Decl.Async {
				hasAsync = true
				return
			}
			walkBlock(s.Decl.Body)
		}
		if s.Expr != nil && s.Expr.Kind == hir.JSAssign && s.Expr.Left != nil && s.Expr.Left.Kind == hir.ExprIdentifier {
			assigned[s.Expr.Left.Symbol] = true
		}
		walkExpr(s.Expr)
		walkExpr(s.Condition)
		walkExpr(s.Update)
		walkBlock(s.Body)
		walkBlock(s.Else)
	}
	walkExpr = func(n *hir.Expr) {
		if n == nil {
			return
		}
		if n.Async || n.Kind == hir.ExprAwait {
			hasAsync = true
		}
		walkExpr(n.Left)
		walkExpr(n.Right)
		walkExpr(n.Operand)
		walkExpr(n.Object)
		walkExpr(n.Computed)
		walkExpr(n.Callee)
		walkExpr(n.Condition)
		walkExpr(n.WhenTrue)
		walkExpr(n.WhenFalse)
		for _, arg := range n.Args {
			walkExpr(arg)
		}
	}
	for _, f := range p.Files {
		for _, s := range f.Statements {
			walkStmt(s)
		}
	}
	if hasAsync {
		return make(map[string]bool)
	}
	for symbol := range assigned {
		delete(result, symbol)
	}
	return result
}

func legacyDetectNumericMethods(p *hir.Program) map[string]bool {
	result := make(map[string]bool)
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt.Kind != hir.StmtClass || stmt.Decl == nil {
				continue
			}
			for _, m := range stmt.Decl.Members {
				if m == nil || m.Kind != hir.DeclMethod || m.Ambient || !legacyReturnsNumber(m.Type) {
					continue
				}
				numeric := true
				for _, p := range m.Params {
					if p == nil || !legacyIsNumericType(p.Type) {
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

func legacyDetectPropertySlots(p *hir.Program) map[string]int {
	result := make(map[string]int)
	for _, f := range p.Files {
		for _, stmt := range f.Statements {
			if stmt.Kind != hir.StmtClass || stmt.Decl == nil {
				continue
			}
			slot := 0
			for _, member := range stmt.Decl.Members {
				if member == nil || member.Kind != hir.DeclProperty || !legacyIsNumericType(member.Type) {
					continue
				}
				result[member.Symbol] = slot
				slot++
			}
		}
	}
	return result
}

func legacyDetectNumericFunctions(p *hir.Program) map[string]bool {
	candidates := make(map[*hir.Decl]bool)
	collect := func(d *hir.Decl) {
		if d == nil || d.Ambient || d.Async || d.Type == "" || !legacyReturnsNumber(d.Type) || len(d.Params) == 0 {
			return
		}
		for _, param := range d.Params {
			if !legacyIsNumericType(param.Type) || param.Init != nil || param.Rest || param.Optional {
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
		if legacyNumericSafeBlock(d.Body, candidates, scope) {
			valid[d.Symbol] = true
		}
	}
	return valid
}

func legacyNumericSafeBlock(block *hir.Block, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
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
				if d == nil || d.Name == "" || !legacyIsNumericType(d.Type) || !legacyNumericSafeExpr(d.Init, candidates, scope) {
					return false
				}
				scope[d.Symbol] = true
			}
		case hir.StmtExpression:
			if !legacyNumericSafeExpr(stmt.Expr, candidates, scope) {
				return false
			}
		case hir.StmtReturn:
			if !legacyNumericSafeExpr(stmt.Expr, candidates, scope) {
				return false
			}
		case hir.StmtIf:
			if !legacyNumericBoolSafe(stmt.Condition, candidates, scope) ||
				!legacyNumericSafeBlock(stmt.Body, candidates, scope) ||
				(stmt.Else != nil && !legacyNumericSafeBlock(stmt.Else, candidates, scope)) {
				return false
			}
		case hir.StmtWhile, hir.StmtDoWhile:
			if !legacyNumericBoolSafe(stmt.Condition, candidates, scope) || !legacyNumericSafeBlock(stmt.Body, candidates, scope) {
				return false
			}
		case hir.StmtFor:
			if stmt.Init != nil && stmt.Init.Kind == hir.StmtVariable {
				decls := stmt.Init.Decls
				if len(decls) == 0 && stmt.Init.Decl != nil {
					decls = []*hir.Decl{stmt.Init.Decl}
				}
				for _, d := range decls {
					if d == nil || !legacyIsNumericType(d.Type) || !legacyNumericSafeExpr(d.Init, candidates, scope) {
						return false
					}
					scope[d.Symbol] = true
				}
			} else if stmt.Init != nil && stmt.Init.Expr != nil && !legacyNumericSafeExpr(stmt.Init.Expr, candidates, scope) {
				return false
			}
			if !legacyNumericBoolSafe(stmt.Condition, candidates, scope) ||
				(stmt.Update != nil && !legacyNumericSafeExpr(stmt.Update, candidates, scope)) ||
				!legacyNumericSafeBlock(stmt.Body, candidates, scope) {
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

func legacyNumericSafeExpr(n *hir.Expr, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case hir.ExprNumber:
		return true
	case hir.ExprIdentifier:
		return legacyIsNumericType(n.Type) && scope[n.Symbol]
	case hir.JSAdd, hir.JSSubtract, hir.JSMultiply, hir.JSDivide, hir.JSModulo, hir.JSUnaryMinus:
		if n.Kind == hir.JSUnaryMinus {
			return legacyNumericSafeExpr(n.Operand, candidates, scope)
		}
		return legacyNumericSafeExpr(n.Left, candidates, scope) && legacyNumericSafeExpr(n.Right, candidates, scope)
	case hir.JSAssign:
		if n.Left != nil && n.Left.Kind == hir.ExprIdentifier && scope[n.Left.Symbol] && legacyIsNumericType(n.Left.Type) {
			return legacyNumericSafeExpr(n.Right, candidates, scope)
		}
		if n.Left != nil && n.Left.Kind == hir.ExprMember && n.Left.Computed != nil &&
			n.Left.Object != nil && strings.HasSuffix(n.Left.Object.Type, "[]") &&
			n.Left.Computed.Kind == hir.ExprMember && n.Left.Computed.Name == "length" {
			return legacyNumericSafeExpr(n.Right, candidates, scope)
		}
		return false
	case hir.ExprCall:
		if n.Callee == nil || n.Callee.Kind != hir.ExprIdentifier || !legacyCandidatesBySymbol(candidates, n.Callee.Symbol) {
			return false
		}
		if !legacyIsNumericType(n.Type) {
			return false
		}
		for _, arg := range n.Args {
			if !legacyNumericSafeExpr(arg, candidates, scope) {
				return false
			}
		}
		return true
	}
	return false
}

func legacyNumericBoolSafe(n *hir.Expr, candidates map[*hir.Decl]bool, scope map[string]bool) bool {
	if n == nil {
		return false
	}
	switch n.Kind {
	case hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual,
		hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq:
		return legacyNumericSafeExpr(n.Left, candidates, scope) && legacyNumericSafeExpr(n.Right, candidates, scope)
	case hir.JSNot:
		return legacyNumericBoolSafe(n.Operand, candidates, scope)
	case hir.JSLogicalAnd, hir.JSLogicalOr:
		return legacyNumericBoolSafe(n.Left, candidates, scope) && legacyNumericBoolSafe(n.Right, candidates, scope)
	}
	return false
}

func legacyCandidatesBySymbol(candidates map[*hir.Decl]bool, symbol string) bool {
	for d, ok := range candidates {
		if ok && d.Symbol == symbol {
			return true
		}
	}
	return false
}

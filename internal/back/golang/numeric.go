package golang

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/shape"
)

// This file implements a narrow, correctness-preserving numeric specialization
// for functions whose parameters and return type are numbers and whose bodies
// only use number literals, numeric locals, arithmetic, comparisons, calls to
// other specialized functions, and simple control flow. Such functions get a
// float64 helper; the normal tsgo.Value function remains as the JS-visible ABI.

func isNumericType(t string) bool {
	return shape.IsNumericType(t)
}

func returnsNumber(t string) bool {
	return shape.ReturnsNumber(t)
}

func (e *emitter) emitNumericMethodDeclaration(class, method *hir.Decl) {
	name := e.methodValueName(class, method.Name) + "__num"
	params := []string{"this tsgo.Value"}
	for _, p := range method.Params {
		params = append(params, fmt.Sprintf("%s float64", e.valueName(p.Symbol, p.Name)))
	}
	e.line("func %s(%s) float64 {", name, strings.Join(params, ", "))
	e.indent++
	e.numericScope = true
	e.emitNumericBlock(method.Body)
	e.numericScope = false
	e.indent--
	e.line("}")
}

// emitNumericCallback renders a one-parameter numeric arrow function as a Go
// func(float64) float64 expression for specialized promise reactions.
func (e *emitter) emitNumericCallback(fn *hir.Expr) (string, bool) {
	if fn == nil || fn.Kind != hir.ExprFunction || fn.Async || len(fn.Params) != 1 ||
		fn.Params[0] == nil || !returnsNumber(fn.Type) || !isNumericType(fn.Params[0].Type) {
		return "", false
	}
	savedOut := e.out.String()
	e.out.Reset()
	savedIndent := e.indent
	e.indent = 0
	param := fn.Params[0]
	symbol := param.Symbol
	oldNumeric, hadNumeric := e.numericSymbols[symbol]
	oldScope := e.numericScope
	e.numericSymbols[symbol] = true
	e.numericScope = true

	arg := e.unique("numarg")
	name := e.valueName(symbol, param.Name)
	e.line("func(%s float64) float64 {", arg)
	e.indent++
	e.line("%s := %s", name, arg)
	e.line("_ = %s", name)
	e.emitNumericBlock(fn.Body)
	e.indent--
	e.line("}")
	result := e.out.String()

	e.out.Reset()
	e.out.WriteString(savedOut)
	e.indent = savedIndent
	if hadNumeric {
		e.numericSymbols[symbol] = oldNumeric
	} else {
		delete(e.numericSymbols, symbol)
	}
	e.numericScope = oldScope
	return result, true
}

func (e *emitter) numericSafe(n *hir.Expr) bool {
	if shape.SafeExpr(n, nil, e.numericSymbols) {
		return true
	}
	if n == nil {
		return false
	}
	if n.Kind == hir.ExprMember && n.Computed != nil && isNumericType(n.Type) && n.Object != nil &&
		n.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Object.Symbol] {
		return e.numericSafe(n.Computed)
	}
	if n.Kind == hir.ExprMember && n.Computed == nil && n.Name == "length" && isNumericType(n.Type) && n.Object != nil {
		if n.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Object.Symbol] {
			return true
		}
		if n.Object.Type == "string" {
			return true
		}
	}
	switch n.Kind {
	case hir.JSAdd, hir.JSSubtract, hir.JSMultiply, hir.JSDivide, hir.JSModulo:
		return e.numericSafe(n.Left) && e.numericSafe(n.Right)
	case hir.JSUnaryMinus:
		return e.numericSafe(n.Operand)
	case hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq, hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual:
		return e.numericSafe(n.Left) && e.numericSafe(n.Right)
	}
	return false
}

func (e *emitter) emitNumericFunctionDeclaration(d *hir.Decl) {
	name := e.valueName(d.Symbol, d.Name) + "__num"
	params := make([]string, 0, len(d.Params))
	for _, p := range d.Params {
		params = append(params, e.valueName(p.Symbol, p.Name)+" float64")
	}
	e.line("func %s(%s) float64 {", name, strings.Join(params, ", "))
	e.indent++
	e.numericScope = true
	e.emitNumericBlock(d.Body)
	e.numericScope = false
	e.indent--
	e.line("}")
}

func (e *emitter) emitNumericBlock(block *hir.Block) {
	if block == nil {
		e.line("return 0")
		return
	}
	for _, stmt := range block.Statements {
		switch stmt.Kind {
		case hir.StmtVariable:
			decls := stmt.Decls
			if len(decls) == 0 && stmt.Decl != nil {
				decls = []*hir.Decl{stmt.Decl}
			}
			for _, d := range decls {
				e.line("%s := %s", e.valueName(d.Symbol, d.Name), e.numExpr(d.Init))
			}
		case hir.StmtExpression:
			e.line("%s", e.numStmtExpr(stmt.Expr))
		case hir.StmtReturn:
			e.line("return %s", e.numExpr(stmt.Expr))
		case hir.StmtIf:
			e.line("if %s {", e.boolExpr(stmt.Condition))
			e.indent++
			e.emitNumericBlock(stmt.Body)
			e.indent--
			if stmt.Else != nil {
				e.line("} else {")
				e.indent++
				e.emitNumericBlock(stmt.Else)
				e.indent--
			}
			e.line("}")
		case hir.StmtWhile:
			e.line("for %s {", e.boolExpr(stmt.Condition))
			e.indent++
			e.emitNumericBlock(stmt.Body)
			e.indent--
			e.line("}")
		case hir.StmtDoWhile:
			e.line("for {")
			e.indent++
			e.emitNumericBlock(stmt.Body)
			e.line("if !(%s) {", e.boolExpr(stmt.Condition))
			e.indent++
			e.line("break")
			e.indent--
			e.line("}")
			e.indent--
			e.line("}")
		case hir.StmtFor:
			e.line("for %s; %s; %s {", e.numForInit(stmt.Init), e.boolExpr(stmt.Condition), e.numStmtExpr(stmt.Update))
			e.indent++
			e.emitNumericBlock(stmt.Body)
			e.indent--
			e.line("}")
		case hir.StmtEmpty:
			// no-op
		}
	}
}

func (e *emitter) numForInit(s *hir.Stmt) string {
	if s == nil {
		return ""
	}
	if s.Kind == hir.StmtVariable {
		decls := s.Decls
		if len(decls) == 0 && s.Decl != nil {
			decls = []*hir.Decl{s.Decl}
		}
		parts := make([]string, 0, len(decls))
		for _, d := range decls {
			parts = append(parts, fmt.Sprintf("%s := %s", e.valueName(d.Symbol, d.Name), e.numExpr(d.Init)))
		}
		return strings.Join(parts, "; ")
	}
	return e.numStmtExpr(s.Expr)
}

func (e *emitter) numStmtExpr(n *hir.Expr) string {
	if n != nil && n.Kind == hir.JSAssign && n.Left != nil {
		if n.Left.Kind == hir.ExprIdentifier {
			return fmt.Sprintf("%s = %s", e.valueName(n.Left.Symbol, n.Left.Name), e.numExpr(n.Right))
		}
		if n.Left.Kind == hir.ExprMember {
			if n.Left.Computed == nil {
				if slot, ok := e.propertySlots[n.Left.Symbol]; ok {
					return fmt.Sprintf("tsgo.SetNumSlot(%s, %d, %s, %s)", e.expr(n.Left.Object), slot, strconv.Quote(n.Left.Name), e.numExpr(n.Right))
				}
			}
			if n.Left.Computed != nil && n.Left.Object.Kind == hir.ExprIdentifier &&
				strings.HasSuffix(n.Left.Object.Type, "[]") && n.Left.Computed.Kind == hir.ExprMember &&
				n.Left.Computed.Name == "length" && n.Left.Computed.Object != nil &&
				n.Left.Computed.Object.Kind == hir.ExprIdentifier &&
				n.Left.Computed.Object.Text == n.Left.Object.Text {
				if isNumericType(n.Right.Type) {
					return fmt.Sprintf("tsgo.PushNum(%s, %s)", e.expr(n.Left.Object), e.numExpr(n.Right))
				}
				return fmt.Sprintf("tsgo.Push(%s, %s)", e.expr(n.Left.Object), e.expr(n.Right))
			}
			if n.Left.Computed != nil && strings.HasSuffix(n.Left.Object.Type, "[]") && isNumericType(n.Left.Computed.Type) {
				if n.Left.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Left.Object.Symbol] {
					raw := e.valueName(n.Left.Object.Symbol, n.Left.Object.Name)
					if isNumericType(n.Right.Type) {
						return fmt.Sprintf("%s.SetNumFloat(%s, %s)", raw, e.numExpr(n.Left.Computed), e.numExpr(n.Right))
					}
					return fmt.Sprintf("%s.SetNum(%s, %s)", raw, e.numExpr(n.Left.Computed), e.expr(n.Right))
				}
				return fmt.Sprintf("tsgo.ArraySetNum(%s, %s, %s)", e.expr(n.Left.Object), e.numExpr(n.Left.Computed), e.numExpr(n.Right))
			}
		}
	}
	if n == nil {
		return ""
	}
	return "_ = " + e.numExpr(n)
}

func (e *emitter) numExpr(n *hir.Expr) string {
	if n == nil {
		return "0"
	}
	switch n.Kind {
	case hir.ExprNumber:
		f, err := strconv.ParseFloat(n.Text, 64)
		if err != nil {
			return "0"
		}
		return "float64(" + formatFloat(f) + ")"
	case hir.ExprIdentifier:
		if e.numericScope || e.numericSymbols[n.Symbol] {
			return e.valueName(n.Symbol, n.Name)
		}
		return "tsgo.Num(" + e.expr(n) + ")"
	case hir.JSUnaryMinus:
		return "-" + e.numExpr(n.Operand)
	case hir.JSAdd, hir.JSSubtract, hir.JSMultiply, hir.JSDivide, hir.JSModulo:
		left, right := e.numExpr(n.Left), e.numExpr(n.Right)
		switch n.Kind {
		case hir.JSAdd:
			return fmt.Sprintf("(%s + %s)", left, right)
		case hir.JSSubtract:
			return fmt.Sprintf("(%s - %s)", left, right)
		case hir.JSMultiply:
			return fmt.Sprintf("(%s * %s)", left, right)
		case hir.JSDivide:
			return fmt.Sprintf("tsgo.FDiv(%s, %s)", left, right)
		default:
			return fmt.Sprintf("tsgo.FMod(%s, %s)", left, right)
		}
	case hir.ExprMember:
		if n.Computed != nil && isNumericType(n.Type) && n.Object != nil &&
			n.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Object.Symbol] {
			return fmt.Sprintf("%s.GetNumFloat(%s)", e.valueName(n.Object.Symbol, n.Object.Name), e.numExpr(n.Computed))
		}
		if n.Computed == nil {
			if slot, ok := e.propertySlots[n.Symbol]; ok {
				return fmt.Sprintf("tsgo.NumSlot(%s, %d)", e.expr(n.Object), slot)
			}
			if n.Name == "length" && strings.HasSuffix(n.Object.Type, "[]") &&
				n.Object.Kind == hir.ExprIdentifier && e.arraySymbols[n.Object.Symbol] {
				return e.valueName(n.Object.Symbol, n.Object.Name) + ".LengthNum()"
			}
			if n.Name == "length" && n.Object.Type == "string" {
				return "tsgo.StringLengthNum(" + e.expr(n.Object) + ")"
			}
		}
	case hir.JSAssign:
		target := e.valueName(n.Left.Symbol, n.Left.Name)
		value := e.numExpr(n.Right)
		return fmt.Sprintf("func() float64 { %s = %s; return %s }()", target, value, target)
	case hir.ExprCall:
		if n.Callee != nil && n.Callee.Kind == hir.ExprMember && n.Callee.Object != nil &&
			n.Callee.Name == "charCodeAt" && len(n.Args) == 1 {
			obj := n.Callee.Object
			if obj.Kind == hir.ExprMember && obj.Computed != nil && obj.Object != nil &&
				obj.Object.Kind == hir.ExprIdentifier && e.arraySymbols[obj.Object.Symbol] {
				return fmt.Sprintf("tsgo.ArrayCharCodeAtNum(%s, %s, %s)", e.expr(obj.Object),
					e.numExpr(obj.Computed), e.numExpr(n.Args[0]))
			}
			return fmt.Sprintf("tsgo.StringCharCodeAtNum(%s, %s)", e.expr(obj), e.numExpr(n.Args[0]))
		}
		if n.Callee != nil && n.Callee.Kind == hir.ExprMember && n.Callee.Object != nil {
			key := n.Callee.Object.Type + "." + n.Callee.Name
			if fn, ok := e.methodFuncs[key]; ok && e.numericMethods[key] {
				values := []string{e.expr(n.Callee.Object)}
				for _, arg := range n.Args {
					values = append(values, e.numExpr(arg))
				}
				return strings.TrimSuffix(fn, "__fn") + "__num(" + strings.Join(values, ", ") + ")"
			}
		}
		if n.Callee != nil && n.Callee.Kind == hir.ExprIdentifier && e.numericFuncs[n.Callee.Symbol] {
			if !hasSpread(n.Args) {
				args := make([]string, 0, len(n.Args))
				for _, arg := range n.Args {
					args = append(args, e.numExpr(arg))
				}
				return fmt.Sprintf("%s(%s)", e.valueName(n.Callee.Symbol, n.Callee.Name)+"__num", strings.Join(args, ", "))
			}
		}
	}
	return "tsgo.Num(" + e.expr(n) + ")"
}

func (e *emitter) boolExpr(n *hir.Expr) string {
	if n == nil {
		return "false"
	}
	switch n.Kind {
	case hir.JSLess, hir.JSLessEqual, hir.JSGreater, hir.JSGreaterEqual, hir.JSStrictEqual, hir.JSNotStrictEq, hir.JSLooseEqual, hir.JSNotLooseEq:
		left, right := e.numExpr(n.Left), e.numExpr(n.Right)
		op := "<"
		switch n.Kind {
		case hir.JSLessEqual:
			op = "<="
		case hir.JSGreater:
			op = ">"
		case hir.JSGreaterEqual:
			op = ">="
		case hir.JSStrictEqual, hir.JSLooseEqual:
			op = "=="
		case hir.JSNotStrictEq, hir.JSNotLooseEq:
			op = "!="
		}
		return fmt.Sprintf("(%s %s %s)", left, op, right)
	case hir.JSNot:
		return "!(" + e.boolExpr(n.Operand) + ")"
	case hir.JSLogicalAnd, hir.JSLogicalOr:
		op := "&&"
		if n.Kind == hir.JSLogicalOr {
			op = "||"
		}
		return fmt.Sprintf("(%s %s %s)", e.boolExpr(n.Left), op, e.boolExpr(n.Right))
	}
	return "tsgo.Truthy(" + e.expr(n) + ")"
}

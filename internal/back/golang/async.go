package golang

import (
	"fmt"
	"strings"

	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/mir"
)

// This file implements continuation-passing emission for async bodies. Every
// generated continuation is a Go closure returning tsgo.Value; suspensions
// return from that closure and are resumed by a FIFO microtask.

type nameAllocator struct {
	used   map[string]bool
	prefix string
	nextID int
}

func newNameAllocator(p *mir.Program) *nameAllocator {
	a := &nameAllocator{used: map[string]bool{}}
	for _, name := range p.Names {
		a.used[name] = true
	}
	// Package-level helpers and function symbols have deterministic names;
	// choose a prefix that cannot collide with any of them.
	a.prefix = "__ts2go_a"
	for {
		collision := false
		for name := range a.used {
			if strings.HasPrefix(name, a.prefix) {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
		a.prefix += "_"
	}
	return a
}

func (a *nameAllocator) name(label string) string {
	for {
		a.nextID++
		name := fmt.Sprintf("%s%d_%s", a.prefix, a.nextID, sanitizeGo(label))
		if !a.used[name] {
			a.used[name] = true
			return name
		}
	}
}

type loopContext struct {
	breakK    func()
	continueK func()
}

type asyncFinally struct {
	fn    string
	outer *asyncFinally
}

type asyncGen struct {
	e               *emitter
	names           *nameAllocator
	resolve         string
	reject          string
	throwK          string
	throwNeedsFinal bool
	final           *asyncFinally
	topLevel        bool
	loop            *loopContext
	breakK          func()
	predeclared     map[string]bool
}

func newAsyncGen(e *emitter, topLevel bool) *asyncGen {
	names := newNameAllocator(e.p)
	resolve := names.name("resolve")
	reject := names.name("reject")
	return &asyncGen{
		e:           e,
		names:       names,
		resolve:     resolve,
		reject:      reject,
		throwK:      reject,
		topLevel:    topLevel,
		predeclared: map[string]bool{},
	}
}

// declareThrow introduces a uniform func(Value) Value rejection continuation.
// Runtime helpers accept both shapes, but generated try/finally handlers and
// TrapValue callbacks need the value-returning form.
func (a *asyncGen) declareThrow() {
	name := a.names.name("throw")
	reason := a.names.name("reason")
	a.e.line("%s := func(%s tsgo.Value) tsgo.Value { %s(%s); return tsgo.Undefined }", name, reason, a.reject, reason)
	a.e.line("_ = %s", name)
	a.throwK = name
}

func (a *asyncGen) complete() {
	a.e.line("%s(tsgo.Undefined)", a.resolve)
	a.e.line("return tsgo.Undefined")
}

// predeclareBlockVariables declares all value bindings in a block before
// emitting its statements. Forward references from callbacks installed early
// in the block (for example `pi.on(...)` before a const arrow function) then
// resolve to Go locals declared in the same scope.
func (a *asyncGen) predeclareBlockVariables(stmts []*hir.Stmt) {
	for _, s := range stmts {
		if s == nil || s.Kind != hir.StmtVariable {
			continue
		}
		for _, d := range s.Decls {
			if d == nil || d.Name == "" {
				continue
			}
			name := a.e.valueName(d.Symbol, d.Name)
			// Top-level bindings live in package-level Go vars; redeclaring
			// them as entry-closure locals would shadow the vars that other
			// functions read.
			if a.topLevel && a.e.packageVars[name] {
				continue
			}
			if a.predeclared[name] {
				continue
			}
			a.e.line("var %s %s", name, a.e.goValueType(d.Symbol))
			a.predeclared[name] = true
		}
	}
}

func (a *asyncGen) block(stmts []*hir.Stmt, k func()) {
	if len(stmts) == 0 {
		k()
		return
	}
	previous := a.predeclared
	declared := make(map[string]bool, len(previous)+len(stmts))
	for name := range previous {
		declared[name] = true
	}
	a.predeclared = declared
	a.predeclareBlockVariables(stmts)
	a.e.predeclared = declared
	if !a.topLevel && canUseSyncStatement(stmts[0]) {
		a.e.statement(stmts[0])
		a.block(stmts[1:], k)
		a.predeclared = previous
		a.e.predeclared = previous
		return
	}
	a.stmt(stmts[0], func() { a.block(stmts[1:], k) })
	a.predeclared = previous
	a.e.predeclared = previous
}

// canUseSyncStatement reports whether a statement can keep the straight-line
// emitter inside an async body. Control flow and returns always need the CPS
// path so they resolve/reject the async promise correctly.
func canUseSyncStatement(s *hir.Stmt) bool {
	if s == nil || stmtHasAwait(s) {
		return false
	}
	if s.Kind == hir.StmtTry || s.Kind == hir.StmtForOf {
		return false
	}
	switch s.Kind {
	case hir.StmtVariable, hir.StmtExpression, hir.StmtImport, hir.StmtEmpty,
		hir.StmtFunction, hir.StmtClass, hir.StmtEnum, hir.StmtTypeOnly:
		return true
	case hir.StmtWhile, hir.StmtDoWhile, hir.StmtFor:
		return !stmtHasAsyncExit(s)
	}
	return false
}

// stmtHasAsyncExit reports whether a statement contains a control-flow exit
// that a synchronous emission would return from the wrong Go closure.
func stmtHasAsyncExit(s *hir.Stmt) bool {
	if s == nil || s.Kind == hir.StmtFunction || s.Kind == hir.StmtClass {
		return false
	}
	if s.Kind == hir.StmtReturn || s.Kind == hir.StmtThrow {
		return true
	}
	for _, b := range []*hir.Block{s.Body, s.Else} {
		if blockHasAsyncExit(b) {
			return true
		}
	}
	for _, c := range s.Clauses {
		if blockHasAsyncExit(c.Body) {
			return true
		}
	}
	return false
}

func blockHasAsyncExit(b *hir.Block) bool {
	if b == nil {
		return false
	}
	for _, s := range b.Statements {
		if stmtHasAsyncExit(s) {
			return true
		}
	}
	return false
}

// blockEmitsStraightLine reports whether a block's statements can be emitted
// as straight-line code that falls through to the end of the enclosing
// construct without suspending or returning early. A no-else if uses this to
// emit its body and a single continuation after the if, instead of duplicating
// the continuation inside the body and after it. Duplicating the continuation
// compounds exponentially across sequential single-statement ifs (2^n copies
// of the trailing code), which blew pi-insights' generated file past 100k lines.
func blockEmitsStraightLine(b *hir.Block) bool {
	if b == nil {
		return true
	}
	for _, s := range b.Statements {
		if !stmtEmitsStraightLine(s) {
			return false
		}
	}
	return true
}

// stmtEmitsStraightLine reports whether a single statement emits straight-line
// code that falls through. Statements that return, throw, suspend on await, or
// introduce control flow that does not fall through disqualify the block.
func stmtEmitsStraightLine(s *hir.Stmt) bool {
	if s == nil || stmtHasAwait(s) {
		return false
	}
	switch s.Kind {
	case hir.StmtReturn, hir.StmtThrow, hir.StmtBreak, hir.StmtContinue,
		hir.StmtTry, hir.StmtForOf, hir.StmtSwitch:
		return false
	case hir.StmtIf:
		// An if falls through only when neither branch has an early exit and
		// both branches themselves emit straight-line code.
		return blockEmitsStraightLine(s.Body) && (s.Else == nil || blockEmitsStraightLine(s.Else))
	case hir.StmtWhile, hir.StmtDoWhile, hir.StmtFor:
		return !stmtHasAsyncExit(s)
	case hir.StmtVariable, hir.StmtExpression, hir.StmtImport, hir.StmtEmpty,
		hir.StmtFunction, hir.StmtClass, hir.StmtEnum, hir.StmtTypeOnly:
		return true
	}
	return false
}

func (a *asyncGen) blockOf(b *hir.Block, k func()) {
	if b == nil {
		k()
		return
	}
	a.block(b.Statements, k)
}

func (a *asyncGen) callClosure(name string) {
	a.e.line("return %s()", name)
}

// withBreak binds a continuation to the break target that was active when the
// continuation was created. Continuations are emitted while an inner loop or
// switch may still be active, so relying on the generator's current break
// context would make an outer `break` recurse into the inner construct.
func (a *asyncGen) withBreak(target func(), k func()) func() {
	return func() {
		previous := a.breakK
		a.breakK = target
		k()
		a.breakK = previous
	}
}

func (a *asyncGen) stmt(s *hir.Stmt, k func()) {
	if s == nil {
		k()
		return
	}
	a.e.loc(s.Span)
	switch s.Kind {
	case hir.StmtReturn:
		if s.Expr == nil {
			a.resolveValue("tsgo.Undefined")
			return
		}
		a.spill(s.Expr, func(value *hir.Expr) {
			a.resolveValue(a.e.expr(value))
		})
	case hir.StmtThrow:
		a.spill(s.Expr, func(value *hir.Expr) {
			a.rejectValue(a.e.expr(value))
		})
	case hir.StmtVariable:
		a.declarationsWithAssignments(s, k)
	case hir.StmtExpression:
		a.spill(s.Expr, func(value *hir.Expr) {
			a.e.line("_ = %s", a.e.expr(value))
			k()
		})
	case hir.StmtIf:
		a.ifStmt(s, k)
	case hir.StmtWhile, hir.StmtDoWhile, hir.StmtFor:
		a.loopStmt(s, k)
	case hir.StmtForOf:
		a.forOfStmt(s, k)
	case hir.StmtTry:
		a.tryStmt(s, k)
	case hir.StmtSwitch:
		a.switchStmt(s, k)
	case hir.StmtBreak:
		if a.breakK != nil {
			a.breakK()
		} else {
			a.e.line("return tsgo.Undefined")
		}
	case hir.StmtContinue:
		if a.loop != nil {
			a.loop.continueK()
		} else {
			a.e.line("return tsgo.Undefined")
		}
	case hir.StmtFunction:
		if s.Decl != nil {
			a.e.emitFunctionDeclaration(s.Decl, true)
		}
		k()
	case hir.StmtEmpty, hir.StmtImport, hir.StmtClass, hir.StmtEnum, hir.StmtTypeOnly:
		a.e.statement(s)
		k()
	default:
		a.e.statement(s)
		k()
	}
}

func (a *asyncGen) resolveValue(value string) {
	if a.final != nil {
		a.runFinally(func() {
			a.e.line("%s(%s)", a.resolve, value)
			a.e.line("return tsgo.Undefined")
		})
		return
	}
	a.e.line("%s(%s)", a.resolve, value)
	a.e.line("return tsgo.Undefined")
}

func (a *asyncGen) rejectValue(value string) {
	if a.final != nil && a.throwNeedsFinal {
		a.runFinally(func() {
			a.e.line("%s(%s)", a.throwK, value)
			a.e.line("return tsgo.Undefined")
		})
		return
	}
	a.e.line("%s(%s)", a.throwK, value)
	a.e.line("return tsgo.Undefined")
}

// runFinally defers a completion closure through the innermost finally block.
func (a *asyncGen) runFinally(k func()) {
	final := a.final
	if final == nil {
		k()
		return
	}
	a.e.line("return %s(func() tsgo.Value {", final.fn)
	a.e.indent++
	oldFinal := a.final
	a.final = final.outer
	k()
	a.final = oldFinal
	a.e.indent--
	a.e.line("})")
}

func (a *asyncGen) withThrow(name string, needsFinal bool, fn func()) {
	old, oldNeeds := a.throwK, a.throwNeedsFinal
	a.throwK, a.throwNeedsFinal = name, needsFinal
	fn()
	a.throwK, a.throwNeedsFinal = old, oldNeeds
}

func (a *asyncGen) withFinally(fnName string, outer *asyncFinally, fn func()) {
	if fnName == "" {
		// No finally block: keep a.final untouched so resolveValue/rejectValue do
		// not wrap their continuation in an (empty) finally closure.
		fn()
		return
	}
	old := a.final
	a.final = &asyncFinally{fn: fnName, outer: outer}
	fn()
	a.final = old
}

func (a *asyncGen) declarationsWithAssignments(s *hir.Stmt, k func()) {
	if len(s.Assignments) == 0 {
		a.declarations(s.Decls, k)
		return
	}
	a.declarations(s.Decls, func() {
		var emit func(int)
		emit = func(i int) {
			if i == len(s.Assignments) {
				k()
				return
			}
			a.spill(s.Assignments[i], func(value *hir.Expr) {
				a.e.line("_ = %s", a.e.expr(value))
				emit(i + 1)
			})
		}
		emit(0)
	})
}

func (a *asyncGen) declarations(decls []*hir.Decl, k func()) {
	if len(decls) == 0 {
		k()
		return
	}
	a.declaration(decls[0], func() { a.declarations(decls[1:], k) })
}

func (a *asyncGen) declaration(d *hir.Decl, k func()) {
	name := a.e.valueName(d.Symbol, d.Name)
	value := d.Init
	if value == nil {
		a.assign(name, "tsgo.Undefined")
		k()
		return
	}
	if a.e.numericSymbols[d.Symbol] {
		a.assign(name, a.e.numExpr(value))
		k()
		return
	}
	if a.e.arraySymbols[d.Symbol] {
		a.assign(name, a.e.arrayInitExpr(value))
		k()
		return
	}
	a.spill(value, func(v *hir.Expr) {
		a.assign(name, a.e.expr(v))
		k()
	})
}

func (a *asyncGen) assign(name, value string) {
	if a.topLevel || a.predeclared[name] {
		a.e.line("%s = %s", name, value)
		return
	}
	a.e.line("%s := %s", name, value)
}

func (a *asyncGen) ifStmt(s *hir.Stmt, k func()) {
	a.spill(s.Condition, func(condition *hir.Expr) {
		// A no-else if whose body emits straight-line code can rely on Go
		// fall-through: emit the body, then a single continuation after the
		// closing brace. Emitting the continuation inside the body as well
		// duplicates it, and the duplication compounds across sequential ifs.
		if s.Else == nil && blockEmitsStraightLine(s.Body) {
			a.e.line("if tsgo.Truthy(%s) {", a.e.expr(condition))
			a.e.indent++
			a.blockOf(s.Body, func() {})
			a.e.indent--
			a.e.line("}")
			k()
			return
		}
		a.e.line("if tsgo.Truthy(%s) {", a.e.expr(condition))
		a.e.indent++
		a.blockOf(s.Body, k)
		a.e.indent--
		if s.Else != nil {
			a.e.line("} else {")
			a.e.indent++
			a.blockOf(s.Else, k)
			a.e.indent--
		}
		a.e.line("}")
		if s.Else == nil {
			k()
		}
	})
}

func (a *asyncGen) condition(condition *hir.Expr, fail func(), body func()) {
	if condition == nil {
		body()
		return
	}
	a.spill(condition, func(value *hir.Expr) {
		a.e.line("if !tsgo.Truthy(%s) {", a.e.expr(value))
		a.e.indent++
		fail()
		a.e.indent--
		a.e.line("}")
		body()
	})
}

func (a *asyncGen) tryStmt(s *hir.Stmt, k func()) {
	outerThrow, outerFinal := a.throwK, a.final

	var finallyFn string
	if s.Finally != nil {
		finallyFn = a.names.name("finally")
		a.e.line("var %s func(func() tsgo.Value) tsgo.Value", finallyFn)
		a.e.line("%s = func(done func() tsgo.Value) tsgo.Value {", finallyFn)
		a.e.indent++
		a.withThrow(outerThrow, false, func() {
			a.blockOf(s.Finally, func() {
				a.e.line("return done()")
			})
		})
		a.e.indent--
		a.e.line("}")
	}

	var catchFn string
	if s.Catch != nil {
		catchFn = a.names.name("catch")
		reason := a.names.name("reason")
		a.e.line("var %s func(tsgo.Value) tsgo.Value", catchFn)
		a.e.line("%s = func(%s tsgo.Value) tsgo.Value {", catchFn, reason)
		a.e.indent++
		a.withThrow(outerThrow, true, func() {
			a.withFinally(finallyFn, outerFinal, func() {
				if s.Catch.Binding != "" {
					name := a.e.valueName(s.Catch.Symbol, s.Catch.Binding)
					a.assign(name, reason)
				} else {
					a.e.line("_ = %s", reason)
				}
				a.blockOf(s.Catch.Body, func() { a.runFinally(k) })
			})
		})
		a.e.indent--
		a.e.line("}")
	}

	bodyThrow := outerThrow
	if catchFn != "" {
		bodyThrow = catchFn
	}
	// A synchronous try body must run inside TrapValue so a throw reaches the
	// catch continuation; otherwise the async CPS lowering emits the body's
	// return/reject directly and the catch continuation is never referenced.
	if s.Catch != nil && !blockHasAwait(s.Try) && !blockHasAwait(s.Finally) {
		a.withThrow(bodyThrow, false, func() {
			a.e.line("if !tsgo.Truthy(tsgo.TrapValue(func() tsgo.Value {")
			a.e.indent++
			a.withFinally(finallyFn, outerFinal, func() {
				a.blockOf(s.Try, func() {
					a.e.line("return tsgo.Bool(true)")
				})
			})
			a.e.indent--
			a.e.line("}, func(reason tsgo.Value) tsgo.Value { return %s(reason) })) {", bodyThrow)
			a.runFinally(k)
			a.e.line("}")
			// The try body completed without throwing: run the continuation so a
			// surrounding loop or statement proceeds to its next step.
			a.runFinally(k)
		})
		return
	}
	a.withThrow(bodyThrow, false, func() {
		a.withFinally(finallyFn, outerFinal, func() {
			a.blockOf(s.Try, func() { a.runFinally(k) })
		})
	})
}

func (a *asyncGen) forOfStmt(s *hir.Stmt, k func()) {
	loop := a.names.name("forof")
	iterator := a.names.name("iterator")
	cleanup := a.names.name("iteratorCleanup")
	a.e.line("var %s, %s func() tsgo.Value", loop, cleanup)
	a.e.line("var %s tsgo.Value", iterator)

	if s.ForOfInit != nil && s.ForOfInit.Kind == hir.StmtVariable {
		for _, d := range s.ForOfInit.Decls {
			name := a.e.valueName(d.Symbol, d.Name)
			a.e.line("var %s %s", name, a.e.goValueType(d.Symbol))
			a.predeclared[name] = true
		}
	}

	a.e.line("%s = func() tsgo.Value {", cleanup)
	a.e.indent++
	a.e.line("_ = tsgo.TrapValue(func() tsgo.Value {")
	a.e.indent++
	a.e.line("return tsgo.IteratorReturn(%s)", iterator)
	a.e.indent--
	a.e.line("}, func(reason tsgo.Value) tsgo.Value { return %s(reason) })", a.throwK)
	k()
	a.e.indent--
	a.e.line("}")

	outerBreak := a.breakK
	end := a.withBreak(outerBreak, func() { a.callClosure(cleanup) })
	a.breakK = end
	outerLoop := a.loop
	a.loop = &loopContext{breakK: end, continueK: func() { a.callClosure(loop) }}

	a.e.line("%s = func() tsgo.Value {", loop)
	a.e.indent++
	result := a.names.name("result")
	a.e.line("%s := tsgo.TrapValue(func() tsgo.Value {", result)
	a.e.indent++
	a.e.line("return tsgo.IteratorNext(%s)", iterator)
	a.e.indent--
	a.e.line("}, func(reason tsgo.Value) tsgo.Value { return %s(reason) })", a.throwK)
	a.e.line("if tsgo.IteratorDone(%s) { return %s() }", result, cleanup)
	raw := a.names.name("raw")
	a.e.line("%s := tsgo.IteratorValue(%s)", raw, result)
	valueExpr := &hir.Expr{Kind: hir.ExprIdentifier, Text: raw}
	bind := func(v *hir.Expr) {
		a.forOfBinding(s.ForOfInit, a.e.expr(v))
		a.blockOf(s.Body, func() { a.callClosure(loop) })
	}
	if s.Await {
		a.spill(&hir.Expr{Kind: hir.ExprAwait, Operand: valueExpr}, bind)
	} else {
		a.spill(valueExpr, bind)
	}
	a.e.indent--
	a.e.line("}")

	a.loop = outerLoop
	a.breakK = outerBreak

	source := func(value *hir.Expr) {
		a.e.line("%s = tsgo.TrapValue(func() tsgo.Value {", iterator)
		a.e.indent++
		a.e.line("return tsgo.NewIterator(%s)", a.e.expr(value))
		a.e.indent--
		a.e.line("}, func(reason tsgo.Value) tsgo.Value { return %s(reason) })", a.throwK)
		a.callClosure(loop)
	}
	if s.Await {
		a.spill(&hir.Expr{Kind: hir.ExprAwait, Operand: s.Right}, source)
	} else {
		a.spill(s.Right, source)
	}
}

func (a *asyncGen) forOfBinding(init *hir.Stmt, value string) {
	if init != nil && init.Kind == hir.StmtVariable && len(init.Decls) > 0 {
		first := init.Decls[0]
		a.assign(a.e.valueName(first.Symbol, first.Name), value)
		var emit func(int)
		emit = func(i int) {
			if i == len(init.Assignments) {
				return
			}
			a.spill(init.Assignments[i], func(v *hir.Expr) {
				a.e.line("_ = %s", a.e.expr(v))
				emit(i + 1)
			})
		}
		emit(0)
		return
	}
	if init != nil && init.Expr != nil {
		a.e.line("_ = %s", a.e.expr(init.Expr))
	}
	a.e.line("_ = %s", value)
}

func (a *asyncGen) loopStmt(s *hir.Stmt, k func()) {
	loop := a.names.name("loop")
	var after string
	if s.Kind != hir.StmtWhile {
		after = a.names.name("after")
	}
	if s.Kind == hir.StmtFor && s.Init != nil {
		for _, d := range s.Init.Decls {
			name := a.e.valueName(d.Symbol, d.Name)
			a.e.line("var %s %s", name, a.e.goValueType(d.Symbol))
			a.predeclared[name] = true
		}
	}
	if after == "" {
		a.e.line("var %s func() tsgo.Value", loop)
	} else {
		a.e.line("var %s, %s func() tsgo.Value", loop, after)
	}
	outerLoop := a.loop
	loopCtx := &loopContext{
		breakK: k,
		continueK: func() {
			if after != "" {
				a.callClosure(after)
				return
			}
			a.callClosure(loop)
		},
	}

	outerBreak := a.breakK
	loopEnd := a.withBreak(outerBreak, k)
	loopCtx.breakK = loopEnd
	a.loop = loopCtx
	a.breakK = loopEnd
	switch s.Kind {
	case hir.StmtWhile:
		a.e.line("%s = func() tsgo.Value {", loop)
		a.e.indent++
		a.condition(s.Condition, loopEnd, func() {
			a.blockOf(s.Body, func() { a.callClosure(loop) })
		})
		a.e.indent--
		a.e.line("}")
	case hir.StmtDoWhile:
		a.e.line("%s = func() tsgo.Value {", after)
		a.e.indent++
		a.condition(s.Condition, loopEnd, func() { a.callClosure(loop) })
		a.e.indent--
		a.e.line("}")
		a.e.line("%s = func() tsgo.Value {", loop)
		a.e.indent++
		a.blockOf(s.Body, func() { a.callClosure(after) })
		a.e.indent--
		a.e.line("}")
	case hir.StmtFor:
		a.e.line("%s = func() tsgo.Value {", after)
		a.e.indent++
		a.spill(s.Update, func(value *hir.Expr) {
			if value != nil {
				a.e.line("_ = %s", a.e.expr(value))
			}
			a.callClosure(loop)
		})
		a.e.indent--
		a.e.line("}")
		a.e.line("%s = func() tsgo.Value {", loop)
		a.e.indent++
		a.condition(s.Condition, loopEnd, func() {
			a.blockOf(s.Body, func() { a.callClosure(after) })
		})
		a.e.indent--
		a.e.line("}")
	}
	a.loop = outerLoop
	a.breakK = outerBreak
	if s.Kind == hir.StmtFor && s.Init != nil {
		a.stmt(s.Init, func() { a.callClosure(loop) })
		return
	}
	a.callClosure(loop)
}

func (a *asyncGen) switchStmt(s *hir.Stmt, k func()) {
	caseNames := make([]string, len(s.Clauses))
	for i := range s.Clauses {
		caseNames[i] = a.names.name("case")
		a.e.line("var %s func() tsgo.Value", caseNames[i])
	}
	outerBreak := a.breakK
	switchEnd := a.withBreak(outerBreak, k)
	a.breakK = switchEnd
	for i, clause := range s.Clauses {
		next := switchEnd
		if i+1 < len(s.Clauses) {
			name := caseNames[i+1]
			next = func() { a.callClosure(name) }
		}
		a.e.line("%s = func() tsgo.Value {", caseNames[i])
		a.e.indent++
		a.blockOf(clause.Body, next)
		a.e.indent--
		a.e.line("}")
	}
	a.breakK = outerBreak

	a.spill(s.Expr, func(value *hir.Expr) {
		discriminant := a.names.name("switch")
		a.e.line("%s := %s", discriminant, a.e.expr(value))
		var match func(int)
		match = func(i int) {
			if i >= len(s.Clauses) {
				k()
				return
			}
			clause := s.Clauses[i]
			if clause.Default {
				a.callClosure(caseNames[i])
				return
			}
			a.spill(clause.Expression, func(caseValue *hir.Expr) {
				a.e.line("if tsgo.StrictEqual(%s, %s) {", discriminant, a.e.expr(caseValue))
				a.e.indent++
				a.callClosure(caseNames[i])
				a.e.indent--
				a.e.line("}")
				match(i + 1)
			})
		}
		match(0)
	})
}

// spill evaluates an expression left-to-right into temporaries, suspending at
// every await, then invokes k with a replacement expression built from those
// temporaries. Expressions without await are passed through unchanged.
func (a *asyncGen) spill(n *hir.Expr, k func(*hir.Expr)) {
	if n == nil || !exprHasAwait(n) {
		k(n)
		return
	}
	switch n.Kind {
	case hir.ExprAwait:
		a.spill(n.Operand, func(operand *hir.Expr) {
			resume := a.names.name("await")
			a.e.line("return tsgo.Await(%s, func(%s tsgo.Value) tsgo.Value {", a.e.expr(operand), resume)
			a.e.indent++
			k(&hir.Expr{Kind: hir.ExprIdentifier, Text: resume})
			a.e.indent--
			reason := a.names.name("rejectReason")
			a.e.line("}, func(%s tsgo.Value) { _ = %s(%s) })", reason, a.throwK, reason)
		})
	case hir.ExprFunction:
		k(n)
	case hir.JSLogicalAnd, hir.JSLogicalOr:
		a.spillLogical(n, k)
	case hir.ExprConditional:
		a.spillConditional(n, k)
	case hir.JSAssign:
		a.spillAssignment(n, k)
	case hir.ExprCall:
		a.spillCall(n, k)
	case hir.ExprNew:
		c := cloneExpr(n)
		a.spillList(c.Args, func() { k(c) })
	case hir.ExprMember:
		c := cloneExpr(n)
		a.spillMemberObject(c, func() { a.spillField(&c.Computed, func() { k(c) }) })
	case hir.ExprArray:
		c := cloneExpr(n)
		a.spillList(c.Elements, func() { k(c) })
	case hir.ExprObject:
		c := cloneExpr(n)
		var spillProps func(int)
		spillProps = func(i int) {
			if i >= len(c.Props) {
				k(c)
				return
			}
			a.spillField(&c.Props[i].Value, func() { spillProps(i + 1) })
		}
		spillProps(0)
	default:
		if n.Operand != nil {
			c := cloneExpr(n)
			a.spillField(&c.Operand, func() { k(c) })
			return
		}
		c := cloneExpr(n)
		a.spillField(&c.Left, func() { a.spillField(&c.Right, func() { k(c) }) })
	}
}

func (a *asyncGen) spillField(field **hir.Expr, k func()) {
	a.spill(*field, func(value *hir.Expr) {
		*field = value
		k()
	})
}

func (a *asyncGen) spillList(list []*hir.Expr, k func()) {
	var next func(int)
	next = func(i int) {
		if i >= len(list) {
			k()
			return
		}
		a.spillField(&list[i], func() { next(i + 1) })
	}
	next(0)
}

func (a *asyncGen) spillLogical(n *hir.Expr, k func(*hir.Expr)) {
	result := a.names.name("logical")
	a.e.line("var %s tsgo.Value", result)
	finish := func(value string) {
		a.e.line("%s = %s", result, value)
		k(&hir.Expr{Kind: hir.ExprIdentifier, Text: result})
	}
	a.spill(n.Left, func(left *hir.Expr) {
		leftName := a.e.expr(left)
		a.e.line("if tsgo.Truthy(%s) {", leftName)
		a.e.indent++
		if n.Kind == hir.JSLogicalAnd {
			a.spill(n.Right, func(right *hir.Expr) { finish(a.e.expr(right)) })
		} else {
			finish(leftName)
		}
		a.e.indent--
		a.e.line("} else {")
		a.e.indent++
		if n.Kind == hir.JSLogicalAnd {
			finish(leftName)
		} else {
			a.spill(n.Right, func(right *hir.Expr) { finish(a.e.expr(right)) })
		}
		a.e.indent--
		a.e.line("}")
	})
}

func (a *asyncGen) spillConditional(n *hir.Expr, k func(*hir.Expr)) {
	result := a.names.name("conditional")
	a.e.line("var %s tsgo.Value", result)
	finish := func(value *hir.Expr) {
		a.e.line("%s = %s", result, a.e.expr(value))
		k(&hir.Expr{Kind: hir.ExprIdentifier, Text: result})
	}
	a.spill(n.Condition, func(condition *hir.Expr) {
		a.e.line("if tsgo.Truthy(%s) {", a.e.expr(condition))
		a.e.indent++
		a.spill(n.WhenTrue, finish)
		a.e.indent--
		a.e.line("} else {")
		a.e.indent++
		a.spill(n.WhenFalse, finish)
		a.e.indent--
		a.e.line("}")
	})
}

func (a *asyncGen) spillAssignment(n *hir.Expr, k func(*hir.Expr)) {
	c := cloneExpr(n)
	if c.Left != nil && c.Left.Kind == hir.ExprMember {
		a.spillMemberObject(c.Left, func() { a.spillField(&c.Left.Computed, func() { a.spillField(&c.Right, func() { k(c) }) }) })
		return
	}
	a.spillField(&c.Right, func() { k(c) })
}

func (a *asyncGen) spillCall(n *hir.Expr, k func(*hir.Expr)) {
	c := cloneExpr(n)
	if c.Callee != nil && !isAtomicCallee(c.Callee) {
		if c.Callee.Kind == hir.ExprMember {
			a.spillMemberObject(c.Callee, func() {
				a.spillField(&c.Callee.Computed, func() { a.spillList(c.Args, func() { k(c) }) })
			})
			return
		}
		a.spillField(&c.Callee, func() { a.spillList(c.Args, func() { k(c) }) })
		return
	}
	a.spillList(c.Args, func() { k(c) })
}

func (a *asyncGen) spillMemberObject(m *hir.Expr, k func()) {
	if m == nil || m.Object == nil || isNamespaceIdentifier(m.Object) || !exprHasAwait(m.Object) {
		k()
		return
	}
	a.spillField(&m.Object, k)
}

func isAtomicCallee(n *hir.Expr) bool {
	return n == nil || n.Kind == hir.ExprIdentifier || n.Kind == hir.ExprFunction
}

func isNamespaceIdentifier(n *hir.Expr) bool {
	if n == nil || n.Kind != hir.ExprIdentifier {
		return false
	}
	switch n.Text {
	case "Math", "JSON", "Array", "Promise", "console", "String", "Number", "Boolean",
		"print", "queueMicrotask", "undefined", "NaN", "Infinity":
		return true
	}
	return false
}

// cloneExpr deep-copies an expression so the async spill machinery can
// rewrite fields (spillField/spillList write through the clone) without
// mutating the input HIR. A shallow copy shares child pointers and slice
// backing arrays with the original, which leaks those rewrites back into the
// program: a second emission over the same HIR would then observe the
// desugared tree (resume identifiers instead of awaits) and emit references
// to async wrappers that were never declared. Params/Body are left shared:
// the spill paths never rewrite function signatures or bodies (ExprFunction
// is passed through unchanged).
func cloneExpr(n *hir.Expr) *hir.Expr {
	if n == nil {
		return nil
	}
	c := *n
	c.Left = cloneExpr(n.Left)
	c.Right = cloneExpr(n.Right)
	c.Operand = cloneExpr(n.Operand)
	c.Object = cloneExpr(n.Object)
	c.Computed = cloneExpr(n.Computed)
	c.Callee = cloneExpr(n.Callee)
	c.Condition = cloneExpr(n.Condition)
	c.WhenTrue = cloneExpr(n.WhenTrue)
	c.WhenFalse = cloneExpr(n.WhenFalse)
	if n.Args != nil {
		c.Args = make([]*hir.Expr, len(n.Args))
		for i, a := range n.Args {
			c.Args[i] = cloneExpr(a)
		}
	}
	if n.Elements != nil {
		c.Elements = make([]*hir.Expr, len(n.Elements))
		for i, e := range n.Elements {
			c.Elements[i] = cloneExpr(e)
		}
	}
	if n.Props != nil {
		c.Props = make([]hir.Property, len(n.Props))
		for i, p := range n.Props {
			c.Props[i] = p
			c.Props[i].Value = cloneExpr(p.Value)
			c.Props[i].Key = cloneExpr(p.Key)
		}
	}
	return &c
}

func exprHasAwait(n *hir.Expr) bool {
	if n == nil {
		return false
	}
	if n.Kind == hir.ExprAwait {
		return true
	}
	if n.Kind == hir.ExprFunction {
		return false
	}
	for _, child := range []*hir.Expr{n.Left, n.Right, n.Operand, n.Object, n.Computed, n.Callee,
		n.Condition, n.WhenTrue, n.WhenFalse} {
		if exprHasAwait(child) {
			return true
		}
	}
	for _, list := range [][]*hir.Expr{n.Args, n.Elements} {
		for _, item := range list {
			if exprHasAwait(item) {
				return true
			}
		}
	}
	for _, p := range n.Props {
		if exprHasAwait(p.Value) {
			return true
		}
	}
	return false
}

func stmtHasAwait(s *hir.Stmt) bool {
	if s == nil || s.Kind == hir.StmtFunction || s.Kind == hir.StmtClass {
		return false
	}
	if exprHasAwait(s.Expr) || exprHasAwait(s.Condition) || exprHasAwait(s.Update) || stmtHasAwait(s.Init) {
		return true
	}
	for _, expr := range s.Assignments {
		if exprHasAwait(expr) {
			return true
		}
	}
	for _, d := range s.Decls {
		if exprHasAwait(d.Init) {
			return true
		}
	}
	for _, b := range []*hir.Block{s.Body, s.Else} {
		if blockHasAwait(b) {
			return true
		}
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

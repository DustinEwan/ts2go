package cli

// emit-stats measures how much of a program's generated Go code relies on
// dynamic runtime dispatch versus statically lowered Go code. It is the
// drift metric for the native-lowering refactor: as the emitter gains
// tier-0/tier-1 lowerings (Go natives + prim kernels), dynamic dispatch and
// boxing counts should fall toward zero for statically typed programs.
//
// Categories counted from the emitted Go AST:
//
//   - dynamic_dispatch: calls resolved at runtime through the boxed Value ABI
//     (tsgo.CallMethod / tsgo.Call / tsgo.CallValueOn / tsgo.CallValueOn2).
//   - dynamic_member: property access resolved at runtime
//     (tsgo.Get / tsgo.Set / tsgo.Delete / tsgo.In / tsgo.OptionalGet ...).
//   - boxing: conversions that allocate a boxed tsgo.Value
//     (tsgo.Number / String / Bool / StringFromUTF16 / ObjectValue /
//     ArrayValue / Func / Native).
//   - typed_calls: call sites of generated functions whose signature is
//     statically typed (all params and return are Go natives such as
//     float64/string/bool, resolved from the file's own declarations).
//   - runtime_calls: total tsgo.* call sites (all of the above plus
//     composite Runtime-tier semantics like tsgo.JSONStringify).
//   - go_lines: total emitted lines, for normalization.

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DustinEwan/ts2go/internal/back/golang"
	"github.com/DustinEwan/ts2go/internal/lower"
)

var dynamicDispatchFuncs = map[string]bool{
	"CallMethod":   true,
	"Call":         true,
	"CallValueOn":  true,
	"CallValueOn2": true,
}

var dynamicMemberFuncs = map[string]bool{
	"Get":         true,
	"Set":         true,
	"Delete":      true,
	"In":          true,
	"InstanceOf":  true,
	"OptionalGet": true,
}

var boxingFuncs = map[string]bool{
	"Number":          true,
	"String":          true,
	"Bool":            true,
	"StringFromUTF16": true,
	"ObjectValue":     true,
	"ArrayValue":      true,
	"Func":            true,
	"Native":          true,
}

// goNativeTypes are the Go type expressions that mark a signature as
// statically typed for emit-stats purposes.
var goNativeTypes = map[string]bool{
	"float64": true, "string": true, "bool": true, "int": true,
}

type emitStats struct {
	Program         string         `json:"program"`
	DynamicDispatch int            `json:"dynamicDispatch"`
	UserFuncCalls   int            `json:"userFuncCalls"`
	DynamicMember   int            `json:"dynamicMember"`
	Boxing          int            `json:"boxing"`
	TypedCalls      int            `json:"typedCalls"`
	RuntimeCalls    int            `json:"runtimeCalls"`
	EmittedLines    int            `json:"emittedLines"`
	TopRuntimeFuncs map[string]int `json:"topRuntimeFuncs"`
}

func (s *emitStats) total() int {
	return s.DynamicDispatch + s.DynamicMember + s.Boxing + s.TypedCalls
}

func runEmitStats(args []string) int {
	fs := flag.NewFlagSet("emit-stats", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	jsonOut := fs.Bool("json", false, "emit JSON results (one object per program)")
	// Allow flags in any position: separate them from positional args first.
	flags := []string{}
	var positional []string
	for _, a := range args {
		if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
		} else {
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	path := "."
	if len(positional) > 0 {
		path = positional[0]
	}

	programs, err := discoverPrograms(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(programs) == 0 {
		fmt.Fprintf(os.Stderr, "emit-stats: no TypeScript programs found under %s\n", path)
		return 1
	}

	var stats []emitStats
	for _, prog := range programs {
		opts := &options{}
		c, err := compile(prog, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "emit-stats: %s: %v\n", prog, err)
			return 1
		}
		if len(c.result.Diagnostics) != 0 {
			fmt.Fprintf(os.Stderr, "emit-stats: %s does not compile cleanly; skipping stats\n", prog)
			continue
		}
		lowered := lower.Lower(c.program)
		generated, _, err := golang.EmitWithMap(lowered)
		if err != nil {
			fmt.Fprintf(os.Stderr, "emit-stats: %s: %v\n", prog, err)
			return 1
		}
		st := analyzeEmit(prog, generated)
		stats = append(stats, st)
	}

	if *jsonOut {
		data, err := json.MarshalIndent(stats, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(string(data))
		return 0
	}

	fmt.Printf("%-28s %8s %8s %8s %8s %8s %8s %8s\n",
		"program", "dynamic", "userfn", "member", "boxing", "typed", "rt:total", "lines")
	for _, st := range stats {
		fmt.Printf("%-28s %8d %8d %8d %8d %8d %8d %8d\n",
			st.Program, st.DynamicDispatch, st.UserFuncCalls, st.DynamicMember, st.Boxing,
			st.TypedCalls, st.RuntimeCalls, st.EmittedLines)
	}
	return 0
}

// discoverPrograms resolves the target path to a list of program roots. A
// directory is itself a program root when it contains a ts2go.json or a
// TypeScript entry; otherwise its immediate subdirectories are considered.
func discoverPrograms(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{path}, nil
	}
	if isProgramDir(path) {
		return []string{path}, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var programs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub := filepath.Join(path, e.Name())
		if isProgramDir(sub) {
			programs = append(programs, sub)
		}
	}
	sort.Strings(programs)
	return programs, nil
}

func isProgramDir(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "ts2go.json")); err == nil {
		return true
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.ts"))
	return err == nil && len(matches) > 0
}

func analyzeEmit(program string, generated []byte) emitStats {
	st := emitStats{
		Program:         filepath.Base(program),
		TopRuntimeFuncs: map[string]int{},
	}
	st.EmittedLines = countLines(generated)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", generated, 0)
	if err != nil {
		// Unparseable output is a compiler bug; surface it loudly.
		fmt.Fprintf(os.Stderr, "emit-stats: %s: emitted code failed to parse: %v\n", program, err)
		os.Exit(1)
	}
	// Resolve local function signatures so call sites can be classified as
	// typed (Go-native params/return) or dynamic (boxed tsgo.Value ABI).
	typedFn := map[string]bool{}
	valueFn := map[string]bool{}
	// userValVar tracks tsgo.Value variables that hold a generated user
	// function (assigned from tsgo.Func(...) or a *__fn implementation). A
	// tsgo.Call on one of these is user-function dispatch, not builtin dispatch
	// (criterion 14).
	userValVar := map[string]bool{}
	fnImpl := map[string]bool{}
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name == nil {
			continue
		}
		if isGeneratedFunc(fd.Name.Name) {
			fnImpl[fd.Name.Name] = true
		}
		if fd.Type.Results != nil && signatureResultIsTyped(fd.Type.Results.List) && signatureIsTyped(fd.Type.Params.List) {
			typedFn[fd.Name.Name] = true
		} else if len(fd.Type.Params.List) > 0 || fd.Type.Results != nil {
			valueFn[fd.Name.Name] = true
		}
	}
	// Scan assignments to collect user-function Value variables.
	ast.Inspect(file, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		lhs, ok := as.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		rhs := as.Rhs[0]
		// varName = tsgo.Func(...)
		if call, ok := rhs.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "tsgo" && sel.Sel.Name == "Func" {
					userValVar[lhs.Name] = true
				}
			}
		}
		// varName = someName__fn
		if ident, ok := rhs.(*ast.Ident); ok && fnImpl[ident.Name] {
			userValVar[lhs.Name] = true
		}
		return true
	})
	// Scan short variable declarations for function-valued locals. A local
	// bound via `x := tsgo.Arg(args, i)` (a callback parameter) or
	// `x := tsgo.Func(...)` holds a user function, so a tsgo.Call on it is
	// user-function dispatch, not builtin dispatch. (criterion 14)
	ast.Inspect(file, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		lhs, ok := as.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		call, ok := as.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "tsgo" &&
			(sel.Sel.Name == "Arg" || sel.Sel.Name == "Func") {
			userValVar[lhs.Name] = true
		}
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "tsgo" {
				fn := sel.Sel.Name
				st.RuntimeCalls++
				st.TopRuntimeFuncs[fn]++
				switch {
				case dynamicDispatchFuncs[fn]:
					// A tsgo.Call whose receiver is a generated user function
					// (a tsgo.Value variable holding tsgo.Func(...)) is a
					// user-function call, NOT builtin dispatch — count it separately
					// so the builtin-dispatch metric reflects only un-lowered builtin
					// method calls. (criterion 14)
					if fn == "Call" && len(call.Args) > 0 && isUserFuncReceiver(call.Args[0], userValVar) {
						st.UserFuncCalls++
					} else if fn == "Call" && len(call.Args) > 0 && isInlineFuncArg(call.Args[0]) {
						// tsgo.Call(tsgo.Func(...), ...) — an immediately-invoked inline
						// closure is user-function dispatch, not builtin dispatch.
						st.UserFuncCalls++
					} else {
						st.DynamicDispatch++
					}
				case dynamicMemberFuncs[fn]:
					st.DynamicMember++
				case boxingFuncs[fn]:
					st.Boxing++
				}
			}
			return true
		}
		if ident, ok := call.Fun.(*ast.Ident); ok {
			if typedFn[ident.Name] {
				st.TypedCalls++
			} else if valueFn[ident.Name] {
				// A direct call to a generated boxed-Value function. Calls into a
				// *__fn user-function implementation are user-function dispatch,
				// not builtin dispatch (criterion 14).
				if fnImpl[ident.Name] {
					st.UserFuncCalls++
				} else {
					st.DynamicDispatch++
				}
			}
		}
		return true
	})
	return st
}

// isUserFuncReceiver reports whether a tsgo.Call receiver expression is a bare
// identifier naming a generated user function (a function declared in the same
// file with a boxed tsgo.Value ABI). Those calls are user-function dispatch, not
// builtin method dispatch, so emit-stats counts them separately (criterion 14).
func isUserFuncReceiver(arg ast.Expr, userValVar map[string]bool) bool {
	if arg == nil {
		return false
	}
	ident, ok := arg.(*ast.Ident)
	return ok && userValVar[ident.Name]
}

// isGeneratedFunc reports whether a generated Go function name is one of the
// compiler-emitted user-function implementations: the boxed-Value `*__fn`
// bodies, the numeric-ABI `*__num` variants, and the class-constructor `*__ctor`
// bodies. A direct call into any of these is user-function dispatch, not builtin
// dispatch. (criterion 14)
func isGeneratedFunc(name string) bool {
	return strings.HasSuffix(name, "__fn") ||
		strings.HasSuffix(name, "__num") ||
		strings.HasSuffix(name, "__ctor")
}

// isInlineFuncArg reports whether an expression is an inline `tsgo.Func(...)`
// call (an immediately-invoked closure), which is user-function dispatch rather
// than builtin dispatch. (criterion 14)
func isInlineFuncArg(arg ast.Expr) bool {
	if arg == nil {
		return false
	}
	call, ok := arg.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "tsgo" && sel.Sel.Name == "Func"
}

func signatureIsTyped(fields []*ast.Field) bool {
	if len(fields) == 0 {
		return false
	}
	for _, f := range fields {
		if !fieldIsTyped(f.Type) {
			return false
		}
	}
	return true
}

func signatureResultIsTyped(results []*ast.Field) bool {
	for _, f := range results {
		if !fieldIsTyped(f.Type) {
			return false
		}
	}
	return true
}

func fieldIsTyped(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return goNativeTypes[t.Name]
	case *ast.StarExpr:
		return false // pointers are reference types; treat as dynamic surface
	case *ast.ArrayType:
		return fieldIsTyped(t.Elt)
	}
	return false
}

func countLines(src []byte) int {
	n := 0
	for _, b := range src {
		if b == '\n' {
			n++
		}
	}
	return n
}

package lower

import (
	"testing"

	"github.com/DustinEwan/ts2go/internal/config"
	"github.com/DustinEwan/ts2go/internal/hir"
	"github.com/DustinEwan/ts2go/internal/source"
)

func TestValidateHostDeclarations(t *testing.T) {
	declSpan := source.Span{File: "host.ts", Line: 1, Column: 1}
	callSpan := source.Span{File: "main.ts", Line: 3, Column: 1}
	program := &hir.Program{Files: []*hir.File{{
		Path: "main.ts",
		Statements: []*hir.Stmt{
			{Kind: hir.StmtFunction, Decl: &hir.Decl{
				Kind: hir.DeclAmbient, Ambient: true, Name: "__ts2goHost_notify", Span: declSpan,
			}},
			{Kind: hir.StmtFunction, Decl: &hir.Decl{
				Kind: hir.DeclAmbient, Ambient: true, Name: "__ts2goHost_onCallback", Span: declSpan,
			}},
			{Kind: hir.StmtExpression, Expr: &hir.Expr{
				Kind: hir.ExprCall, HostCall: "notify", Span: callSpan,
			}},
			{Kind: hir.StmtExpression, Expr: &hir.Expr{
				Kind: hir.ExprCall, HostCall: "missing", Span: callSpan,
			}},
		},
	}}}
	decls := map[string]HostSignature{
		"notify":     {Params: []string{"string", "string"}, Return: "void", Span: declSpan},
		"onCallback": {Params: []string{"(value: number) => void"}, Return: "void", Span: declSpan},
	}
	problems := ValidateHostDeclarations(program, decls)
	codes := make(map[string]int)
	for _, problem := range problems {
		codes[problem.Code]++
	}
	if codes["TSG6001"] != 1 {
		t.Fatalf("TSG6001 count = %d, want 1: %v", codes["TSG6001"], problems)
	}
	if codes["TSG6002"] != 1 {
		t.Fatalf("TSG6002 count = %d, want 1: %v", codes["TSG6002"], problems)
	}
	if len(problems) != 2 {
		t.Fatalf("diagnostics = %v, want exactly two", problems)
	}
}

func TestValidateHostDeclarationsContractDiagnostics(t *testing.T) {
	span := source.Span{File: "host.ts", Line: 1, Column: 1}
	program := &hir.Program{Files: []*hir.File{{
		Path: "main.ts",
		Statements: []*hir.Stmt{
			{Kind: hir.StmtFunction, Decl: &hir.Decl{Kind: hir.DeclAmbient, Ambient: true, Name: "__ts2goHost_onEvent", Span: span}},
			{Kind: hir.StmtFunction, Decl: &hir.Decl{Kind: hir.DeclAmbient, Ambient: true, Name: "__ts2goHost_fetch", Span: span}},
			{Kind: hir.StmtExpression, Expr: &hir.Expr{Kind: hir.ExprCall, HostCall: "onEvent", Span: span}},
			{Kind: hir.StmtExpression, Expr: &hir.Expr{Kind: hir.ExprCall, HostCall: "fetch", Span: span}},
		},
	}}}
	decls := map[string]HostSignature{
		"onEvent": {Params: []string{"(value: number) => void"}, Return: "void", Span: span},
		"fetch":   {Params: []string{}, Return: "string", Span: span},
	}
	opts := HostValidation{Declarations: map[string]HostContract{
		"onEvent": {CallbackOwner: "transferred"},
		"fetch":   {Cancellation: "await", Contexts: []string{"sync"}},
	}}
	problems := ValidateHostDeclarationsWithOptions(program, decls, opts)
	codes := make(map[string]int)
	for _, problem := range problems {
		codes[problem.Code]++
	}
	if codes["TSG6002"] != 2 {
		t.Errorf("TSG6002 count = %d, want 2: %v", codes["TSG6002"], problems)
	}
	if codes["TSG6004"] != 2 {
		t.Errorf("TSG6004 count = %d, want 2: %v", codes["TSG6004"], problems)
	}
}

func TestValidateHostCallContexts(t *testing.T) {
	span := source.Span{File: "main.ts", Line: 1, Column: 1}
	program := &hir.Program{Files: []*hir.File{{
		Path: "main.ts",
		Statements: []*hir.Stmt{
			{Kind: hir.StmtFunction, Decl: &hir.Decl{Kind: hir.DeclAmbient, Ambient: true, Name: "__ts2goHost_syncOnly", Span: span}},
			{Kind: hir.StmtFunction, Decl: &hir.Decl{
				Kind: hir.DeclFunction, Name: "handler", Async: true, Span: span,
				Body: &hir.Block{Statements: []*hir.Stmt{{
					Kind: hir.StmtExpression, Expr: &hir.Expr{Kind: hir.ExprCall, HostCall: "syncOnly", Span: span},
				}}},
			}},
		},
	}}}
	decls := map[string]HostSignature{
		"syncOnly": {Params: []string{}, Return: "void", Span: span, Contexts: []HostCallContext{HostCallSync}},
	}
	problems := ValidateHostDeclarations(program, decls)
	if len(problems) != 1 || problems[0].Code != "TSG6004" {
		t.Fatalf("problems = %v, want one TSG6004", problems)
	}
}

func TestCheckHostABI(t *testing.T) {
	if problems := CheckHostABI("contract/v1", ABIHash("contract/v1")); problems.HasErrors() {
		t.Fatalf("matching ABI reported mismatch: %v", problems)
	}
	problems := CheckHostABI("contract/v1", ABIHash("contract/v2"))
	if len(problems) != 1 || problems[0].Code != "TSG6003" {
		t.Fatalf("problems = %v, want one TSG6003", problems)
	}
}

func TestHostDeclarationSchemaNormalization(t *testing.T) {
	decls := map[string]config.HostDeclaration{
		"notify": {
			TS:           "declare function __ts2goHost_notify(message: string): void;",
			Go:           "host.Notify(args ...tsgo.Value) tsgo.Value",
			Contexts:     []string{"async", "sync"},
			Cancellation: string(HostCancelNone),
		},
		"onEvent": {Params: []string{"(value: number) => void"}, Return: "void"},
	}
	normalized := config.NormalizeHostDeclarations(decls)
	if len(normalized) != 2 || normalized[0].TS == "" && normalized[1].TS == "" {
		t.Fatalf("normalized = %v", normalized)
	}
	if normalized[0].CallbackOwner != config.HostCallbackCallerOwned || normalized[1].CallbackOwner != config.HostCallbackCallerOwned {
		t.Fatalf("callback ownership defaults = %v", normalized)
	}
	if got := normalized[1].Contexts; len(got) != 1 || got[0] != config.HostContextAny {
		t.Fatalf("context defaults = %v", got)
	}
	if got := normalized[0].Contexts; len(got) != 2 || got[0] != "async" || got[1] != "sync" {
		t.Fatalf("contexts = %v", got)
	}
	opts := HostValidationFromConfig(decls)
	if len(opts.Declarations) != 2 || opts.Declarations["notify"].Cancellation != string(HostCancelNone) {
		t.Fatalf("validation options = %+v", opts)
	}
}

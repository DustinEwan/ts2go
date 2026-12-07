// Package mir is the Go-shaped lowering IR consumed by the backend.
package mir

import "github.com/DustinEwan/ts2go/internal/hir"

// Program is a lowered HIR program with deterministic Go identifiers and an
// explicit map of JS operations to runtime functions.
type Program struct {
	HIR         *hir.Program
	Entry       string
	Names       map[string]string
	RuntimeOps  map[string]string
	Library     bool
	Package     string
	HostImport  string
	HostPackage string
	HostABI     string

	SourceHash string
	AsyncEntry bool
}

func (p *Program) Name(symbol, fallback string) string {
	if symbol != "" {
		if name, ok := p.Names[symbol]; ok {
			return name
		}
	}
	return fallback
}

func (p *Program) Op(kind string) (string, bool) {
	fn, ok := p.RuntimeOps[kind]
	return fn, ok
}

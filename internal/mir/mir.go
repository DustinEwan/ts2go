// Package mir is the Go-shaped lowering IR consumed by the backend.
package mir

import "github.com/DustinEwan/ts2go/internal/hir"

// Profile selects the lowering profile: the set of static-lowering
// transformations the backend applies. It is carried as explicit data so
// profile choices are pipeline configuration, not emitter switches (Phase B
// of the migration-enabler plan). There is no CLI/env surface: the
// production path always uses ProfileLegacy; the dual-run harness sets
// ProfileStatic programmatically and the D slices make it diverge
// incrementally behind per-slice gates.
type Profile int

const (
	// ProfileLegacy is the production profile: the behavior the contract
	// (docs/contract.md) pins today.
	ProfileLegacy Profile = iota
	// ProfileStatic is the candidate static-lowering profile exercised by
	// the dual-run harness. Until a D slice lands, it behaves identically to
	// ProfileLegacy.
	ProfileStatic
)

// String returns the profile name (for diagnostics/test output).
func (p Profile) String() string {
	switch p {
	case ProfileLegacy:
		return "legacy"
	case ProfileStatic:
		return "static"
	default:
		return "unknown"
	}
}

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
	// Profile is the lowering profile this program was lowered under.
	Profile Profile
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

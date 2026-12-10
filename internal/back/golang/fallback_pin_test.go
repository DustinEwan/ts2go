package golang

import (
	"testing"

	"github.com/DustinEwan/ts2go/internal/builtins"
)

// TestFailClosedMembersAreKernelLowered pins the C4 fail-closed precondition:
// every builtins prototype entry classified FallbackFailClosed for a String or
// Array receiver must be lowered to a static kernel by the emitter, so a
// shape-proven call site never silently retries the dynamic CallMethod ABI.
// The emitter's fail-closed guard (see call()) enforces this at emission time;
// this test pins the invariant at build time so a new FallbackFailClosed entry
// without a kernel lowering fails the suite instead of compiling.
func TestFailClosedMembersAreKernelLowered(t *testing.T) {
	for _, e := range builtins.Entries() {
		if e.Kind != builtins.KindMethod || e.Fallback != builtins.FallbackFailClosed {
			continue
		}
		for _, r := range e.Receivers {
			var lowered bool
			switch r {
			case builtins.ReceiverString:
				_, lowered = stringKernelNames[e.Member]
			case builtins.ReceiverArray:
				_, lowered = arrayKernelNames[e.Member]
			default:
				continue // only String/Array families lower to kernels
			}
			if !lowered && !kernelFailClosedBespoke[e.Member] {
				t.Errorf("builtins entry %q (%v) is FallbackFailClosed but has no static kernel lowering; the emitter would silently retry CallMethod at a shape-proven site", e.Member, r)
			}
		}
	}
}

// TestFailClosedGuardCoversBespokeMembers pins that the members listed in
// kernelFailClosedBespoke are exactly the FallbackFailClosed members whose
// kernel lowering is emitted through a bespoke case rather than the kernel
// maps, so the guard's exemption set cannot silently drift.
func TestFailClosedGuardCoversBespokeMembers(t *testing.T) {
	bespokeFailClosed := map[string]bool{}
	for _, e := range builtins.Entries() {
		if e.Kind != builtins.KindMethod || e.Fallback != builtins.FallbackFailClosed {
			continue
		}
		for _, r := range e.Receivers {
			if r != builtins.ReceiverString && r != builtins.ReceiverArray {
				continue
			}
			if _, inMap := stringKernelNames[e.Member]; !inMap {
				if _, inArr := arrayKernelNames[e.Member]; !inArr {
					bespokeFailClosed[e.Member] = true
				}
			}
		}
	}
	for member := range kernelFailClosedBespoke {
		if !bespokeFailClosed[member] {
			t.Errorf("kernelFailClosedBespoke lists %q, which is not a FallbackFailClosed member outside the kernel maps; the exemption set has drifted", member)
		}
	}
	for member := range bespokeFailClosed {
		if !kernelFailClosedBespoke[member] {
			t.Errorf("builtins FallbackFailClosed member %q is lowered through a bespoke case but is missing from kernelFailClosedBespoke; the emitter fail-closed guard would panic on it", member)
		}
	}
}

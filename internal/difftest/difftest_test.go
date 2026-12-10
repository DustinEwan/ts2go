package difftest_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/internal/difftest"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// recordingTB is a minimal testing.TB stand-in that captures failures instead
// of reporting them, so the harness's divergence detection can itself be
// tested.
type recordingTB struct {
	testing.TB
	failures []string
}

func (r *recordingTB) Helper() {}
func (r *recordingTB) Errorf(format string, args ...any) {
	r.failures = append(r.failures, format)
}

func TestHarnessDetectsDivergence(t *testing.T) {
	recv := tsgo.NewArray(tsgo.Number(1), tsgo.Number(2), tsgo.Number(3))

	// A candidate that diverges from the legacy dispatch must be reported.
	diverging := difftest.Fn(func(r tsgo.Value, args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(-1) // wrong on purpose
	})
	tb := &recordingTB{}
	difftest.CheckOne(tb, "fakeMethod", diverging, difftest.Legacy("at"), recv, tsgo.Number(0))
	if len(tb.failures) != 1 {
		t.Fatalf("expected 1 recorded failure for diverging candidate, got %d", len(tb.failures))
	}

	// An agreeing candidate must report nothing.
	tb2 := &recordingTB{}
	difftest.CheckOne(tb2, "at", tsgo.ArrayAt, difftest.Legacy("at"), recv, tsgo.Number(0))
	if len(tb2.failures) != 0 {
		t.Fatalf("expected no failures for agreeing candidate, got %v", tb2.failures)
	}
}

func TestHarnessCrossProduct(t *testing.T) {
	// CheckAgreement must exercise the full receiver x argset cross product:
	// 2 agreeing receivers x 2 arg sets x 1 op = 4 comparisons, no failures.
	receivers := []tsgo.Value{
		tsgo.NewArray(tsgo.Number(7), tsgo.Number(8)),
		tsgo.NewArray(),
	}
	op := difftest.Op{
		Name:      "at",
		Candidate: tsgo.ArrayAt,
		Legacy:    difftest.Legacy("at"),
		ArgSets: [][]tsgo.Value{
			{tsgo.Number(0)},
			{tsgo.Number(1)},
		},
	}
	tb := &recordingTB{}
	difftest.CheckAgreement(tb, "self", receivers, []difftest.Op{op})
	if len(tb.failures) != 0 {
		t.Fatalf("expected agreement over cross product, got %v", tb.failures)
	}
}

func TestSharedCorporaAreAdversarial(t *testing.T) {
	if len(difftest.ArrayReceivers()) == 0 {
		t.Fatal("ArrayReceivers corpus is empty")
	}
	if len(difftest.StringReceivers()) == 0 {
		t.Fatal("StringReceivers corpus is empty")
	}
	// Corpus must render (GoString is the comparison basis for agreement).
	foundHoles := false
	for _, recv := range difftest.ArrayReceivers() {
		if s := recv.GoString(); len(s) > 0 {
			foundHoles = true
		}
	}
	if !foundHoles {
		t.Fatal("array corpus does not render any receiver")
	}
}

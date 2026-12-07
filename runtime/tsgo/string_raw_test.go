package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestStringRawInterleavesSubstitutions(t *testing.T) {
	template := tsgo.NewObject()
	tsgo.Set(template, tsgo.String("raw"), tsgo.NewArray(tsgo.String("a"), tsgo.String("b")))

	if got := tsgo.StringRaw(template, tsgo.Number(1)).GoString(); got != "a1b" {
		t.Fatalf("String.raw = %q, want %q", got, "a1b")
	}
	assertStringRawThrows(t, "Cannot convert undefined or null to object", func() { tsgo.StringRaw() })
	badTemplate := tsgo.NewObject()
	tsgo.Set(badTemplate, tsgo.String("raw"), tsgo.Null)
	assertStringRawThrows(t, "Cannot convert undefined or null to object", func() {
		tsgo.StringRaw(badTemplate, tsgo.Number(1))
	})
	if got := tsgo.StringRaw(template, tsgo.Number(1), tsgo.Number(2), tsgo.Number(3)).GoString(); got != "a1b" {
		t.Fatalf("String.raw with extra substitutions = %q, want %q", got, "a1b")
	}
}

func assertStringRawThrows(t *testing.T, message string, fn func()) {
	t.Helper()
	caught := false
	tsgo.TryCatch(func() {
		fn()
	}, func(v tsgo.Value) {
		caught = true
		if got := v.Object().Get(tsgo.String("message")).GoString(); got != message {
			t.Fatalf("thrown message = %q, want %q", got, message)
		}
	})
	if !caught {
		t.Fatal("expected String.raw to throw")
	}
}

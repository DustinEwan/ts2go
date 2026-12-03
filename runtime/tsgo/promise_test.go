package tsgo_test

import (
	"strings"
	"testing"

	"github.com/dusti/ts2go/runtime/tsgo"
)

func TestPromiseThenRunsAfterSynchronousCode(t *testing.T) {
	tsgo.ResetMicrotasks()
	out := captureOutput(t, false, func() {
		tsgo.Main(func() tsgo.Value {
			tsgo.Print(tsgo.String("sync-a"))
			tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(1)), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("then"), tsgo.Arg(args, 0))
				return tsgo.Undefined
			}))
			tsgo.Print(tsgo.String("sync-b"))
			return tsgo.Undefined
		})
	})
	if want := "sync-a\nsync-b\nthen 1\n"; out != want {
		t.Errorf("Promise output = %q, want %q", out, want)
	}
}

func TestPromiseChainedThenOrderingMatchesNode(t *testing.T) {
	tsgo.ResetMicrotasks()
	out := captureOutput(t, false, func() {
		tsgo.Main(func() tsgo.Value {
			tsgo.Print(tsgo.String("sync-a"))
			first := tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(1)), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("then1"), tsgo.Arg(args, 0))
				return tsgo.Add(tsgo.Arg(args, 0), tsgo.Number(1))
			}))
			tsgo.CallMethod(first, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("then2"), tsgo.Arg(args, 0))
				return tsgo.Undefined
			}))
			tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(2)), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("then3"), tsgo.Arg(args, 0))
				return tsgo.Undefined
			}))
			tsgo.Print(tsgo.String("sync-b"))
			return tsgo.Undefined
		})
	})
	// Node prints: sync-a, sync-b, then1 1, then3 2, then2 2.
	if want := "sync-a\nsync-b\nthen1 1\nthen3 2\nthen2 2\n"; out != want {
		t.Errorf("chained order = %q, want %q", out, want)
	}
}

func TestPromiseReturningCallbackWaitsOneTick(t *testing.T) {
	tsgo.ResetMicrotasks()
	out := captureOutput(t, false, func() {
		tsgo.Main(func() tsgo.Value {
			first := tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(1)), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("first"), tsgo.Arg(args, 0))
				return tsgo.PromiseResolve(tsgo.Number(2))
			}))
			tsgo.CallMethod(first, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("second"), tsgo.Arg(args, 0))
				return tsgo.Undefined
			}))
			tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(3)), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
				tsgo.Print(tsgo.String("other"), tsgo.Arg(args, 0))
				return tsgo.Undefined
			}))
			return tsgo.Undefined
		})
	})
	if want := "first 1\nother 3\nsecond 2\n"; out != want {
		t.Errorf("adopted promise order = %q, want %q", out, want)
	}
}

func TestPromiseMultipleThenAndRejectionHandlers(t *testing.T) {
	tsgo.ResetMicrotasks()
	var events []string
	record := func(label string) func(...tsgo.Value) tsgo.Value {
		return func(args ...tsgo.Value) tsgo.Value {
			events = append(events, label+":"+tsgo.Arg(args, 0).GoString())
			return tsgo.String("recovered")
		}
	}

	fulfilled := tsgo.PromiseResolve(tsgo.Number(7))
	tsgo.CallMethod(fulfilled, "then", tsgo.Native(record("first")))
	tsgo.CallMethod(fulfilled, "then", tsgo.Native(record("second")))

	rejected := tsgo.PromiseReject(tsgo.String("bad"))
	caught := tsgo.CallMethod(rejected, "then", tsgo.Undefined, tsgo.Native(record("rejected")))
	tsgo.CallMethod(caught, "then", tsgo.Native(record("after-catch")))

	// A rejection without its own handler propagates to the derived promise.
	forwarded := tsgo.PromiseReject(tsgo.String("forwarded"))
	derived := tsgo.CallMethod(forwarded, "then", tsgo.Native(record("skipped")))
	tsgo.CallMethod(derived, "then", tsgo.Undefined, tsgo.Native(record("forward-caught")))

	// A throwing handler rejects the promise returned by .then.
	throwing := tsgo.CallMethod(tsgo.PromiseResolve(tsgo.Number(1)), "then", tsgo.Native(func(...tsgo.Value) tsgo.Value {
		tsgo.Throw(tsgo.Error("boom"))
		return tsgo.Undefined
	}))
	tsgo.CallMethod(throwing, "then", tsgo.Undefined, tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		reason := tsgo.Arg(args, 0).Object()
		events = append(events, "thrown:"+reason.Get(tsgo.String("message")).GoString())
		return tsgo.Undefined
	}))

	if err := captureOutput(t, true, func() { tsgo.RunMicrotasks() }); err != "" {
		t.Errorf("handled rejections wrote to stderr: %q", err)
	}
	want := []string{
		"first:7", "second:7", "rejected:bad", "after-catch:recovered",
		"forward-caught:forwarded", "thrown:boom",
	}
	if got := strings.Join(events, ","); got != strings.Join(want, ",") {
		t.Errorf("events = %v, want %v", events, want)
	}
}

func TestPromiseUnhandledRejectionReportedAtDrain(t *testing.T) {
	tsgo.ResetMicrotasks()
	out := captureOutput(t, true, func() {
		tsgo.PromiseReject(tsgo.String("unhandled"))
		tsgo.RunMicrotasks()
	})
	if out != "unhandled\n" {
		t.Errorf("unhandled rejection output = %q, want %q", out, "unhandled\n")
	}
	if again := captureOutput(t, true, func() { tsgo.RunMicrotasks() }); again != "" {
		t.Errorf("unhandled rejection reported twice: %q", again)
	}

	tsgo.ResetMicrotasks()
	out = captureOutput(t, true, func() {
		// A fulfillment-only observer still leaves a rejection to report on
		// the promise returned by .then, exactly once.
		tsgo.CallMethod(tsgo.PromiseReject(tsgo.String("forwarded")), "then", tsgo.Native(func(...tsgo.Value) tsgo.Value {
			return tsgo.Undefined
		}))
		tsgo.RunMicrotasks()
	})
	if out != "forwarded\n" {
		t.Errorf("propagated rejection output = %q, want %q", out, "forwarded\n")
	}
}

func TestPromiseHiddenState(t *testing.T) {
	tsgo.ResetMicrotasks()
	promise := tsgo.PromiseResolve(tsgo.Number(1))
	for _, key := range []string{"state", "value", "reason", "\x00tsgo.Promise"} {
		if got := tsgo.Get(promise, tsgo.String(key)); !got.IsUndefined() {
			t.Errorf("Get(promise, %q) = %v, want undefined", key, got)
		}
	}
	keys := promise.Object().Keys()
	if len(keys) != 0 {
		t.Errorf("promise own keys = %v, want none", keys)
	}
	if got := tsgo.JSONStringify(promise); got.GoString() != "{}" {
		t.Errorf("JSONStringify(promise) = %s, want {}", got.GoString())
	}
	if !tsgo.StrictEqual(tsgo.PromiseResolve(promise), promise) {
		t.Error("Promise.resolve(promise) should return the same promise")
	}
	derived := tsgo.CallMethod(promise, "then", tsgo.Native(func(...tsgo.Value) tsgo.Value { return tsgo.Undefined }))
	if tsgo.StrictEqual(derived, promise) {
		t.Error(".then should return a new promise")
	}
	tsgo.RunMicrotasks()
}

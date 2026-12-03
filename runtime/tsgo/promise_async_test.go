package tsgo_test

import (
	"strings"
	"testing"

	"github.com/dusti/ts2go/runtime/tsgo"
)

func TestAsyncAwaitRunsResumesOnTheFIFOQueue(t *testing.T) {
	tsgo.ResetMicrotasks()
	var trace []string
	promise := tsgo.AsyncStart(func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
		trace = append(trace, "start")
		tsgo.Await(tsgo.Number(1), func(v tsgo.Value) tsgo.Value {
			trace = append(trace, "resume")
			resolve(v)
			return tsgo.Undefined
		}, reject)
		return tsgo.Undefined
	})
	tsgo.QueueMicrotask(func() tsgo.Value {
		trace = append(trace, "queued")
		return tsgo.Undefined
	})
	settled := false
	tsgo.PromiseThen(promise, tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		trace = append(trace, "then:"+tsgo.Arg(args, 0).ToStringValue().GoString())
		settled = true
		return tsgo.Undefined
	}), tsgo.Undefined)
	tsgo.RunMicrotasks()

	if got, want := strings.Join(trace, ","), "start,resume,queued,then:1"; got != want {
		t.Fatalf("async trace = %q, want %q", got, want)
	}
	if !settled {
		t.Fatal("async promise did not settle")
	}
}

func TestAsyncThrowsAndAwaitRejectionsBecomePromiseRejections(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
		body func(func(tsgo.Value), func(tsgo.Value)) tsgo.Value
	}{
		{"throw", "sync", func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
			tsgo.Throw(tsgo.String("sync"))
			return tsgo.Undefined
		}},
		{"await rejected", "async", func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
			tsgo.Await(tsgo.PromiseReject(tsgo.String("async")), func(v tsgo.Value) tsgo.Value {
				t.Fatal("rejected await resumed")
				return tsgo.Undefined
			}, reject)
			return tsgo.Undefined
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tsgo.ResetMicrotasks()
			promise := tsgo.AsyncStart(tc.body)
			var reason string
			handled := false
			tsgo.PromiseThen(promise, tsgo.Undefined, tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
				reason = tsgo.Arg(args, 0).ToStringValue().GoString()
				handled = true
				return tsgo.Undefined
			}))
			tsgo.RunMicrotasks()
			if !handled {
				t.Fatal("rejection was not handled")
			}
			if reason != tc.want {
				t.Fatalf("reason = %q, want %q", reason, tc.want)
			}
		})
	}
}

func TestAsyncRejectsThenables(t *testing.T) {
	tsgo.ResetMicrotasks()
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("then"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		t.Fatal("thenable was called")
		return tsgo.Undefined
	}))
	promise := tsgo.AsyncStart(func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
		tsgo.Await(obj, func(v tsgo.Value) tsgo.Value {
			t.Fatal("thenable resumed the async body")
			return tsgo.Undefined
		}, reject)
		return tsgo.Undefined
	})
	var reason string
	handled := false
	tsgo.PromiseThen(promise, tsgo.Undefined, tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		reason = tsgo.Get(tsgo.Arg(args, 0), tsgo.String("message")).ToStringValue().GoString()
		handled = true
		return tsgo.Undefined
	}))
	tsgo.RunMicrotasks()
	if !handled || !strings.Contains(reason, "thenables are unsupported") {
		t.Fatalf("want stable thenable TypeError, got handled=%v reason=%q", handled, reason)
	}
}

func TestAsyncMainDrainsAndReportsRejection(t *testing.T) {
	tsgo.ResetMicrotasks()
	var trace []string
	code := tsgo.AsyncMain(func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
		trace = append(trace, "start")
		tsgo.Await(tsgo.Number(7), func(v tsgo.Value) tsgo.Value {
			trace = append(trace, "resume")
			resolve(v)
			return tsgo.Undefined
		}, reject)
		return tsgo.Undefined
	})
	if code != 0 || strings.Join(trace, ",") != "start,resume" {
		t.Fatalf("AsyncMain = %d, trace %q", code, strings.Join(trace, ","))
	}

	tsgo.ResetMicrotasks()
	var stderr string
	code = 0
	stderr = captureOutput(t, true, func() {
		code = tsgo.AsyncMain(func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
			reject(tsgo.String("top-level"))
			return tsgo.Undefined
		})
	})
	if code != 1 || !strings.Contains(stderr, "top-level") {
		t.Fatalf("rejected AsyncMain = %d, stderr %q", code, stderr)
	}
}

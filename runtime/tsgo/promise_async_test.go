package tsgo_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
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

func TestAsyncAssimilatesThenables(t *testing.T) {
	tsgo.ResetMicrotasks()
	var thenCalls int
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("then"), tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		thenCalls++
		tsgo.Call(tsgo.Arg(args, 0), tsgo.Number(7))
		return tsgo.Undefined
	}))
	var resumed bool
	var got float64
	var resolveBody func(tsgo.Value)
	promise := tsgo.AsyncStart(func(resolve func(tsgo.Value), reject func(tsgo.Value)) tsgo.Value {
		resolveBody = resolve
		tsgo.Await(obj, func(v tsgo.Value) tsgo.Value {
			resumed = true
			got = v.ToNumber()
			resolveBody(v)
			return tsgo.Undefined
		}, reject)
		return tsgo.Undefined
	})
	var fulfilled bool
	var result float64
	tsgo.PromiseThen(promise, tsgo.Func(func(this tsgo.Value, args ...tsgo.Value) tsgo.Value {
		fulfilled, result = true, tsgo.Arg(args, 0).ToNumber()
		return tsgo.Undefined
	}), tsgo.Undefined)
	for i := 0; i < 20 && !fulfilled; i++ {
		tsgo.RunMicrotasks()
	}
	if thenCalls != 1 {
		t.Fatalf("then called %d times, want 1", thenCalls)
	}
	if !resumed || got != 7 || !fulfilled || result != 7 {
		t.Fatalf("resumed=%v got=%v fulfilled=%v result=%v", resumed, got, fulfilled, result)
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

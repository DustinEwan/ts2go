package tsgo_test

import (
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestNewPromiseResolves(t *testing.T) {
	tsgo.ResetMicrotasks()
	p := tsgo.NewPromise(tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		tsgo.CallValueOn(tsgo.Arg(args, 0), tsgo.Undefined, tsgo.Number(42))
		return tsgo.Undefined
	}))
	got := ""
	tsgo.PromiseThen(p, tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		got = tsgo.Arg(args, 0).ToStringValue().GoString()
		return tsgo.Undefined
	}), tsgo.Undefined)
	tsgo.RunMicrotasks()
	if got != "42" {
		t.Fatalf("resolved = %q", got)
	}
}

func TestNewPromiseReject(t *testing.T) {
	tsgo.ResetMicrotasks()
	p := tsgo.NewPromise(tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		tsgo.CallValueOn(tsgo.Arg(args, 1), tsgo.Undefined, tsgo.String("nope"))
		return tsgo.Undefined
	}))
	got := ""
	tsgo.PromiseCatch(p, tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		got = tsgo.Arg(args, 0).ToStringValue().GoString()
		return tsgo.Undefined
	}))
	tsgo.RunMicrotasks()
	if got != "nope" {
		t.Fatalf("rejected = %q", got)
	}
}

func TestNewPromiseExecutorThrowRejects(t *testing.T) {
	tsgo.ResetMicrotasks()
	p := tsgo.NewPromise(tsgo.Func(func(_ tsgo.Value, _ ...tsgo.Value) tsgo.Value {
		tsgo.Throw(tsgo.String("boom"))
		return tsgo.Undefined
	}))
	got := ""
	tsgo.PromiseCatch(p, tsgo.Func(func(_ tsgo.Value, args ...tsgo.Value) tsgo.Value {
		got = tsgo.Arg(args, 0).ToStringValue().GoString()
		return tsgo.Undefined
	}))
	tsgo.RunMicrotasks()
	if got != "boom" {
		t.Fatalf("rejected = %q", got)
	}
}

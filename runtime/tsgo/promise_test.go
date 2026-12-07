package tsgo_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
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

func TestPromiseResolveThenableTraces(t *testing.T) {
	cases := []struct {
		name  string
		setup func(log *[]string)
		want  []string
	}{
		{
			name: "thenable to thenable",
			setup: func(log *[]string) {
				outer := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "outer then")
					inner := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
						*log = append(*log, "inner then")
						return tsgo.Call(resolve, tsgo.String("done"))
					})
					return tsgo.Call(resolve, inner)
				})
				p := tsgo.PromiseResolve(outer)
				tsgo.CallMethod(p, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "got:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"outer then", "tail", "inner then", "got:done"},
		},
		{
			name: "rejected thenable",
			setup: func(log *[]string) {
				t := thenableWith(func(_ tsgo.Value, _, reject tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					return tsgo.Call(reject, tsgo.String("boom"))
				})
				p := tsgo.PromiseResolve(t)
				recovered := tsgo.CallMethod(p, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "catch:"+tsgo.Arg(args, 0).GoString())
					return tsgo.String("recovered")
				}))
				tsgo.CallMethod(recovered, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "then:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"then", "tail", "catch:boom", "then:recovered"},
		},
		{
			name: "non-callable then is a plain value",
			setup: func(log *[]string) {
				plain := tsgo.NewObject()
				tsgo.Set(plain, tsgo.String("then"), tsgo.Number(1))
				tsgo.Set(plain, tsgo.String("tag"), tsgo.String("plain"))
				tsgo.CallMethod(tsgo.PromiseResolve(plain), "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "got:"+tsgo.Get(tsgo.Arg(args, 0), tsgo.String("tag")).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"got:plain", "tail"},
		},
		{
			name: "self resolution rejects with TypeError",
			setup: func(log *[]string) {
				var p tsgo.Value
				t := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					tsgo.Call(resolve, p)
					return tsgo.Call(resolve, tsgo.String("late"))
				})
				p = tsgo.PromiseResolve(t)
				tsgo.CallMethod(p, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "rejected:"+thenableErrorMessage(tsgo.Arg(args, 0)))
					return tsgo.Undefined
				}))
			},
			want: []string{"then", "tail", "rejected:Chaining cycle detected for promise #<Promise>"},
		},
		{
			name: "callback returning a runtime promise waits one tick",
			setup: func(log *[]string) {
				p := tsgo.PromiseResolve(tsgo.String("first"))
				other := tsgo.PromiseResolve(tsgo.String("other"))
				derived := tsgo.CallMethod(p, "then", tsgo.Native(func(...tsgo.Value) tsgo.Value {
					*log = append(*log, "first")
					return other
				}))
				tsgo.CallMethod(other, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "other:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				tsgo.CallMethod(derived, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "second:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"first", "other:other", "tail", "second:other"},
		},
		{
			name: "callback returning a thenable",
			setup: func(log *[]string) {
				p := tsgo.PromiseResolve(tsgo.String("first"))
				t := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "thenable then")
					return tsgo.Call(resolve, tsgo.String("other"))
				})
				derived := tsgo.CallMethod(p, "then", tsgo.Native(func(...tsgo.Value) tsgo.Value {
					*log = append(*log, "first")
					return t
				}))
				tsgo.CallMethod(derived, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "second:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"first", "tail", "thenable then", "second:other"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tsgo.ResetMicrotasks()
			defer tsgo.ResetMicrotasks()

			var log []string
			tc.setup(&log)
			tsgo.QueueMicrotask(func() tsgo.Value {
				log = append(log, "tail")
				return tsgo.Undefined
			})

			stderr := captureOutput(t, true, func() { tsgo.RunMicrotasks() })
			if stderr != "" {
				t.Errorf("unexpected stderr: %q", stderr)
			}
			if got, want := strings.Join(log, ","), strings.Join(tc.want, ","); got != want {
				t.Errorf("trace = %q, want %q", got, want)
			}
		})
	}
}

func TestPromiseUnhandledRejectionTraces(t *testing.T) {
	var reportedOnce tsgo.Value
	cases := []struct {
		name       string
		setup      func(log *[]string)
		afterFirst func(log *[]string)
		want       []string
		wantStderr string
	}{
		{
			name: "no handler",
			setup: func(log *[]string) {
				tsgo.PromiseReject(tsgo.String("boom"))
			},
			wantStderr: "boom\n",
		},
		{
			name: "handler attached before drain",
			setup: func(log *[]string) {
				p := tsgo.PromiseReject(tsgo.String("boom"))
				tsgo.CallMethod(p, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "handled:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want: []string{"handled:boom"},
		},
		{
			name: "handler attached in a later microtask",
			setup: func(log *[]string) {
				p := tsgo.PromiseReject(tsgo.String("boom"))
				tsgo.QueueMicrotask(func() tsgo.Value {
					tsgo.CallMethod(p, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
						*log = append(*log, "handled:"+tsgo.Arg(args, 0).GoString())
						return tsgo.Undefined
					}))
					return tsgo.Undefined
				})
			},
			want: []string{"handled:boom"},
		},
		{
			name: "derived rejection is reported once",
			setup: func(log *[]string) {
				tsgo.CallMethod(tsgo.PromiseReject(tsgo.String("boom")), "catch", tsgo.Native(func(...tsgo.Value) tsgo.Value {
					return tsgo.PromiseReject(tsgo.String("forwarded"))
				}))
			},
			wantStderr: "forwarded\n",
		},
		{
			name: "throwing microtask does not skip later handler",
			setup: func(log *[]string) {
				p := tsgo.PromiseReject(tsgo.String("boom"))
				tsgo.QueueMicrotask(func() tsgo.Value {
					tsgo.Throw(tsgo.String("micro boom"))
					return tsgo.Undefined
				})
				tsgo.QueueMicrotask(func() tsgo.Value {
					tsgo.CallMethod(p, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
						*log = append(*log, "handled:"+tsgo.Arg(args, 0).GoString())
						return tsgo.Undefined
					}))
					return tsgo.Undefined
				})
			},
			want:       []string{"handled:boom"},
			wantStderr: "micro boom\n",
		},
		{
			name: "reported rejection is never printed twice",
			setup: func(log *[]string) {
				reportedOnce = tsgo.PromiseReject(tsgo.String("boom"))
			},
			afterFirst: func(log *[]string) {
				tsgo.CallMethod(reportedOnce, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "late:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
			},
			want:       []string{"late:boom"},
			wantStderr: "boom\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tsgo.ResetMicrotasks()
			defer tsgo.ResetMicrotasks()

			var log []string
			tc.setup(&log)
			stderr := captureOutput(t, true, func() {
				tsgo.RunMicrotasks()
				if tc.afterFirst != nil {
					tc.afterFirst(&log)
					tsgo.RunMicrotasks()
				}
			})
			if stderr != tc.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr, tc.wantStderr)
			}
			if got, want := strings.Join(log, ","), strings.Join(tc.want, ","); got != want {
				t.Errorf("trace = %q, want %q", got, want)
			}
		})
	}
}

func TestPromiseStaticsAndInstanceMethods(t *testing.T) {
	cases := []struct {
		name  string
		setup func(log *[]string) func()
		want  []string
	}{
		{
			name: "all resolves in input order",
			setup: func(log *[]string) func() {
				p := tsgo.PromiseResolve(tsgo.String("p"))
				t := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "thenable then")
					return tsgo.Call(resolve, tsgo.Number(7))
				})
				all := tsgo.PromiseAll(tsgo.NewArray(tsgo.String("a"), p, t))
				tsgo.CallMethod(all, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "all:"+tsgo.JSONStringify(tsgo.Arg(args, 0)).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"thenable then", "tail", `all:["a","p",7]`},
		},
		{
			name: "all rejects fast",
			setup: func(log *[]string) func() {
				slow := thenableWith(func(_ tsgo.Value, _, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "slow then")
					return tsgo.Undefined
				})
				all := tsgo.PromiseAll(tsgo.NewArray(slow, tsgo.PromiseReject(tsgo.String("fast"))))
				tsgo.CallMethod(all, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "all:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"slow then", "tail", "all:fast"},
		},
		{
			name: "race settles once",
			setup: func(log *[]string) func() {
				var slowResolve tsgo.Value
				slow := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "thenable then")
					slowResolve = resolve
					return tsgo.Undefined
				})
				slowPromise := tsgo.PromiseResolve(slow)
				tsgo.CallMethod(slowPromise, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "slow:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				race := tsgo.PromiseRace(tsgo.NewArray(slowPromise, tsgo.PromiseReject(tsgo.String("fast"))))
				tsgo.CallMethod(race, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "race:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				return func() {
					tsgo.CallMethod(race, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
						*log = append(*log, "race2:"+tsgo.Arg(args, 0).GoString())
						return tsgo.Undefined
					}))
					tsgo.Call(slowResolve, tsgo.String("slow"))
				}
			},
			want: []string{"thenable then", "tail", "race:fast", "race2:fast", "slow:slow"},
		},
		{
			name: "catch recovers",
			setup: func(log *[]string) func() {
				caught := tsgo.CallMethod(tsgo.PromiseReject(tsgo.String("bad")), "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "catch:"+tsgo.Arg(args, 0).GoString())
					return tsgo.String("recovered")
				}))
				tsgo.CallMethod(caught, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "then:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"catch:bad", "tail", "then:recovered"},
		},
		{
			name: "finally preserves fulfillment",
			setup: func(log *[]string) func() {
				p := tsgo.PromiseResolve(tsgo.String("value"))
				final := tsgo.CallMethod(p, "finally", tsgo.Native(func(...tsgo.Value) tsgo.Value {
					*log = append(*log, "finally")
					return tsgo.String("ignored")
				}))
				tsgo.CallMethod(final, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "then:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"finally", "tail", "then:value"},
		},
		{
			name: "finally waits for cleanup thenable and preserves rejection",
			setup: func(log *[]string) func() {
				p := tsgo.PromiseReject(tsgo.String("bad"))
				final := tsgo.CallMethod(p, "finally", tsgo.Native(func(...tsgo.Value) tsgo.Value {
					*log = append(*log, "finally")
					return thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
						*log = append(*log, "cleanup then")
						return tsgo.Call(resolve, tsgo.String("ignored"))
					})
				}))
				tsgo.CallMethod(final, "catch", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "catch:"+tsgo.Arg(args, 0).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"finally", "tail", "cleanup then", "catch:bad"},
		},
		{
			name: "all adapter with array argument",
			setup: func(log *[]string) func() {
				all := tsgo.PromiseAllFunc(tsgo.NewArray(tsgo.String("a"), tsgo.Number(2)))
				tsgo.CallMethod(all, "then", tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
					*log = append(*log, "global:"+tsgo.JSONStringify(tsgo.Arg(args, 0)).GoString())
					return tsgo.Undefined
				}))
				return nil
			},
			want: []string{"tail", `global:["a",2]`},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tsgo.ResetMicrotasks()
			defer tsgo.ResetMicrotasks()

			var log []string
			continuation := tc.setup(&log)
			tsgo.QueueMicrotask(func() tsgo.Value {
				log = append(log, "tail")
				return tsgo.Undefined
			})

			stderr := captureOutput(t, true, func() {
				tsgo.RunMicrotasks()
				if continuation != nil {
					continuation()
					tsgo.RunMicrotasks()
				}
			})
			if stderr != "" {
				t.Errorf("unexpected stderr: %q", stderr)
			}
			if got, want := strings.Join(log, ","), strings.Join(tc.want, ","); got != want {
				t.Errorf("trace = %q, want %q", got, want)
			}
		})
	}
}

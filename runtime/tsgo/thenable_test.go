package tsgo_test

import (
	"strings"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// thenableWith builds a plain object whose then method is a Go closure. The
// closures handed to it are the runtime's resolve/reject function values.
func thenableWith(then func(this tsgo.Value, resolve, reject tsgo.Value) tsgo.Value) tsgo.Value {
	v := tsgo.NewObject()
	tsgo.Set(v, tsgo.String("then"), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		return then(tsgo.Undefined, tsgo.Arg(args, 0), tsgo.Arg(args, 1))
	}))
	return v
}

func thenableErrorMessage(v tsgo.Value) string {
	if o := v.Object(); o != nil {
		if message := o.Get(tsgo.String("message")); !message.IsUndefined() {
			return message.GoString()
		}
	}
	return v.GoString()
}

func TestThenableAssimilateFIFO(t *testing.T) {
	type outcome struct {
		fulfilled   bool
		description string
	}

	cases := []struct {
		name    string
		build   func(log *[]string) (tsgo.Value, func(tsgo.Value) string)
		want    []string
		wantOut outcome
	}{
		{
			name: "thenable to thenable",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				outer := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "outer then")
					inner := thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
						*log = append(*log, "inner then")
						return tsgo.Call(resolve, tsgo.String("done"))
					})
					return tsgo.Call(resolve, inner)
				})
				return outer, func(v tsgo.Value) string { return v.GoString() }
			},
			want:    []string{"outer then", "tail", "inner then", "resolved:done"},
			wantOut: outcome{true, "done"},
		},
		{
			name: "rejected thenable",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				return thenableWith(func(_ tsgo.Value, _, reject tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					return tsgo.Call(reject, tsgo.String("boom"))
				}), func(v tsgo.Value) string { return v.GoString() }
			},
			want:    []string{"then", "rejected:boom", "tail"},
			wantOut: outcome{false, "boom"},
		},
		{
			name: "non-callable then is a plain value",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				plain := tsgo.NewObject()
				tsgo.Set(plain, tsgo.String("then"), tsgo.Number(1))
				tsgo.Set(plain, tsgo.String("tag"), tsgo.String("plain"))
				return plain, func(v tsgo.Value) string {
					return tsgo.Get(v, tsgo.String("tag")).GoString()
				}
			},
			want:    []string{"resolved:plain", "tail"},
			wantOut: outcome{true, "plain"},
		},
		{
			name: "settle once",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				return thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					tsgo.Call(resolve, tsgo.String("first"))
					return tsgo.Call(resolve, tsgo.String("second"))
				}), func(v tsgo.Value) string { return v.GoString() }
			},
			want:    []string{"then", "resolved:first", "tail"},
			wantOut: outcome{true, "first"},
		},
		{
			name: "reject settles once",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				return thenableWith(func(_ tsgo.Value, _, reject tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					tsgo.Call(reject, tsgo.String("bad"))
					return tsgo.Call(reject, tsgo.String("worse"))
				}), func(v tsgo.Value) string { return v.GoString() }
			},
			want:    []string{"then", "rejected:bad", "tail"},
			wantOut: outcome{false, "bad"},
		},
		{
			name: "thrown then value becomes rejection",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				return thenableWith(func(_ tsgo.Value, _, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					tsgo.Throw(tsgo.String("bad"))
					return tsgo.Undefined
				}), func(v tsgo.Value) string { return v.GoString() }
			},
			want:    []string{"then", "rejected:bad", "tail"},
			wantOut: outcome{false, "bad"},
		},
		{
			name: "self resolution",
			build: func(log *[]string) (tsgo.Value, func(tsgo.Value) string) {
				var self tsgo.Value
				self = thenableWith(func(_ tsgo.Value, resolve, _ tsgo.Value) tsgo.Value {
					*log = append(*log, "then")
					return tsgo.Call(resolve, self)
				})
				return self, thenableErrorMessage
			},
			want: []string{
				"then",
				"rejected:Chaining cycle detected for promise #<Promise>",
				"tail",
			},
			wantOut: outcome{false, "Chaining cycle detected for promise #<Promise>"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tsgo.ResetMicrotasks()
			defer tsgo.ResetMicrotasks()

			var log []string
			value, describe := tc.build(&log)
			var got outcome
			tsgo.ThenableAssimilate(value,
				func(v tsgo.Value) tsgo.Value {
					text := describe(v)
					log = append(log, "resolved:"+text)
					got = outcome{true, text}
					return tsgo.Undefined
				},
				func(v tsgo.Value) tsgo.Value {
					text := describe(v)
					log = append(log, "rejected:"+text)
					got = outcome{false, text}
					return tsgo.Undefined
				})
			tsgo.QueueMicrotask(func() tsgo.Value {
				log = append(log, "tail")
				return tsgo.Undefined
			})

			stderr := captureOutput(t, true, func() { tsgo.RunMicrotasks() })
			if stderr != "" {
				t.Errorf("unexpected stderr: %q", stderr)
			}
			if gotTrace, wantTrace := strings.Join(log, ","), strings.Join(tc.want, ","); gotTrace != wantTrace {
				t.Errorf("trace = %q, want %q", gotTrace, wantTrace)
			}
			if got != tc.wantOut {
				t.Errorf("outcome = %+v, want %+v", got, tc.wantOut)
			}
		})
	}
}

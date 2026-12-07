package tsgo_test

import (
	"reflect"
	"strings"
	"testing"

	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestTimersFIFOAndCancellation(t *testing.T) {
	tsgo.ResetTimers()
	tsgo.ResetMicrotasks()
	defer func() { tsgo.ResetTimers(); tsgo.ResetMicrotasks() }()

	var order []int
	first := tsgo.SetTimeout(tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		order = append(order, 1)
		return tsgo.Undefined
	}), tsgo.Number(10))
	second := tsgo.SetTimeout(tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		order = append(order, 2)
		return tsgo.Undefined
	}), tsgo.Number(1))
	interval := tsgo.SetInterval(tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		order = append(order, 3)
		return tsgo.Undefined
	}), tsgo.Number(5))

	tsgo.CancelTimer(first)
	if got := tsgo.PendingTimers(); got != 2 {
		t.Fatalf("pending timers = %d, want 2", got)
	}
	for i := range 2 {
		if !tsgo.RunTimerTask() {
			t.Fatalf("timer %d missing", i)
		}
	}
	if want := []int{2, 3}; !reflect.DeepEqual(order, want) {
		t.Fatalf("timer order = %v, want %v", order, want)
	}
	tsgo.CancelTimer(interval)
	if got := tsgo.PendingTimers(); got != 0 {
		t.Fatalf("pending timers after cancel = %d", got)
	}
	if tsgo.RunTimerTask() {
		t.Fatal("cancelled interval remained runnable")
	}
	_ = second
}

func TestCancellationTokenOrdering(t *testing.T) {
	tsgo.ResetMicrotasks()
	defer tsgo.ResetMicrotasks()
	token := tsgo.NewCancellationToken()
	if tsgo.TokenCancelled(token) {
		t.Fatal("new token is cancelled")
	}
	var resumed []int
	tsgo.AwaitCancelled(token, func(reason tsgo.Value) tsgo.Value {
		resumed = append(resumed, 1)
		return tsgo.Undefined
	})
	tsgo.AwaitCancelled(token, func(reason tsgo.Value) tsgo.Value {
		resumed = append(resumed, 2)
		return tsgo.Undefined
	})
	tsgo.CancelToken(token, tsgo.String("stop"))
	if !tsgo.TokenCancelled(token) {
		t.Fatal("token was not cancelled")
	}
	if len(resumed) != 0 {
		t.Fatalf("resumed before microtask drain: %v", resumed)
	}
	tsgo.RunMicrotasks()
	if want := []int{1, 2}; !reflect.DeepEqual(resumed, want) {
		t.Fatalf("resume order = %v, want %v", resumed, want)
	}
	if got := tsgo.Get(token, tsgo.String("reason")).GoString(); got != "stop" {
		t.Fatalf("reason = %q", got)
	}
}

func TestRegExpAndDateConformanceHelpers(t *testing.T) {
	if !tsgo.Truthy(tsgo.RegExpMatch(`^f(o|e)o$`, "i", "FOO")) {
		t.Fatal("case-insensitive alternation failed")
	}
	if tsgo.Truthy(tsgo.RegExpMatch(`\d+`, "", "abc")) {
		t.Fatal("unexpected digit match")
	}
	caught := false
	tsgo.TryCatch(func() { tsgo.RegExpFlags("g") }, func(v tsgo.Value) {
		caught = true
		if name := tsgo.Get(v, tsgo.String("name")).GoString(); name != "SyntaxError" {
			t.Fatalf("error name = %q", name)
		}
	})
	if !caught {
		t.Fatal("unsupported regexp flag did not fail closed")
	}
	parsed := tsgo.DateUTC("2020-01-02T03:04:05.000Z").ToNumber()
	if parsed != 1577934245000 {
		t.Fatalf("DateUTC = %v", parsed)
	}
	formatted := tsgo.DateFromMillis(parsed)
	if got := tsgo.Get(formatted, tsgo.String("iso")).GoString(); got != "2020-01-02T03:04:05.000Z" {
		t.Fatalf("ISO = %q", got)
	}
	if got := tsgo.Get(formatted, tsgo.String("month")).ToNumber(); got != 0 {
		t.Fatalf("month = %v", got)
	}
}

func TestDateNowUsesHostClock(t *testing.T) {
	previous := tsgo.NowMillis
	defer tsgo.SetNowMillis(previous)
	tsgo.SetNowMillis(func() float64 { return 1577934245000 })
	if got := callHelper(t, tsgo.Date, "now").ToNumber(); got != 1577934245000 {
		t.Fatalf("Date.now = %v", got)
	}
}

func TestEnumerableKeysAndUTF16Boundaries(t *testing.T) {
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("b"), tsgo.Number(1))
	tsgo.Set(obj, tsgo.String("2"), tsgo.Number(2))
	tsgo.Set(obj, tsgo.String("a"), tsgo.Number(3))
	keys := tsgo.EnumerableKeys(obj).Array()
	var got []string
	for i := range keys.Len() {
		got = append(got, keys.Get(i).GoString())
	}
	if want := []string{"2", "b", "a"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	text := tsgo.StringFromUTF16([]uint16{0xd83d, 0xde00, 'a'})
	if got := tsgo.UTF16Length(text).ToNumber(); got != 3 {
		t.Fatalf("UTF16Length = %v", got)
	}
	if got := tsgo.UTF16At(text, 0).UTF16(); !reflect.DeepEqual(got, []uint16{0xd83d}) {
		t.Fatalf("UTF16At = %v", got)
	}
	if got := tsgo.UTF16CodeUnitAt(text, 2).ToNumber(); got != 'a' {
		t.Fatalf("UTF16CodeUnitAt = %v", got)
	}
	if units, utf8 := tsgo.UTF16Ensemble(text); !reflect.DeepEqual(units, []uint16{0xd83d, 0xde00, 'a'}) || utf8 != "😀a" {
		t.Fatalf("ensemble = %v, %q", units, utf8)
	}
}

func callHelper(t *testing.T, ns tsgo.Value, name string, args ...tsgo.Value) tsgo.Value {
	t.Helper()
	helper := tsgo.Get(ns, tsgo.String(name))
	if helper.Kind() != tsgo.KindFunction {
		t.Fatalf("%s.%s is not callable", ns.GoString(), name)
	}
	return tsgo.Call(helper, args...)
}

func TestCompilerVisibleTimerNamespace(t *testing.T) {
	tsgo.ResetTimers()
	tsgo.ResetMicrotasks()
	defer func() { tsgo.ResetTimers(); tsgo.ResetMicrotasks() }()
	callHelper(t, tsgo.Timers, "reset")
	var order []int
	handle := callHelper(t, tsgo.Timers, "setTimeout",
		tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
			order = append(order, int(tsgo.Arg(args, 0).ToNumber()))
			return tsgo.Undefined
		}), tsgo.Number(0), tsgo.Number(7))
	if pending := callHelper(t, tsgo.Timers, "pending").ToNumber(); pending != 1 {
		t.Fatalf("pending = %v, want 1", pending)
	}
	callHelper(t, tsgo.Timers, "clearTimeout", handle)
	if pending := callHelper(t, tsgo.Timers, "pending").ToNumber(); pending != 0 {
		t.Fatalf("pending after cancel = %v, want 0", pending)
	}
	callHelper(t, tsgo.Timers, "setTimeout",
		tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
			order = append(order, 9)
			return tsgo.Undefined
		}), tsgo.Number(0))
	if ran := callHelper(t, tsgo.Timers, "drain", tsgo.Number(3)).ToNumber(); ran != 1 {
		t.Fatalf("drain ran %v turns, want 1", ran)
	}
	if !reflect.DeepEqual(order, []int{9}) {
		t.Fatalf("timer order = %v, want [9]", order)
	}
}

func TestCompilerVisibleConformanceNamespace(t *testing.T) {
	ns := tsgo.Conformance
	if !tsgo.Truthy(callHelper(t, ns, "match", tsgo.String("^a+$"), tsgo.String(""), tsgo.String("aaa"))) {
		t.Fatal("match failed")
	}
	if got := callHelper(t, ns, "utc", tsgo.String("2020-01-02T03:04:05.000Z")).ToNumber(); got != 1577934245000 {
		t.Fatalf("utc = %v", got)
	}
	date := callHelper(t, ns, "fromMillis", tsgo.Number(1577934245000))
	if got := tsgo.Get(date, tsgo.String("iso")).GoString(); got != "2020-01-02T03:04:05.000Z" {
		t.Fatalf("ISO = %q", got)
	}
	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("b"), tsgo.Number(1))
	tsgo.Set(obj, tsgo.String("2"), tsgo.Number(2))
	keys := callHelper(t, ns, "keys", obj).Array()
	if keys.Len() != 2 || keys.Get(0).GoString() != "2" || keys.Get(1).GoString() != "b" {
		t.Fatalf("keys = %v", keys)
	}
	text := callHelper(t, ns, "utf16FromUnits", tsgo.NewArray(tsgo.Number(0xd83d), tsgo.Number(0xde00)))
	if got := callHelper(t, ns, "utf16Length", text).ToNumber(); got != 2 {
		t.Fatalf("utf16Length = %v", got)
	}
	if got := callHelper(t, ns, "utf16CodeUnitAt", text, tsgo.Number(0)).ToNumber(); got != 0xd83d {
		t.Fatalf("utf16CodeUnitAt = %v", got)
	}
	if got := callHelper(t, ns, "utf16ToGo", text).GoString(); got != "😀" {
		t.Fatalf("utf16ToGo = %q", got)
	}
}

func TestCompilerVisibleCancellationNamespace(t *testing.T) {
	tsgo.ResetMicrotasks()
	defer tsgo.ResetMicrotasks()
	ns := tsgo.Cancellation
	token := callHelper(t, ns, "new")
	if tsgo.Truthy(callHelper(t, ns, "cancelled", token)) {
		t.Fatal("new token is cancelled")
	}
	var reason tsgo.Value
	callHelper(t, ns, "await", token, tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		reason = tsgo.Arg(args, 0)
		return tsgo.Undefined
	}))
	callHelper(t, ns, "cancel", token, tsgo.String("stop"))
	if !tsgo.Truthy(callHelper(t, ns, "cancelled", token)) {
		t.Fatal("token was not cancelled")
	}
	tsgo.RunMicrotasks()
	if reason.GoString() != "stop" {
		t.Fatalf("await reason = %q", reason.GoString())
	}
}

func TestSemanticHelpersMatchPinnedNodeOracle(t *testing.T) {
	script := `
const keys = Object.keys({ 2: "two", b: "bee", 1: "one" });
console.log(keys.join(","));
console.log("😀a".length);
console.log("😀a".charCodeAt(0));
console.log("😀a".charCodeAt(1));
const re = /^f(o|e)o$/i;
console.log(String(re.test("FOO")));
console.log(String(Date.parse("2020-01-02T03:04:05.000Z")));
const d = new Date(1577934245000);
console.log(d.toISOString());
`
	oracle := nodeoracle.RunScript(t, script)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstdout:\n%s\nstderr:\n%s", oracle.ExitCode, oracle.Stdout, oracle.Stderr)
	}
	keys := callHelper(t, tsgo.Conformance, "keys", func() tsgo.Value {
		o := tsgo.NewObject()
		tsgo.Set(o, tsgo.String("2"), tsgo.String("two"))
		tsgo.Set(o, tsgo.String("b"), tsgo.String("bee"))
		tsgo.Set(o, tsgo.String("1"), tsgo.String("one"))
		return o
	}())
	keyParts := make([]string, 0, keys.Array().Len())
	for i := 0; i < keys.Array().Len(); i++ {
		keyParts = append(keyParts, keys.Array().Get(i).GoString())
	}
	text := tsgo.String("😀a")
	date := callHelper(t, tsgo.Conformance, "fromMillis", tsgo.Number(1577934245000))
	got := strings.Join([]string{
		strings.Join(keyParts, ","),
		tsgo.Get(text, tsgo.String("length")).ToStringValue().GoString(),
		callHelper(t, tsgo.Conformance, "utf16CodeUnitAt", text, tsgo.Number(0)).ToStringValue().GoString(),
		callHelper(t, tsgo.Conformance, "utf16CodeUnitAt", text, tsgo.Number(1)).ToStringValue().GoString(),
		callHelper(t, tsgo.Conformance, "match", tsgo.String("^f(o|e)o$"), tsgo.String("i"), tsgo.String("FOO")).ToStringValue().GoString(),
		callHelper(t, tsgo.Conformance, "utc", tsgo.String("2020-01-02T03:04:05.000Z")).ToStringValue().GoString(),
		tsgo.Get(date, tsgo.String("iso")).GoString(),
	}, "\n") + "\n"
	if got != string(oracle.Stdout) {
		t.Fatalf("stdout mismatch\nnode:\n%s\nGo:\n%s", oracle.Stdout, got)
	}
}

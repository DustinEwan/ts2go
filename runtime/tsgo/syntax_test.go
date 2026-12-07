package tsgo_test

import (
	"strings"
	"testing"

	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestRegExpLiteralTestAndStringMatch(t *testing.T) {
	script := `
console.log(String(/^[0-9a-fA-F]{20,}$/.test("01234567890123456789")));
console.log(String(/^[0-9a-fA-F]{20,}$/.test("short")));
console.log(String(/pattern/im.test("PATTERN")));
console.log(String(/pattern/g.test("pattern")));
console.log(String("hello 123".match(/\d+/)[0]));
`
	oracle := nodeoracle.RunScript(t, script)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstderr:\n%s", oracle.ExitCode, oracle.Stderr)
	}

	match := tsgo.CallMethod(tsgo.String("hello 123"), "match", tsgo.RegExpValue(`\d+`, ""))
	got := strings.Join([]string{
		tsgo.RegExpTest(tsgo.RegExpValue(`^[0-9a-fA-F]{20,}$`, ""), tsgo.String("01234567890123456789")).GoString(),
		tsgo.RegExpTest(tsgo.RegExpValue(`^[0-9a-fA-F]{20,}$`, ""), tsgo.String("short")).GoString(),
		tsgo.RegExpTest(tsgo.RegExpValue("pattern", "im"), tsgo.String("PATTERN")).GoString(),
		tsgo.RegExpTest(tsgo.RegExpValue("pattern", "g"), tsgo.String("pattern")).GoString(),
		tsgo.Get(match, tsgo.String("0")).GoString(),
	}, "\n") + "\n"
	if got != string(oracle.Stdout) {
		t.Fatalf("differential mismatch\nnode: %q\nGo:   %q", oracle.Stdout, got)
	}
}

func TestNullishAndOptionalRuntimeShortCircuit(t *testing.T) {
	script := `
let calls = 0;
function right() { calls += 1; return "right"; }
console.log(String(0 ?? right()));
console.log(String(null ?? right()));
console.log(String(undefined ?? right()));
console.log(String(calls));
const obj = { a: 5, fn: function(x) { return x + 1; } };
console.log(String(obj?.a));
console.log(String(obj?.["a"]));
console.log(String(null?.a));
console.log(String(null?.["a"]));
console.log(String(null?.fn(2)));
console.log(String(obj?.fn(2)));
`
	oracle := nodeoracle.RunScript(t, script)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstderr:\n%s", oracle.ExitCode, oracle.Stderr)
	}

	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("a"), tsgo.Number(5))
	tsgo.Set(obj, tsgo.String("fn"), tsgo.Native(func(args ...tsgo.Value) tsgo.Value {
		return tsgo.Number(tsgo.Arg(args, 0).ToNumber() + 1)
	}))
	rightCalls := 0
	right := func() tsgo.Value { rightCalls++; return tsgo.String("right") }
	lines := []string{
		tsgo.NullishCoalesce(func() tsgo.Value { return tsgo.Number(0) }, right).GoString(),
		tsgo.NullishCoalesce(func() tsgo.Value { return tsgo.Null }, right).GoString(),
		tsgo.NullishCoalesce(func() tsgo.Value { return tsgo.Undefined }, right).GoString(),
		tsgo.Number(float64(rightCalls)).GoString(),
		tsgo.OptionalGet(obj, tsgo.String("a")).GoString(),
		tsgo.OptionalGet(obj, tsgo.String("a")).GoString(),
		tsgo.OptionalGet(tsgo.Null, tsgo.String("a")).ToStringValue().GoString(),
		tsgo.OptionalGet(tsgo.Null, tsgo.String("a")).ToStringValue().GoString(),
		tsgo.OptionalCall(tsgo.Null, tsgo.Number(2)).ToStringValue().GoString(),
		tsgo.OptionalCall(tsgo.Get(obj, tsgo.String("fn")), tsgo.Number(2)).GoString(),
	}
	got := strings.Join(lines, "\n") + "\n"
	if got != string(oracle.Stdout) {
		t.Fatalf("differential mismatch\nnode: %q\nGo:   %q", oracle.Stdout, got)
	}
}

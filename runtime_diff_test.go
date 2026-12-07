package ts2go_test

import (
	"strings"
	"testing"

	nodeoracle "github.com/DustinEwan/ts2go/internal/testutil/node"
	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

func TestRuntimePrimitiveDifferentialAgainstNode(t *testing.T) {
	script := `
const values = [
  String(1 + "2"),
  String(0 == false),
  String(Number("0x10")),
  String(Number(null)),
  String(-7 % 3),
  String(-1 >>> 1),
  JSON.stringify({ 2: "b", 1: "a", z: undefined }),
  String(typeof undefined),
  String(Math.max(1, 5, 2)),
  String(Math.abs(-3))
];
process.stdout.write(values.join("\n") + "\n");
`
	oracle := nodeoracle.RunScript(t, script)
	if oracle.ExitCode != 0 {
		t.Fatalf("Node oracle exited %d\nstdout:\n%s\nstderr:\n%s", oracle.ExitCode, oracle.Stdout, oracle.Stderr)
	}
	out := oracle.Stdout

	obj := tsgo.NewObject()
	tsgo.Set(obj, tsgo.String("2"), tsgo.String("b"))
	tsgo.Set(obj, tsgo.String("1"), tsgo.String("a"))
	tsgo.Set(obj, tsgo.String("z"), tsgo.Undefined)

	jsString := func(v tsgo.Value) string { return v.ToStringValue().GoString() }
	got := strings.Join([]string{
		jsString(tsgo.Add(tsgo.Number(1), tsgo.String("2"))),
		jsString(tsgo.Bool(tsgo.LooseEqual(tsgo.Number(0), tsgo.Bool(false)))),
		jsString(tsgo.Number(tsgo.String("0x10").ToNumber())),
		jsString(tsgo.Number(tsgo.Null.ToNumber())),
		jsString(tsgo.Modulo(tsgo.UnaryMinus(tsgo.Number(7)), tsgo.Number(3))),
		jsString(tsgo.UnsignedRightShift(tsgo.UnaryMinus(tsgo.Number(1)), tsgo.Number(1))),
		jsString(tsgo.JSONStringify(obj)),
		jsString(tsgo.TypeOf(tsgo.Undefined)),
		jsString(tsgo.MathMax(tsgo.Number(1), tsgo.Number(5), tsgo.Number(2))),
		jsString(tsgo.MathAbs(tsgo.UnaryMinus(tsgo.Number(3)))),
	}, "\n") + "\n"

	if strings.TrimSpace(string(out)) != strings.TrimSpace(got) {
		t.Fatalf("runtime differential mismatch\nnode:\n%s\ngo:\n%s", out, got)
	}
}

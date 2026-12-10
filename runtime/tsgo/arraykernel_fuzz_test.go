package tsgo_test

import (
	"math"
	"testing"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// FuzzArrayKernelDifferential fuzzes the static array kernels against dynamic
// tsgo.CallMethod dispatch (through arrayMethod) over arbitrary indices and
// from-index arguments. Agreement with the dynamic ABI is what makes the P4
// lowering semantics-preserving: holes-as-undefined, SameValueZero for
// includes, strict equality for indexOf, and negative-index wrap for at must
// all match the dynamic path for every input the fuzzer can produce.
//
// The receivers are a fixed adversarial set (empty, dense numeric, negative,
// holes via new Array(n), NaN for SameValueZero, mixed types, repeats); the
// fuzzer varies the index / from-index / needle-identity arguments, which is
// where the interesting boundary behavior lives.
func FuzzArrayKernelDifferential(f *testing.F) {
	f.Add(0, 0, 0)
	f.Add(-1, -1, 1)
	f.Add(5, 2, 2)
	f.Add(math.MaxInt32, -math.MaxInt32, 3)
	f.Fuzz(func(t *testing.T, idx int, from int, needleSel int) {
		receivers := []tsgo.Value{
			tsgo.NewArray(),
			tsgo.NewArray(tsgo.Number(1), tsgo.Number(2), tsgo.Number(3)),
			tsgo.NewArray(tsgo.Number(-1), tsgo.Number(0), tsgo.Number(1)),
			tsgo.NewArrayFromLength(tsgo.Number(4)), // holes
			tsgo.NewArray(tsgo.Number(math.NaN()), tsgo.Number(1), tsgo.Number(math.NaN())),
			tsgo.NewArray(tsgo.String("a"), tsgo.Number(1), tsgo.Undefined),
		}
		// needleSel picks a needle that exercises strict-vs-SameValueZero.
		var needle tsgo.Value
		switch needleSel % 4 {
		case 0:
			needle = tsgo.Number(1)
		case 1:
			needle = tsgo.Number(math.NaN())
		case 2:
			needle = tsgo.Undefined
		default:
			needle = tsgo.String("a")
		}
		n := tsgo.Number(float64(idx))
		fr := tsgo.Number(float64(from))
		for _, recv := range receivers {
			check := func(name string, kernel, dynamic tsgo.Value) {
				t.Helper()
				if kernel.GoString() != dynamic.GoString() {
					t.Fatalf("%s on %s (idx=%d from=%d): kernel=%s dynamic=%s",
						name, recv.GoString(), idx, from, kernel.GoString(), dynamic.GoString())
				}
			}
			check("at", tsgo.ArrayAt(recv, n), tsgo.CallMethod(recv, "at", n))
			check("slice", tsgo.ArraySlice(recv, n, fr), tsgo.CallMethod(recv, "slice", n, fr))
			check("indexOf", tsgo.ArrayIndexOf(recv, needle, fr), tsgo.CallMethod(recv, "indexOf", needle, fr))
			check("lastIndexOf", tsgo.ArrayLastIndexOf(recv, needle, fr), tsgo.CallMethod(recv, "lastIndexOf", needle, fr))
			check("includes", tsgo.ArrayIncludes(recv, needle, fr), tsgo.CallMethod(recv, "includes", needle, fr))
		}
	})
}

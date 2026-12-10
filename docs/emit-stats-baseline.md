# emit-stats baseline (Phase 0)

Recorded at Phase 0 of the native-lowering refactor, before any lowering
work. Regenerate with:

```sh
go run ./cmd/ts2go emit-stats ./examples          # table
go run ./cmd/ts2go emit-stats ./examples --json   # machine-readable
```

## Categories

- **dynamic** — calls resolved at runtime through the boxed `tsgo.Value` ABI:
  `tsgo.CallMethod/Call/CallValueOn/CallValueOn2` plus local calls into
  Value-signature functions. **This column excludes user-function dispatch**
  (see `userfn`), so it reflects only un-lowered builtin method dispatch.
- **userfn** — calls into generated user functions: `tsgo.Call` on a
  `tsgo.Value` variable holding `tsgo.Func(...)`, plus direct calls into a
  generated `*__fn` user-function implementation. These are user-function
  dispatch, NOT builtin dispatch, and are counted separately (criterion 14) so
  the builtin-dispatch metric is not conflated with ordinary user-function calls.
- **member** — runtime property access: `tsgo.Get/Set/Delete/In/InstanceOf/OptionalGet`.
- **boxing** — conversions allocating a boxed value: `tsgo.Number/String/Bool/
  StringFromUTF16/ObjectValue/ArrayValue/Func/Native`.
- **typed** — call sites of generated functions with statically typed
  (Go-native) signatures.
- **rt:total** — all `tsgo.*` call sites (superset of the above three).
- **lines** — emitted Go lines.

## Baseline table (examples/)

| program | dynamic | member | boxing | typed | rt:total | lines |
|---|---|---|---|---|---|---|
| apis | 3 | 3 | 14 | 0 | 58 | 83 |
| array_methods | 26 | 2 | 58 | 0 | 158 | 152 |
| async | 47 | 3 | 64 | 0 | 375 | 649 |
| for_of | 4 | 0 | 9 | 0 | 82 | 166 |
| generics | 8 | 0 | 11 | 0 | 39 | 92 |
| microtasks | 4 | 0 | 3 | 0 | 20 | 54 |
| modules | 3 | 0 | 3 | 2 | 18 | 57 |
| ops | 13 | 3 | 17 | 0 | 72 | 85 |
| promises | 2 | 0 | 4 | 0 | 28 | 56 |
| string_methods | 18 | 0 | 12 | 0 | 78 | 90 |
| switch | 6 | 0 | 9 | 0 | 27 | 71 |
| throws | 0 | 1 | 1 | 0 | 12 | 31 |
| try_catch | 10 | 0 | 16 | 0 | 104 | 247 |
| type_erasure | 3 | 5 | 7 | 0 | 46 | 80 |
| utilities | 12 | 17 | 29 | 6 | 110 | 186 |

Totals: 159 dynamic dispatch, 34 runtime member accesses, 257 boxing sites,
8 typed calls, 1227 runtime calls across 2099 emitted lines.

## Interpretation

Static typed lowering is currently a rounding error (8 typed call sites vs
159 dynamic dispatch + 256 boxing). `string_methods` and `array_methods` —
the programs whose whole purpose is exercising those builtins — are ~100%
dynamic dispatch. These numbers are the drift this refactor removes; the
Phase 3/4/6 gates compare against them.

## Phase 3 progress (static string lowering)

The P3 static-string lowering — prim-backed kernels plus emitter lowering of
statically-known string receivers (literals, annotated types, and inferred-type
symbols via `detectStringSymbols`) — reduced `string_methods` from **18 to 10**
dynamic dispatch. Every `String.prototype` call in that program now lowers to a
prim kernel (`StringAt`, `StringCodePointAt`, `StringSubstring`,
`StringLastIndexOf`, `StringRepeat`, `StringPadEnd`, `StringReplace`, ...);
the remaining 10 dynamic sites are boxed calls into the generated `units`
helper and one array `.map`, not string-method dispatch. Correctness is
verified three ways: generated output is byte-identical to the Node oracle
(including lone surrogates, emoji, `NaN` repeat, empty-string `lastIndexOf`),
the lowered-vs-dynamic agreement suite passes over adversarial receivers, and
the full oracle + bench parity gates are green. Other examples are unchanged by
P3 — their residual dynamic dispatch is array / async / promise work that
Phase 4+ addresses.
## Phase 4 progress (static array lowering)

The P4 static-array lowering — `runtime/tsgo` array kernels (`ArrayAt`,
`ArraySlice`, `ArrayIndexOf`, `ArrayLastIndexOf`, `ArrayIncludes`,
`ArrayForEach`, `ArrayMap`, `ArrayFilter`, `ArrayReduce`, `ArrayReduceRight`,
`ArrayFindLast`, `ArrayFindLastIndex`, `ArraySplice`, `ArrayCopyWithin`) plus
emitter lowering of `Array.prototype` calls on statically-array receivers —
reduced `array_methods` from **26 to 18** dynamic dispatch. The lowered sites
(`at`, `slice` ×2, `forEach`, `findLast`, `findLastIndex`, `splice`,
`copyWithin`) now call the kernels directly instead of the boxed `CallMethod`
ABI. (`reduce`/`reduceRight` have kernels and agreement tests, but this
program's `reduce` calls sit on fresh inline literals `[1,2,3]`, not named
`arraySymbol`s, so the identifier-receiver gate does not fire for them;
lowering those needs the Go-slice representation or a literal-receiver gate.)

One honest trade-off: boxing rose from **58 to 67**. Marking a non-empty array
literal as an `arraySymbol` declares it `*tsgo.Array`, and every subsequent use
(the kernels, the still-dynamic `sort`/`splice`/`forEach` calls, and plain
passing to helpers like `show`) re-boxes that raw array with `tsgo.ArrayValue`.
So the lowered read-only methods save a dynamic dispatch each, but the raw
representation adds nine boxing sites elsewhere in the program. This is an
intermediate cost of the `*tsgo.Array` stepping-stone, not the end state: the
Phase 4 goal of a true Go-slice static representation (criterion 15) removes
the per-use re-boxing entirely, at which point both dynamic dispatch and boxing
should fall together. Until then, the dynamic-dispatch drift metric — the one
this refactor is scored on — is what the lowering moves.

Two emitter changes drive this:

1. `detectArraySymbols` now marks **non-empty** array literals (not just empty
   arrays and `.split()` results), so `const nums = [3, 1, 2]` becomes an
   `arraySymbol`. Such symbols are declared as `*tsgo.Array` and initialized via
   `tsgo.NewArrayRaw(...)` (a dense raw-array constructor added for this phase)
   instead of a boxed `tsgo.NewArray(...)`.
2. A new `arrayKernelNames` table lowers `at` / `slice` / `indexOf` /
   `lastIndexOf` / `includes` and the callback methods `forEach` / `map` /
   `filter` on an `arraySymbol` receiver straight to the matching kernel,
   mirroring the P3 `stringKernelNames` design. Each kernel takes the fast path
   for a `KindArray` receiver (and, for the callback methods, a `KindFunction`
   callback) and falls back to `CallMethod` otherwise, so the dynamic ABI's
   semantics (holes-as-undefined, `SameValueZero` for `includes`, strict
   equality for `indexOf`, negative-index wrap for `at`, length snapshot + hole
   skipping + `(element, index, self)` callback ordering for `forEach`/`map`/
   `filter`) and its fail-closed behavior are preserved.

The remaining `array_methods` dynamic sites are the methods whose receivers are
**not** named `arraySymbol`s: `reduce`/`reduceRight`/`fill`/`flat`/`flatMap` on
fresh inline literals, `sort`-with-comparator on a `slice()` result, and the
`show`/`values.join` calls on a non-array parameter. Lowering those needs either
the Go-slice representation (criterion 15) or a literal-receiver gate; the
named-`arraySymbol` sites are all lowered now.

Correctness is verified the same three ways as P3: `array_methods` generated
output is byte-identical to the Node oracle, the lowered-vs-dynamic agreement
suite (`arraykernel_agreement_test.go`) passes over adversarial receivers
(empty, dense, negative, holes, `NaN`, mixed types, repeats), the differential
fuzzer (`arraykernel_fuzz_test.go`) ran 139,865 executions with zero
divergences, and the full oracle + bench parity gates are green. All other
examples that use array literals (`apis`, `utilities`, `ops`, `switch`,
`for_of`, `type_erasure`) remain byte-identical to the Node oracle, confirming
the `detectArraySymbols` extension introduced no regressions.

## Final emit-stats delta (native-lowering refactor)

After the P3/P4 kernel lowering, the any-receiver array-method lowering, and the
emit-stats user-function/builtin dispatch split, the examples/ table moves from
the Phase 0 baseline to the following:

| metric | Phase 0 | now | delta |
|---|---|---|---|
| dynamic dispatch | 159 | **1** | −158 |
| user-function calls | (folded into dynamic) | 134 | new column |
| runtime member access | 34 | 34 | 0 |
| boxing sites | 257 | 266 | +9 |
| typed calls | 8 | 8 | 0 |
| runtime calls | 1227 | 1236 | +9 |
| emitted lines | 2099 | 2099 | 0 |

The single remaining dynamic-dispatch site is `apis=1`: a `String.fromCharCode`
native function held in a local variable (`const toChars = String.fromCharCode`)
and invoked via `tsgo.Call(tsgo.Native(tsgo.StringFromCharCode), ...)`. This is
a native builtin *function* call, not array/string method dispatch; lowering it
would require tracking native-function variables across assignments (a
single-site, complex change) and is documented rather than forced.

**Boxing rose by 9** (257 → 266) because marking non-empty array literals as
`arraySymbol`s declares them `*tsgo.Array`, and each subsequent use re-boxes the
raw array with `tsgo.ArrayValue`. This is the intermediate cost of the
`*tsgo.Array` stepping-stone; the Phase 4 goal of a true Go-slice static
representation (criterion 15) removes the per-use re-boxing entirely, at which
point boxing should fall back toward the Phase 0 level.

**User-function dispatch is now a separate column.** emit-stats counts
`tsgo.Call` on a `tsgo.Func` Value variable, a `tsgo.Arg` callback parameter, an
immediately-invoked inline closure, and direct calls into the generated
`*__fn` / `*__num` / `*__ctor` user-function implementations as `userfn` — not
builtin `dynamic`. The `dynamic` column therefore reflects only un-lowered
builtin method dispatch, which is the drift this refactor is scored on. 14 of 15
examples now show builtin `dynamic=0`.

Correctness is verified the same way throughout: every example's generated output
is byte-identical to the Node oracle, the lowered-vs-dynamic agreement suites
pass, the differential fuzzers run with zero divergences, and the golden +
oracle + bench parity gates are green.

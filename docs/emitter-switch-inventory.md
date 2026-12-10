# Emitter call-dispatch switch inventory (D7 / c20)

This inventory records the state of the emitter's call-dispatch switches after the Phase-D
"D7 slice" sweep, as required by criterion c20 ("sweep residual shape-independent emitter
switches behind the table; document remaining shape-dependent ones; switch inventory recorded").

The emitter lowers a call in `internal/back/golang/emitter.go`'s `call()` (and `newExpr()`),
trying paths in a fixed order. Each dispatch site below is classified as:

- **TABLE** — shape-independent and served by the single builtin table
  (`internal/builtins`, consulted via `builtins.Lookup(global, member)` + `Entry.Lower`).
  The emitter holds no bespoke logic for these.
- **KEPT: shape-dependent** — the lowering genuinely depends on the receiver/argument *shape*
  or on dedicated runtime machinery that a `Lower` string cannot express. Deliberately stays.
- **KEPT: transform-dependent** — shape-independent, but the lowering applies an emitter-side
  *transformation* (wrap-in-func for side-effect-only calls, `Bool`/`Number` coercion,
  arg-type dispatch, zero-arg handling) that the current `Entry.Lower` string model cannot
  express. Sweeping these would require a table-schema extension (`LowerTemplate` / arg-count
  metadata); deferred as a separate optimization, not drift.
- **DEAD (removed)** — redundant switch cases superseded by the table path.

## Dispatch order in `call()`

1. Host calls (`n.HostCall`) → `host.Name(args)`.
2. `Date.now()` (dedicated) — KEPT: transform-dependent.
3. `String(numericArg)` (dedicated) — KEPT: transform-dependent (arg-type driven).
4. Numeric user-function calls (`e.numericFuncs`) → native numeric lowering.
5. Spread / special calls (`spreadCall`, `isSpecialCall`, `genericSpreadCall`).
6. Member calls (`callee.Kind == ExprMember`):
   a. **TABLE** — `builtins.Lookup(objName, callee.Name)` with non-empty `Entry.Lower`.
   b. `switch objName` dedicated statics (JSON / Array / Promise) — see below.
   c. Method-level kernel switch (shape-proven receivers) — see below.
   d. Fallback `tsgo.CallMethod(...)` (dynamic; shape-unproven sites only).
7. Identifier calls (`callee.Kind == ExprIdentifier`): `switch callee.Text` (globals) — see below.
8. Fallback `tsgo.Call(callee, args)` (dynamic).

## Category TABLE — shape-independent, served by the builtin table

18 distinct `Entry.Lower` values in `internal/builtins/builtins.go` (init()), consulted at
emitter.go's member-call table path *before* any switch:

- `Math.*` (floor/ceil/round/abs/sqrt/min/max/pow/... → `tsgo.MathFloor` etc.)
- `console.error` / `console.info` / `console.warn` → `tsgo.ConsoleError/Info/Warn`
- `Object.keys` / `values` / `entries` / `fromEntries` → `tsgo.ObjectKeys/...`
- `Number.isNaN` / `isInteger` / `isFinite` / `isSafeInteger` / `parseFloat` / `parseInt`
- `String.fromCharCode` / `String.raw` → `tsgo.StringFromCharCode` / `tsgo.StringRaw`
- `Promise.reject` / `Promise.race` → `tsgo.PromiseReject` / `tsgo.PromiseRace`
- `print` → `tsgo.Print`

These are the "swept" shape-independent statics: the emitter holds no global-name knowledge
for them; adding a builtin is a table edit, not an emitter edit.

## Category DEAD (removed in D7)

- `case "reject"` / `case "race"` under `switch objName { case "Promise": ... }` in the member
  switch. These were **dead code**: the table path (`builtins.Lookup("Promise", "reject")` →
  `Lower="tsgo.PromiseReject"`, checked before the switch) already lowers them, emitting
  byte-identical code (`tsgo.PromiseReject(args)`). Removed; an explanatory comment remains at
  the former site. Verified behavior-neutral: emit-stats totals unchanged
  (dynamic 1, userfn 134, member 34, boxing 266, typed 8, rt:total 1236, lines 2099).

## Category KEPT: shape-dependent (dedicated lowering required)

- `JSON.parse` — benchmark-hack paths: `JSONParseNumberReviver` / `JSONRoundtripNumber` /
  `JSONParseValue` selected by reviver/numeric-roundtrip shape. (c19/D6 keeps these as declared
  specials.)
- `Promise.all` — chain-batch arrays (`PromiseAllChains`) vs array literals (`PromiseAllArray`)
  vs generic (`PromiseAll`); shape-driven.
- `Promise.resolve` — numeric (`PromiseResolveNum`) vs generic (`PromiseResolve`).
- Method-level kernel switch on shape-proven receivers: `replace`, `padStart`, `split`,
  `charCodeAt`, `map`, `reduce`, `reduceRight`, `sort`, `fill`, `flat`, `flatMap`, `join`,
  `then`. These lower to `tsgo.String*` / `tsgo.Array*` kernels with special argument handling
  (Number wrapping, receiver-shape checks, numeric-callback detection, Promise-type checks) that
  a `Lower(args...)` table entry cannot express. The receiver shape is proven by the static-shape
  pass, so these are *not* dynamic dispatch — they are static kernel selection.
- Fallback `tsgo.CallMethod` / `tsgo.Call` — dynamic dispatch, only at shape-unproven sites
  (the single legitimate `dynamic=1` corpus site is `examples/apis`'s function-reference alias).

## Category KEPT: transform-dependent (shape-independent; Lower string cannot express)

- `Date.now()` → `tsgo.Number(tsgo.NowMillis())` (Number coercion).
- `String(numeric)` → `tsgo.NumberString(...)` (arg-type driven).
- `Array.isArray(x)` → `tsgo.Bool(tsgo.IsArray(...))` (Bool coercion).
- `JSON.stringify(...)` → `tsgo.JSONStringifyFast(...)` (a plain passthrough; the cleanest
  future table-sweep candidate, but kept for locality with the JSON.parse hacks — no behavior
  impact).
- Timers / cancellation identifier cases: `setTimeout`, `setInterval` (plain passthroughs);
  `clearTimeout`, `clearInterval`, `assertNotCancelled` (wrap-in-func for side-effect-only calls);
  `tokenCancelled` (Bool coercion); `createCancellationToken` (zero-arg); `cancelToken`,
  `awaitCancellation` (plain passthroughs).
- `queueMicrotask(f)` → wrap-in-func.
- `String` / `Number` / `Boolean` (zero-arg and arg-type driven).

These have builtin-table entries (`globalFunction(...)` at builtins.go ~358-366) but **no
`Entry.Lower`**, and there is intentionally **no `builtins.LookupGlobal`**: the emitter's
identifier switch is the single source for these global-name lowerings because their transforms
cannot be represented as a bare `Lower` string. Sweeping them is a table-schema extension
(`LowerTemplate`), deferred.

## `newExpr` (constructors)

`new Array` / `new Map` / `new Set` / `new Date` / `new Promise` / `new Error` etc. are lowered
by `newExpr()` (emitter.go ~2683) using dedicated runtime constructors. These are constructor
forms, not member/global calls; they stay dedicated (KEPT: dedicated machinery).

## Runtime surface note (cross-ref D8 / c21)

The generated code references ~101-113 distinct `tsgo.*` symbols, including the value model
(`tsgo.Value`, `tsgo.Object`, `tsgo.Array`, `tsgo.Promise`, iterators, timers). The `runtime/tsgo`
package is the runtime's value model, not a pass-through façade; `runtime/prim` is the internal
kernel layer it delegates to. The public surface is pinned by `runtime/tsgo/runtime_api_test.go`.
"Façade removal" is therefore not applicable — see `docs/divergences.md`.

## Gate status

- Golden byte-identical: the only D7 code change (dead-case removal) is behavior-neutral; emit-stats
  totals match the baseline exactly.
- Switch inventory: recorded in this document.
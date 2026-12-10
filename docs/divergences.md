# Known divergences and roadmap

The compiler is fail-closed for its supported synchronous and async subset. The following items are deliberately outside the current conformance claim:

- Async execution uses CPS closures over a deterministic FIFO microtask queue:
  async declarations, arrows, methods, `await`, top-level `await`,
  `try`/`catch`/`finally` across awaits, `for await...of`, and structural
  thenable assimilation are supported. Timers, generators, async generators,
  and cancellation remain unsupported and produce `TSG4001`.
- The `ProfileStatic` lowering profile (exercised only by the dual-run harness;
  production remains `ProfileLegacy`) compiles `async` functions to OS goroutines
  behind a boxed `tsgo.Value` promise boundary, removing the CPS
  continuation-frame boxing. Consequence: the exact interleaving of *concurrent*
  async work is not pinned. Sequential and awaited code produce the same logical
  order as Node, but code that is racy by spec — fire-and-forget calls,
  `queueMicrotask` reactions, and reactions to already-resolved promises — may
  print in a different but valid order. The dual-run harness compares the
  `async` example's `ProfileStatic` output by partial order (same multiset of
  stdout lines, same relative order of the sequential subset) rather than
  byte-exactness; `ProfileLegacy` remains the deterministic Node-exact
  reference. Termination is bounded: if no async body can make progress the
  runtime reports a stall and exits non-zero rather than hanging.
- Iteration supports arrays, strings (UTF-16 code units), and duck-typed
  objects with callable `next()`/`return()`. `Symbol.iterator` reflection,
  full async iterators, and arbitrary iterables are not exposed.
- Instance methods are restricted to the shared `jsapi` catalog also used by
  the runtime parity tests. Unknown namespace members and methods produce
  `TSG3002` instead of silently emitting dynamic Go.
- DOM, browser globals, arbitrary npm packages, and native modules.
- `eval`, `new Function`, dynamic `import`, `require` in project sources
  (top-level literal `require()` specifiers inside resolved CommonJS packages
  are rewritten into static imports), and `with`.
- `Proxy`, `Reflect`, property descriptors, getters/setters, prototype mutation.
- Full `RegExp`, `Date`, `Intl`, `Symbol`, `WeakRef`, and finalizers.
- Class inheritance, mixins, decorators, and JSX.
- Full TypeScript type-driven runtime reflection. Conditional and mapped types
  are erased when their use is purely static.

Implemented roadmap items:

1. Deterministic `try`/`catch`/`finally` lowering and thrown-value fixtures.
2. Broader string/array methods with per-method Node-differential conformance.
3. Unified thenable assimilation, `Promise.all`/`race`/`catch`/`finally`, and
   unhandled-rejection fixes.
4. `for-of`/`for-await` over arrays, strings, and `next()` objects.
5. `//line file:line:column` directives plus JSON source maps via `--sourcemap`.
6. Cross-process content-addressed cache reuse with schema/version validation.
7. Conditional/mapped type erasure fixtures and structural thenable tests.
8. **P5/D6 — `runtime/tsgo/json.go` split toward `prim` (c19, done):** the
   UTF-16-aware JSON string escaper now lives in `prim.EscapeJSONString`
   (`runtime/prim/json.go`) and `tsgo.quoteJSONString` is a thin delegation to
   it; JSON number formatting already routes through `prim.FormatNumber` via
   `formatNumberJS`. The parser's scanning now routes through a shared
   `prim.JSONScanner` (`runtime/prim/jsonscan.go`, D6/c19): `jsonParser` embeds it,
   delegates string/number scanning to it, and throws the identical SyntaxError through an
   `OnSyntaxError` callback; the scanner is verified against the deleted inline one by
   differential tests (`runtime/prim/jsonscan_test.go`) and the Node oracle. The
   `JSONStringifyFast`, `JSONRoundtripNumber`, and `JSONParseNumberReviver` benchmark paths
   are kept as declared specials (deliberately not folded into kernels). The escaper
   delegation is verified byte-identical across adversarial
   UTF-16 input (lone surrogates, surrogate pairs, C0 controls, quotes) by a
   differential test, and the JSON-using examples (`apis`, `utilities`, `ops`,
   `generics`) remain byte-identical to the Node oracle. `url.go`/`date.go` still use
   their own WHATWG/`time`-based implementations (no example exercises them; the
   `net/url` delegation option was measured and rejected in D5 — see item 10).
9. **P6/D8 — runtime "façade removal" resolved as by-design (c21):** the roadmap item
   "remove the `runtime/tsgo` façade" is not applicable. `runtime/tsgo` is the runtime's value
   model (`tsgo.Value`, boxing primitives, iterators, timers, dispatch — ~101–113 distinct
   `tsgo.*` symbols referenced by generated code), not a pass-through façade; `runtime/prim` is
   the internal Value-free kernel layer `tsgo` delegates to. Generated code imports only
   `runtime/tsgo` (the single-runtime-import contract), which is already the intended end state;
   the public surface is pinned by `runtime/tsgo/runtime_api_test.go`. No code was removed and no
   `runtimeVersion` bump was made: Phase A–D left the production (ProfileLegacy) ABI unchanged
   (the ProfileStatic goroutine-async additions are internal to the dual-run harness), so the ABI
   identifier stays `"1"`. See `docs/contract.md` § Runtime layering.
10. **D5 (c18) — WHATWG URL adapter over `net/url`: measured, hand parser retained (c18):** a
    timeboxed experiment compared `runtime/tsgo/url.go`'s hand parser against a best-effort
    `net/url` adapter (RFC-3986 `url.Parse` + `ResolveReference` base resolution) over a 31-case
    Node (WHATWG) corpus spanning special schemes, default ports, IPv6, percent-encoding, IDN,
    path normalization, query/hash edges, userinfo, relative resolution, and invalid input.
    Exact-component parity (href, protocol, username, password, host, hostname, port, pathname,
    search, hash, origin): hand parser **19/31 (61.3%)**, net/url adapter **17/31 (54.8%)**.
    `net/url` is rejected as the foundation: it is RFC-3986, not WHATWG, and diverges
    fundamentally on percent-encoding normalization (`é`→`%C3%A9`, space→`%20`), IDN punycode
    (`例え.jp`→`xn--r8jz45g.jp`), `..`/`.` path-segment collapsing, special-scheme default-port
    elision (`:80`/`:443`), scheme/host case folding, and IPv6 hostname bracketing (`[::1]` vs
    `::1`). Closing those gaps would mean reimplementing the WHATWG URL parser on top of
    `net/url` — no gain over the existing hand parser, which already implements the WHATWG
    component model + relative resolution and wins on IPv6 bracketing. Measured divergences of
    the retained hand parser from WHATWG, documented rather than fixed: default ports are not
    elided (`http://example.com:80` keeps `:80`), percent-encoding is not normalized, IDN is not
    punycoded, scheme/host case is not folded, `..`/`.` segments are not collapsed, empty
    query/hash are preserved (`?`/`#` kept where WHATWG drops them), and `file:` URLs with an
    empty host are rejected (WHATWG accepts them). The measuring harness
    (`runtime/tsgo/url_parity_experiment_test.go`, gated on `TS2GO_URL_CORPUS`) is retained as
    experiment infrastructure, not a conformance test.
11. **D3 (c16) — Go-slice array representation: investigated and declined on measured evidence;
    the `*tsgo.Array` stepping-stone is retained as the ProfileStatic array representation
    (c16):** the P4 roadmap goal was "Go slices as the static representation" of arrays (removing
    the per-use re-boxing of raw `arraySymbol`s). A focused investigation found the mechanism
    unnecessary and counter-productive for JavaScript arrays:
    - **JS arrays are not Go slices.** `tsgo.Array` is `{length int; items []Value; sparse
      map[int]Value; props []property; chars []uint16}` (runtime/tsgo/object.go) — it models holes
      (`sparse`), non-index properties (`props`), length semantics, and the `split("")` char
      optimization. A bare `[]tsgo.Value` is dense, ordered, and fixed-length; representing
      holes/sparse/props would require a parallel structure — i.e. re-deriving `*Array`.
    - **Kernel coupling.** All 20+ array kernels (`ArrayAt`…`ArrayFindLastIndex`,
      runtime/tsgo/arraykernel.go) are built around `*Array` (`v.array.Get`/`.length`/sparse
      holes); a slice representation would mean rewriting every kernel or adding an adapter that
      re-introduces boxing.
    - **Measured benefit is small and bounded.** The only gain from a true Go-slice representation
      is removing the 9 re-boxing sites (`tsgo.ArrayValue` per use of a raw `arraySymbol`) — 3% of
      the 266 boxing sites. The dynamic-dispatch drift metric this refactor is scored on is already
      `dynamic=1` (the kernels removed array dispatch; the one remaining site is a function-
      reference pattern in `examples/apis`).
    - **Decision.** Retain the `*tsgo.Array` stepping-stone (`tsgo.NewArrayRaw` + kernel lowering)
      as the ProfileStatic array representation: correct (dual-run 15/15 including `array_methods`),
      golden byte-identical, bench parity, with the +9 boxing cost documented as intermediate
      (docs/emit-stats-baseline.md). The dense-slice + sparse-fallback dual representation was
      considered and rejected: dense-vs-sparse is a runtime property (not detectable at compile
      time) and sentinel holes would infect every kernel. If array boxing ever becomes a measured
      hotspot, the stepping-stone docs record the exact path (slice repr + a holes policy in
      `prim`).

Deferred:

- Cancellation APIs and a full async-iterator protocol.
- Reflection-driven semantics for type-level constructs with runtime behavior.

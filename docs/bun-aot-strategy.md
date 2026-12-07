# Bun's AOT approach: what ts2go can borrow

Status: research spike (T8), revised per root: this doc studies **bun's
philosophy and approach to compiling TypeScript ahead of time** and extracts
ideas ts2go can borrow. The adopt/reject question ("should ts2go use bun as
a compilation target?") is answered only in the short closing section (§5).

## 1. What bun actually does for TypeScript

### 1.1 The type-stripping transpiler

Bun's TypeScript support is a **transpiler, not a compiler** in the
type-checking sense. The transpiler (Zig, a port of the TypeScript
transpiler's emit logic) runs on every `bun run`/`bun build` and:

- strips type annotations, interfaces, type aliases, `import type`, and
  type-only exports; erases generics and type predicates;
- rewrites syntax the runtime cannot execute: `enum` and `namespace` become
  object/IIFE shapes, JSX becomes factory calls, decorators are lowered
  (both the legacy `experimentalDecorators` shape and TC39 standard
  decorators, selected via tsconfig);
- performs **no type checking**. Types are treated purely as compile-time
  metadata; diagnostics come from a separate `tsc`/`tsgo` pass if the user
  asks for one. (The ecosystem's typescript-go port has been discussed as an
  optional checker, but the default path stays check-free.)

Why skip checking? Speed and zero-config DX: one native pass over the source
with no checker graph, no program-wide inference, no subprocess — transpilation
is effectively free next to execution. The bet: most TS code that *runs* does
not need the checker at runtime-build time, and users who want guarantees run
`tsc` separately.

### 1.2 `bun build`: the bundler

`bun build` assembles a module graph and emits one (or a few) output files:

- **Resolution with zero config.** No manifest is required. The resolver
  implements Node's algorithms: extension probing (`.tsx/.ts/.jsx/.js`,
  `.mjs/.cjs`), directory `index` files, `package.json` `main`/`module`/
  `exports`/`imports` with condition sets, and the `browser` field. Conventions
  are the configuration.
- **Deterministic module order.** The graph is traversed in a fixed order
  (post-order over the import graph) so emitted evaluation order is stable;
  cycles are broken with partial-export semantics rather than failing.
- **Tree-shaking** driven by ESM static semantics, deliberately conservative
  about side effects: anything that could execute on import is kept.
- **CJS↔ESM interop heuristics.** CJS modules are wrapped in esbuild-style
  helpers (`__commonJS`, `__esm`, `__toESM`, `__require`): `module.exports` /
  `exports.x` assignments are detected statically, `__esModule` markers drive
  default-vs-named interop, and named exports that cannot be proven statically
  fall back to runtime property access. `require()` of ESM and `import` of CJS
  get synthesized default/named shapes.
- **Node builtin mapping.** Bare specifiers (`fs`, `path`, `crypto`, …) map
  through an explicit table onto native implementations, `bun:`-prefixed
  modules, or polyfills. The mapping is a first-class, enumerable table —
  which builtins exist and what shape they have is data, not folklore.
- **Exotic syntax handling** is emit-level: decorators, enums, namespaces,
  JSX, and legacy decorators all get a deterministic output shape instead of
  an error.

### 1.3 `bun build --compile`: the artifact story

`--compile` bundles the program and **embeds the Bun runtime** (JavaScriptCore
plus the Zig runtime, with bytecode caching) into a single self-contained
executable. The philosophy: one artifact, zero install steps, no external
runtime — but the execution model is still "JS engine runs your JS". It
optimizes distribution, not the language boundary.

### 1.4 The philosophy in one paragraph

Speed-first (native code, in-memory ASTs, no subprocesses, caching at every
seam); zero-config (Node conventions as defaults, manifests only for what
conventions cannot express); runtime-parity (bun's acceptance criterion is
"behaves like the runtime it replaces" — Node compatibility is tested, not
assumed); and *emit-something-deterministic* over *refuse* — bun prefers a
defined output shape (wrappers, rewrites, partial exports) to a hard error
wherever it can define one.

## 2. Borrowability assessment for ts2go's typed pipeline

ts2go's pipeline is deliberately different at the frontend: a **typed** AST
snapshot (`internal/frontend/tsapi/client.go` + `tools/tsapi/bridge.js` →
`internal/frontend/ast`, schema v3) feeds `internal/hir/build.go` (type-driven
erasure), `internal/lower` (HIR→MIR, async CPS), and `internal/back/golang`
(MIR→Go). Bun's check-free stripping cannot feed that pipeline as-is. The
borrow list below therefore takes bun's *techniques* while keeping ts2go's
typed, fail-closed core.

### 2.1 Explicit builtin/coverage tables → informs T14, T18

Bun's builtin mapping is an enumerable table. ts2go already has the right
pattern for *methods* — `internal/jsapi/methods.go` is "the shared authority"
consulted by both validation (`TSG3002`, `internal/frontend/validate/validate.go:835`)
and the runtime (`runtime/tsgo/catalog.go` `supportedMethodCatalog`, kept in
parity by tests). **Borrow:** extend the same shared-authority pattern to
*module-level* Node builtin coverage for T14 — one machine-readable table
(builtin → supported members → tier → host shim) that drives diagnostics,
`ts2go coverage` triage, and a generated support matrix (T18). Bun proves the
table-as-data approach scales; ts2go's version additionally feeds the
fail-closed diagnostics bun lacks.

### 2.2 Zero-config resolution defaults → informs T9, T11

Bun needs no manifest; ts2go's resolver (`internal/config/packages.go`:
`resolveNodeModuleSpecifier`, `resolveModuleTarget`, `selectExportTarget`)
already implements much of Node's `exports`/`imports`/`main` logic but stops
at TypeScript files (`firstTypeScriptFile`, packages.go:498). **Borrow:**
adopt Node's default probing order as ts2go's default — extend
`firstTypeScriptFile` to a `firstJavaScriptFile` sibling (`.mjs/.js/.cjs`
after the `.ts` family, directory indexes, same condition sets) so packages
"just resolve" the way they do under Node, with `ts2go.json` reserved for
what conventions cannot express (host declarations, aliases, locks). The
EntryPath fallback (commit 25b69a4) is the same philosophy applied to entry
discovery. Keep different: bun's `browser` field and condition *defaults*
that silently change resolution — ts2go stays deterministic and records the
resolution mode in the manifest.

### 2.3 CJS wrapper shapes + static require graph → informs T10

Bun's interop helpers are a template for deterministic CJS lowering.
**Borrow:** for T10, emit a fixed CJS module wrapper shape in
`internal/back/golang` (parameters `(module, exports, require, __filename,
__dirname)`), turn statically analyzable `require()` calls into graph edges
resolved by `internal/config/packages.go` (alongside `collectStaticSpecifiers`,
packages.go:134), and implement `module.exports`/`exports.x`/`__esModule`
interop with the same default-vs-named rules bun uses. **Keep different:**
bun resolves dynamic `require` at runtime with its engine; ts2go must stay
fail-closed — dynamic `require`, computed specifiers, and native addons
(`.node`) produce `TSG1004`-class diagnostics, never an approximation
(`docs/contract.md` fail-closed policy).

### 2.4 Deterministic evaluation order, explicit cycle policy → informs T10, T11

Bun's bundler fixes module order and breaks cycles with partial exports.
**Borrow:** the resolved dependency graph must have one deterministic
evaluation order (post-order over static edges), pinned by corpus fixtures —
the coverage corpus already pins evaluation order (coverage-plan work package
4), and `testdata/corpus/` has module-formats/commonjs-interop fixtures to
extend. **Keep different:** bun's cycle-breaking changes observable
semantics (partial exports); ts2go should detect cycles and emit a diagnostic
rather than silently reordering — parity with the pinned Node oracle
(`versions.json`) outranks "emit something".

### 2.5 Locks and artifact identity as data → informs T7, T11

Bun records resolved versions/integrity in its lockfile; the bundler output
carries what it consumed. **Borrow (already half-built):**
`internal/config/packages.go` `lockFromPackageLock` (packages.go:346) and
`finalizeDependencyLocks` (packages.go:368) already derive `DependencyLock`
entries, and `internal/cli/manifest.go` records them (`DependencyLocks`,
manifest.go:37/99). For T7/T11: accept generated local locks from staged
`node_modules`, keep remote/fail-closed semantics, and record per-module
resolved target + format in the manifest so `ts2go library --check` can verify
the exact graph an artifact was built from — bun's "the artifact knows what it
ate" property, in ts2go's verifiable form.

### 2.6 Single-artifact story → informs library ABI work

Bun's single-file output (and `--compile`) says: one artifact, no install
steps. ts2go already folds static imports into one generated Go package
(`internal/back/golang/emitter.go`, "Static imports are folded into the single
generated Go package") and emits library wrappers + manifest
(`docs/contract.md` "Library ABI"). **Borrow:** formalize the invariant —
one extension = one Go package = one manifest, with every dependency's digest
inside the manifest (§2.5) — so µPi's installer treats a compiled extension
exactly like bun treats a compiled binary: a single file with verifiable
identity. No per-dependency Go modules, no runtime download.

### 2.7 Parity-driven acceptance → informs T14, T16, T17

Bun's core philosophy is runtime parity, tested against the runtime it
replaces. ts2go's equivalent already exists and should be extended, not
reinvented: pinned Node oracle v24.22.2, differential tests
(`runtime/tsgo/builtins_diff_test.go`), corpus `run.js` oracles, and the
A/B/C/D tier policy (`docs/coverage-plan.md`). **Borrow:** make "lands with a
differential oracle test" the acceptance gate for every T14 builtin and every
T9/T10 resolution form — the tier system is ts2go's version of bun's parity
suite, with the addition that unsupported forms are *diagnosed*, not
approximated.

### 2.8 Caching at every seam → informs install performance

Bun caches transpilation and bytecode aggressively. ts2go's
`internal/buildcache/cache.go` already keys snapshots on inputs + toolchain
pins (`internal/frontend/ast` SchemaVersion discards stale shapes).
**Borrow:** extend caching to the *resolution* result (module graph + locks)
so repeated `upi install` of the same dependency set skips resolution and
goes straight to cached snapshots; the manifest digests (§2.5) make cache
hits verifiable rather than trusted.

### 2.9 Diagnostic catalog with guidance → informs T18

Bun's errors point at fixes; ts2go's `TSG####` codes already carry spans and
hints (`internal/frontend/validate/validate.go`). **Borrow:** publish the
diagnostic catalog as data (code → meaning → affected tier → suggested fix),
generated alongside the support matrix (T18), so installers can tell users
*why* an extension is tier C/D and what the host would need to admit it.

### 2.10 Native-speed frontend: the direction, not bun

Bun's real performance lesson is "parse natively, keep the AST in-process".
ts2go's frontend is a Node subprocess + JSON snapshot
(`tools/tsapi/bridge.js`, 762 lines). **Borrow the direction, not the tool:**
the long-term option is a pure-Go frontend (e.g. the typescript-go port) that
drops the Node build dependency entirely; short-term, keep the bridge and
lean on buildcache (§2.8). Bun itself is not a vehicle for this — its
transpiler is check-free and its internals are not a stable API (§5).

## 3. Borrow list (summary)

| # | Borrowed idea | Maps to (ts2go) | Task | Mode |
|---|---|---|---|---|
| 1 | Builtin/coverage table as shared authority | `internal/jsapi`, `runtime/tsgo/catalog.go`, validate | T14, T18 | extend existing pattern |
| 2 | Node-default resolution, zero-config | `internal/config/packages.go` (`firstJavaScriptFile`) | T9, T11 | adopt for resolution defaults |
| 3 | CJS wrapper shape + static require edges | `internal/back/golang`, `packages.go` | T10 | adopt shapes; keep fail-closed dynamics |
| 4 | Deterministic eval order; explicit cycle policy | resolver + corpus fixtures | T10, T11 | adopt order; diagnose cycles |
| 5 | Locks/identity as verifiable data | `packages.go` locks, `internal/cli/manifest.go` | T7, T11 | finish existing design |
| 6 | One artifact = one package = one manifest | `emitter.go`, library ABI | T12 (host surface) | formalize invariant |
| 7 | Parity-gated acceptance (oracle tests) | `builtins_diff_test.go`, corpus oracles, tiers | T14, T16, T17 | extend existing gate |
| 8 | Cache resolution + snapshots | `internal/buildcache` | install perf | extend cache key |
| 9 | Diagnostic catalog as data | `validate.go` TSG codes | T18 | generate from code |
| 10 | Native frontend direction (typescript-go) | `internal/frontend/tsapi` | future | long-term option only |

## 4. What we deliberately keep different

- **Typed frontend vs type-stripping.** ts2go's HIR consumes the typed
  snapshot (`internal/hir/build.go`, type-driven erasure per
  `docs/divergences.md`; emitter numeric/array detection). Bun's check-free
  emit would destroy that information. We keep types at the frontend and
  take bun's ideas *downstream* of the snapshot.
- **Fail-closed vs emit-something.** Bun defines an output shape wherever it
  can (wrappers, rewrites, partial exports). ts2go's contract forbids
  approximations: unsupported syntax/APIs/module forms produce stable
  `TSG####` diagnostics (`docs/coverage-plan.md` coverage policy). Decorators,
  dynamic `require`, native addons, `Proxy`/`Reflect`: diagnostics, not
  rewrites — until the host ABI explicitly admits them.
- **Engine-free artifacts.** Bun's parity target is its own engine; ts2go's
  output is Go linked into µPi with no JS engine at runtime
  (`docs/contract.md`). This is the non-negotiable that shapes everything
  above.
- **Config surface.** Zero-config is right for *resolution* (§2.2) but wrong
  for the *host contract*: host declarations, module aliases, and locks are
  consumer-owned and cannot be guessed by convention (coverage-plan:
  "consumer-neutral… ts2go owns TypeScript syntax… the generic host-call
  convention"). `ts2go.json` stays for exactly that residue.
- **No bytecode/engine embedding.** The `--compile` distribution trick is
  rejected with the target question (§5).

## 5. Closing: bun as a compilation target (short)

Adopting bun *as* a target remains **rejected**: its transpiler is
check-free and has no stable type-aware AST API, and `bun build --compile`
embeds a JavaScript engine — violating ts2go's engine-free, fail-closed,
parity-pinned, identity-verifiable contract (full analysis in the pre-revision
discussion: R1–R5 above map to `docs/contract.md` and
`docs/coverage-plan.md`). The value of studying bun is in §2–§3: its
resolution defaults, interop shapes, builtin tables, lock discipline, and
parity-gated acceptance all have direct counterparts in T9–T14/T18, where
they can be borrowed without touching the typed, engine-free core.

## 6. Sources

- ts2go repo: `docs/contract.md`, `docs/coverage-plan.md`,
  `docs/divergences.md`, `versions.json`, `ts2go.go`,
  `internal/config/config.go`, `internal/config/packages.go`,
  `internal/frontend/tsapi/client.go`, `tools/tsapi/bridge.js`,
  `internal/frontend/ast/ast.go`, `internal/frontend/validate/validate.go`,
  `internal/hir/build.go`, `internal/lower/lower.go`,
  `internal/back/golang/emitter.go`, `internal/jsapi/methods.go`,
  `runtime/tsgo/catalog.go`, `runtime/tsgo/builtins_diff_test.go`,
  `internal/buildcache/cache.go`, `internal/cli/manifest.go`.
- Bun behavior from public documentation and source (oven-sh/bun): Zig port
  of the TypeScript transpiler (type-stripping only); esbuild-style bundler
  with Node-default resolution, tree-shaking, and CJS interop helpers;
  `--compile` embeds the Bun runtime; Node builtins mapped through an
  explicit table.
- Planning notes: `/tmp/ts2go_integration_complete.md`,
  `/tmp/ts2go_integration_status.md`, `/tmp/ts2go_npm_reality.md`.
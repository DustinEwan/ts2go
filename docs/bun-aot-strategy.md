# Bun transpiler / AOT strategy: research spike

Status: research spike (T8). No code changes proposed. This doc evaluates
whether Bun's transpiler or `bun build --compile` should replace, augment, or
be rejected as a complement to ts2go's TypeScript→Go pipeline.

**Recommendation up front: reject Bun as a compilation target; keep the
ts2go pipeline. Two narrow Bun-derived ideas are noted as future
experiments, neither on the critical path (see §6).**

## 1. The question

`upi install` must compile any TypeScript extension to native Go with **no
JavaScript engine at runtime** (`docs/contract.md`: "Compile backend
TypeScript into a Go binary that runs without Node.js, Bun, a browser, or any
JavaScript engine"; `docs/coverage-plan.md` done-criterion 2: "No supported
fixture needs Node, jiti, or a JS engine at runtime"). The current compiler
fails closed on real-world npm dependencies (`TSG1004`,
`internal/frontend/validate/validate.go:399`) and on CJS/dynamic module
forms (`docs/divergences.md`). Bun is the most capable TypeScript toolchain
today; could it close those gaps?

## 2. What Bun actually is

Bun is three separable things, and only one of them is a "compiler":

1. **Transpiler** (`Bun.Transpiler`, and the `bun build` pipeline): a native
   Zig port of the TypeScript *transpiler*. It strips types and rewrites
   syntax (decorators, enums, namespaces, JSX, `import type` elision) but
   performs **no type checking and no semantic analysis**. Output is plain
   JavaScript (ESM/CJS/IIFE). It is syntax-level only: `any` stays `any` at
   runtime, type predicates vanish, and const-ness is erased.
2. **Runtime** (`bun <file.ts>`): JavaScriptCore plus the transpiler, plus
   Node-compatible module resolution (`node_modules` walking,
   `package.json` `exports`/`imports`/conditions, CJS↔ESM interop) and a
   large Node/Bun API surface. This is a JavaScript engine — the exact thing
   the µPi integration forbids at runtime.
3. **`bun build --compile`**: bundles the program *and embeds the entire Bun
   runtime* (JavaScriptCore + Zig runtime + Node-compat layer, tens of MB)
   into a self-contained executable. The artifact is still a JS-engine
   process; `--compile` changes packaging, not the execution model.

Key fact for ts2go: **Bun has no path to native code other than "embed a JS
engine."** There is no TS→IR→native AOT compiler in Bun, and no supported
API to extract a type-aware TypeScript AST for external consumption — the
transpiler's output is JavaScript text, and its internals are not a stable
public interface.

## 3. Hard requirements this spike must respect

From `docs/contract.md`, `docs/coverage-plan.md`, and the µPi integration
model (`/tmp/ts2go_integration_complete.md`):

- **R1. No JS engine at runtime.** Generated extensions are Go packages
  linked into µPi, called through the `__ts2goHost_*` ABI and the typed
  library wrappers (`docs/contract.md` "Library ABI"). A Bun binary is a
  separate process with its own engine; µPi cannot host it in-process, call
  its exports through the ABI, or share the host event loop. This is the
  sidecar architecture the whole effort exists to delete.
- **R2. Fail-closed diagnostics.** Unsupported syntax/semantics produce
  stable `TSG####` diagnostics with spans; the compiler never emits an
  approximation (`docs/coverage-plan.md` "Coverage policy"). A transpile-only
  frontend silently rewrites or drops constructs — the opposite contract.
- **R3. Pinned-Node semantic parity.** Accepted programs must match the
  pinned Node oracle (v24.22.2, `versions.json`) on stdout/stderr, exit
  status, evaluation order, microtask order, coercion semantics
  (`docs/contract.md` "Semantic target"). Bun's runtime is *not* the oracle;
  its transpiler makes no parity guarantees for dynamic constructs.
- **R4. Artifact identity.** `ts2go library` manifests record compiler,
  TypeScript, Node, Go, runtime/host ABI versions, dependency locks, and
  source digests, verified by `ts2go library --check` (coverage-plan work
  package 2). `bun build --compile` produces an opaque blob with no
  equivalent identity surface.
- **R5. Build-time toolchain budget.** µPi embeds the ts2go toolchain as
  zips (`coding/extension/host/subprocess/ts2go_toolchain*.zip`,
  `ts2go_modules.zip`). The build-time stack today is Node + TypeScript
  5.9.3 (`tools/tsapi/`). Adding Bun means shipping another ~50–100 MB
  runtime binary per platform, including darwin/arm64.

## 4. What Bun could solve that ts2go cannot today

Honest inventory — these are real gaps, and Bun genuinely handles them:

| Gap (ts2go today) | Bun's answer | Why it still doesn't fit |
|---|---|---|
| npm deps fail closed (`TSG1004`; `/tmp/ts2go_npm_reality.md`) | `bun build` bundles `node_modules` into one JS file | Output is JS that still needs a JS engine (R1); ts2go would then have to compile the bundle anyway |
| CJS interop, `require()` shapes (T10 scope) | Runtime CJS↔ESM interop | Only with the engine present; as a bundler it still can't resolve dynamic `require` |
| Decorators, enums, namespaces, JSX, exotic TS | Transpiler rewrites them at syntax level | Erases type information ts2go's HIR consumes (R2); no stable AST API to consume instead |
| Node-builtin coverage (T14 scope) | Large Node-compat API | In the engine, not in a transpiler; irrelevant to Go output |
| Compile-time Node dependency (bridge runs under Node) | Native Zig transpiler, no Node needed | Replaces one external runtime with another (R5); loses type-aware AST (§5.1) |

The pattern: **every Bun strength lives in the engine or in syntax-only
rewriting. ts2go's gaps are semantic** (module resolution, CJS evaluation
order, host ABI, builtin parity). Bun does not address semantic compilation
to a foreign language at all.

## 5. Mapping onto ts2go's pipeline

Current pipeline (entry point `ts2go.go` `Compile`, mirroring
`internal/cli/cli.go` `compile`):

```
internal/config        discovery, ts2go.json, moduleAliases, package resolution
  └─ internal/frontend/tsapi + tools/tsapi/bridge.js   Node subprocess → TS AST snapshot (schema v3)
      └─ internal/frontend/ast                         snapshot types (SchemaVersion = 3)
          └─ internal/frontend/validate                TSG#### fail-closed checks
              └─ internal/hir                          AST → HIR (type-driven erasure)
                  └─ internal/lower                    HIR → MIR (async CPS, host-call validation)
                      └─ internal/mir                  MIR types
                          └─ internal/back/golang      MIR → Go source
                              └─ runtime/tsgo          Go runtime library (no JS engine)
```

### 5.1 Option A — Bun transpiler as frontend replacement: REJECT

Replace `internal/frontend/tsapi` + `tools/tsapi/bridge.js` with Bun's
transpiler.

- **Breaks the snapshot contract.** Everything downstream consumes the typed
  AST snapshot (`internal/frontend/ast/ast.go` `Snapshot`: symbols, type
  text, TS diagnostics). Bun's transpiler emits JavaScript text and exposes
  no type-aware AST serializer. We would have to re-parse Bun's JS output,
  losing the type information `internal/hir/build.go` uses for type-driven
  erasure (`docs/divergences.md`: conditional/mapped types erased when purely
  static) and the emitter's numeric/array symbol detection
  (`internal/back/golang/numeric.go`).
- **Breaks R2.** Transpile-only means decorators/enums/`eval`-adjacent
  constructs get silently rewritten instead of producing `TSG####`.
- **Breaks R5.** Swaps the Node build dependency for a Bun build dependency
  of similar size; no net toolchain win.
- The only real upside (no Node at compile time) is better served by a
  pure-Go or tree-sitter frontend if that ever becomes a priority — and that
  is a frontend-rewrite project, not a Bun adoption.

### 5.2 Option B — Bun as pre-bundler for npm dependencies: REJECT for now, revisit only with evidence

Use `bun build` to bundle staged `node_modules` (T6 staging, T7 locks) into
single JS files, then feed those into ts2go's `allowJs` discovery path
(`internal/config/config.go` `isTypeScriptSource`, gated on
`compilerOptions.allowJs` since 68c676a) as a shortcut around T9–T11.

- Bundling changes module identity and evaluation order — the corpus pins
  deterministic evaluation order (coverage-plan work package 4), and the
  manifest's dependency-lock identity (R4) would have to describe Bun's
  bundle graph, not the real `package-lock.json`.
- Dynamic `require` inside dependencies still fails closed even after
  bundling; native addons (`.node`) are unsolvable for both tools.
- It adds a build-time runtime dependency (R5) to save work that T9–T11
  already scope properly inside ts2go's fail-closed resolver
  (`internal/config/packages.go`).
- Verdict: if T9–T11 stall, a *measured* experiment could compare "bundle
  with esbuild/Bun → compile bundle" against "compile resolved graph
  directly", gated on evaluation-order parity fixtures. Not before.

### 5.3 Option C — `bun build --compile` as a tier-D escape hatch: REJECT

For extensions ts2go cannot compile, ship a Bun-compiled binary instead of
falling back to the Node sidecar.

- Violates R1 in letter and spirit: `docs/contract.md` names Bun explicitly;
  the artifact is a JS-engine process, so µPi regresses to subprocess
  sidecar management (the thing T5/T15 are deleting) with a *second* runtime
  to version, sign, and roll out.
- Violates R4: no manifest, no source hash, no `--check` story.
- Size/attack-surface: each escape-hatch extension ships a ~50–100 MB
  engine blob.
- The honest tier-D fallback remains "Node sidecar" (coverage-plan tier D:
  "Unsupported; Node fallback required") — one runtime, already integrated.

### 5.4 What ts2go keeps regardless

None of the above touches `internal/lower`, `internal/back/golang`,
`runtime/tsgo`, the host-call contract (coverage-plan work package 3), or
the embed API (`ts2go.go` `Build`/`Check`). Those are the parts no JS-engine
toolchain can substitute: they are the Go-native semantic backend.

## 6. Recommendation

**Reject.** Bun cannot produce engine-free native artifacts; every one of its
strengths (bundling, CJS interop, exotic syntax, Node builtins) is either
locked behind a JavaScript engine or is syntax-only rewriting that conflicts
with ts2go's fail-closed, type-aware, parity-pinned contract (R1–R5).

The real gaps that motivated the question — npm dependencies, CJS interop,
builtin coverage — are semantic compilation problems that the roadmap already
targets inside ts2go, where they can stay fail-closed and parity-checked:

- T9–T11: JS/CJS resolution and semantics in `internal/config` +
  `internal/frontend/validate`, with corpus fixtures (is-odd/is-number).
- T12–T14: pi SDK shim over the `__ts2goHost_*` ABI, host ABI surface,
  Node builtin coverage in `runtime/tsgo` + host shims.
- The `ts2go.Build`/`ts2go.Check` embed API (6f6ff68) and `allowJs` gating
  (68c676a) already give µPi a clean integration surface for whatever the
  resolver work admits.

**Conditions that would reopen this decision:**

1. Bun ships a supported, stable type-aware AST API *and* a native (non-JS)
   backend — neither exists on any public roadmap.
2. A consumer explicitly accepts engine-bearing artifacts (contract change
   to R1), in which case Option C becomes a product decision, not a compiler
   one.
3. T9–T11 measurement shows dependency-graph compilation is intractable and
   bundling preserves evaluation-order parity (§5.2 experiment).

## 7. Sources

- Repo: `docs/contract.md`, `docs/coverage-plan.md`, `docs/divergences.md`,
  `versions.json`, `ts2go.go`, `internal/config/config.go`,
  `internal/config/packages.go`, `internal/frontend/tsapi/client.go`,
  `tools/tsapi/bridge.js`, `internal/frontend/ast/ast.go`,
  `internal/frontend/validate/validate.go`, `internal/hir/build.go`,
  `internal/lower/lower.go`, `internal/back/golang/emitter.go`,
  `runtime/tsgo/`.
- Planning notes: `/tmp/ts2go_integration_complete.md`,
  `/tmp/ts2go_integration_status.md`, `/tmp/ts2go_npm_reality.md`.
- Bun behavior described from public documentation and source
  (oven-sh/bun): transpiler is a Zig port of the TypeScript transpiler
  (type-stripping only); `bun build --compile` embeds the Bun runtime
  (JavaScriptCore); no native/AOT compilation target exists.
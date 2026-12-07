# Coverage plan: replacing a Node extension sidecar

## Goal

Make ts2go able to compile ordinary TypeScript extensions into Go artifacts
with no JavaScript engine at runtime. "Ordinary" means packages fetched from
npm, GitHub, or local sources that use a consumer-supplied host API through
ambient declarations or local modules.

This document stays consumer-neutral. A consuming application owns its host
implementation, API shims, installer, and rollout. ts2go owns TypeScript
syntax, JavaScript semantics, generated Go, module resolution, artifact
identity, and the generic host-call convention.

## Coverage policy

Unsupported syntax, APIs, or module forms produce a stable `TSG####`
diagnostic. The compiler never emits an approximation.

| Tier | Meaning | Acceptable for sidecar removal? |
|---|---|---|
| A | Source compiles unchanged and matches the pinned Node oracle | Yes |
| B | Source compiles unchanged with a consumer-owned host declaration/shim and matches parity | Yes |
| C | Requires hand-rewriting source into the compiler subset | No |
| D | Unsupported; Node fallback required | No |

## Done criteria

1. Every fixture in the acceptance corpus is tier A or B, except intentional
   tier-D unsupported-form fixtures.
2. No supported fixture needs Node, jiti, or a JS engine at runtime.
3. Generated artifacts match pinned Node for command, event, tool, provider,
   module-resolution, and side-effect fixtures.
4. `ts2go library` produces a versioned Go artifact with source/dependency
   identity a consumer can verify and rebuild on drift.
5. A consuming host loads the same registration/event inventory without a Node
   child process. Criterion 5 belongs to the consumer; items 1–4 are ts2go's
   deliverables.

## Work packages 1–5

### 1. Acceptance corpus and diagnostic triage

Status: complete for the compiler-side acceptance corpus.

`testdata/corpus/` pins generic fixtures covering commands, tools, events,
providers, custom messages, UI records, sessions, host helpers, package
resolution forms, JSON imports, CommonJS interop, module formats, evaluation
order, dynamic module forms, and unsupported syntax. `ts2go coverage` reports
source digests, tier, rewritten flag, diagnostics, and parity status as text,
CSV, or JSON. `testdata/coverage/baseline.json` pins tiers, hashes, and
diagnostic codes; `make coverage-check` fails on drift. `coverageIssues` groups
every observed diagnostic code by frequency, severity, projects, and sample so
each class is an issue-sized work item.

### 2. Stable library ABI

Status: complete.

Export wrappers use `Name(args ...tsgo.Value) tsgo.Value`; scalar exports also
get `NameTyped(...)` with documented `number`/`string`/`boolean` mappings.
`manifest.json` records compiler, TypeScript, Node, Go, tsgo runtime, host ABI,
module-resolution mode, entry/include set, dependency locks, input digests,
config hash, and canonical source hash. Generated `SourceHash`,
`RuntimeVersion`, HostABI constants and the compile-time ABI assertion are
verified by `ts2go library --check`, including machine-readable stale reasons.

### 3. Host-call contract

Status: complete for the generic contract.

`hostDeclarations` in `ts2go.json` declares each `__ts2goHost_*` function's TS
signature, Go call shape, callback ownership, cancellation behavior, and
allowed contexts (`sync`, `async`, `callback`, `background`). Validation emits
TSG6001–TSG6004 for undeclared calls, malformed declarations, ABI mismatch,
and unsupported context/cancellation. Generated imports use stable aliases and
assert the host ABI version at compile time. API-specific shims remain a
consumer responsibility; no consumer API inventory lives in ts2go.

### 4. Module resolution and package interop

Status: complete for the pinned corpus.

The fail-closed resolver handles `package.json` `main`/`exports`/`imports`,
`type: module`, CommonJS interop shapes, extensionless and `.js`-to-`.ts`
specifiers, directory `index.ts`, JSON imports, and deterministic evaluation
order. JavaScript-only package entries (`.js`/`.cjs`/`.mjs`) resolve through
Node's default probing order: the TypeScript family is tried first and wins
when both exist, then the JavaScript entries, including directory index
probing (`index.ts`, then `index.js`/`index.cjs`/`index.mjs`). When a
resolved package entry is a JavaScript file, the synthesized program opts
into `allowJs`; discovery gating for walked inputs stays separate, so
unrelated project JavaScript still requires an explicit opt-in. Dynamic
`import`, `require`, `import.meta`, `__dirname`, and
`__filename` produce precise TSG1004 diagnostics. Top-level literal
`require("spec")` calls inside resolved CommonJS packages are rewritten at
synthesis time into static import bindings, so the require edges become part
of the module graph: dependencies are finalized in post-order (a dependency's
wrapper precedes its dependent's rewrite) and modules are visited in sorted
path order, keeping the result deterministic. The rewrite is fail closed: a
require cycle is an explicit error naming the chain, `require()` of an ES
module package is an error, and computed specifiers, JSON targets, and
unresolvable specifiers are errors too. Calls that are not rewritten (nested,
computed, or non-string specifiers) keep the TSG1004 treatment. Dependency
locks and their digests contribute to artifact identity. Locally resolved
locks are accepted: `dependencyLocks` pins in project configuration are
validated, and only relative targets under `node_modules/` are accepted —
remote URLs, absolute paths, and out-of-tree targets fail closed — and a pin
for a package the build re-resolves is refreshed by the deterministic lock.
Node/jiti `run.js`
oracles in the corpus compare resolution and side effects without running
Node in ordinary coverage runs.

### 5. JavaScript semantic gaps

Status: complete for the closed helper subset.

Compiler-visible runtime helpers cover deterministic timers and shutdown
drain, cancellation tokens, RegExp/Date subset helpers, UTF-16 boundaries, and
property-enumeration parity. `Proxy`, `Reflect`, descriptors, getters/setters,
prototype mutation, full `Intl`, workers, and arbitrary dynamic objects remain
fail-closed. Resolved JavaScript packages support ES module syntax, and
CommonJS package entries are wrapped in the Node module wrapper
(`exports`/`module`/`require`/`__filename`/`__dirname` bindings) with named
exports detected from static assignment patterns; top-level literal
`require()` edges are rewritten into static imports. Dynamic or computed
`require()` remains fail-closed (TSG1004). Pinned-Node oracle tests
cover each admitted helper; remaining tier-D corpus fixtures are intentional
unsupported module forms.

## Deferred consumer-side work

The following are outside ts2go's compiler contract: API-specific generated
shims, host runtime parity suites for a particular consumer, installer
integration, and sidecar-free rollout. See `docs/contract.md` and
`docs/coverage.md` for the compiler contract and supported subset.

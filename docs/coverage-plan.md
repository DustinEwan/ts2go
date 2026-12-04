# Coverage plan: replacing the Node extension sidecar

## Goal

Make ts2go able to compile ordinary Pi/µPi TypeScript extensions into Go
artifacts with no Node process at runtime. “Ordinary” means extensions fetched
by `pi install` / `upi install` from npm, GitHub, or local sources, using the
Pi extension API and its documented TypeScript modules.

This is a ts2go-side plan. µPi integration is an acceptance consumer, not the
source of the compiler contract.

## Separation boundary

ts2go owns TypeScript syntax, JS semantics, generated Go, module resolution
policy, artifact identity, and the generic host-call calling convention.
µPi owns the Go implementation of host functions, the Pi extension API shim,
TUI/AI bridges, and the installer/build integration that selects compiled Go
artifacts. No Pi-specific runtime behavior belongs in the compiler.


## Coverage policy

Keep the current fail-closed rule: unsupported syntax, APIs, or module forms
produce a stable `TSG####` diagnostic. Never emit an approximation. A passing
compile is a promise of Node parity for all reachable code paths.

Coverage tiers:

| Tier | Meaning | Acceptable for sidecar removal? |
|---|---|---|
| A | Source compiles unchanged and matches the pinned Node oracle | Yes |
| B | Source compiles unchanged with a generated adapter/host shim and matches parity | Yes |
| C | Requires hand-rewriting extension source into a compiler subset | No |
| D | Unsupported; Node fallback required | No |

The four example extensions in µPi are currently tier C: they were rewritten
into the supported subset and use a small host shim. That proves the artifact
path, not source compatibility.

## Done criteria

The Node sidecar can be removed only when:

1. Every extension in the acceptance corpus is tier A or B.
2. No extension in the corpus needs Node, jiti, or a JS engine at runtime.
3. Generated artifacts pass command, event, tool, provider, and TUI parity
   against the pinned Node oracle.
4. `ts2go library` produces a versioned Go artifact with a source/dependency
   identity that a consumer can verify and rebuild on drift.
5. A sidecar-free µPi run loads the same command/event inventory as a Node run
   and starts with no Node process.

## Work packages

### 1. Acceptance corpus and diagnostic triage

**Deliverables**

- A pinned corpus under `testdata/extensions/` containing:
  - the four µPi example extensions;
  - the extensions in `bench/exts` or their equivalent real corpus;
  - representative extensions using commands, tools, event handlers,
    providers, custom messages, UI widgets, sessions, and MCP helpers;
  - packages using CommonJS interop, `exports`/`imports` maps, JSON imports,
    extensionless specifiers, and `.js` specifiers that resolve to `.ts`.
- A `ts2go coverage` command that compiles every corpus member and reports a
  CSV/JSON table: source identity, tier, diagnostics, parity status, and
  whether the source was rewritten.
- A checked-in baseline that fails CI when a tier regresses.

**Exit condition**

Every diagnostic class observed in the corpus has an issue-sized work item
and a priority based on corpus frequency and user impact.

Status: `ts2go coverage [path] [--json] [--baseline file]` is implemented. It
discovers every project with a `ts2go.json`, compiles it, and reports tier A/B/D
with diagnostic codes and counts. Library-mode or host-shim sources are tier B.
`make coverage` reports the `examples/` corpus as JSON, and
`make coverage-check` compares it with `testdata/coverage/baseline.json`.
The checked-in baseline currently covers `examples/`; the npm/GitHub corpus
and parity status column remain to be added.

### 2. Stable library ABI

`ts2go library` emits exported variadic `tsgo.Value` wrappers returning
`tsgo.Value`, a `SourceHash`, and a versioned `manifest.json`. `library --check`
compares generated constants, manifest versions, source hash, config hash,
package identity, host import/package, and host ABI, with JSON output available.
Typed scalar specialization and a manifest dependency lock remain open.



**Deliverables**

- Generated wrappers with TypeScript parameter and return types mapped to a
  documented Go ABI (`tsgo.Value`, explicit scalar specialization where safe).
- A manifest next to `generated.go` recording:
  - TS input paths and digests;
  - compiler version, pinned TypeScript version, and Node oracle version;
  - `tsgo` runtime version;
  - host ABI version;
  - config options, entrypoint, module resolution mode, and dependency locks.
- `SourceHash` computed over the whole manifest input set, not just TS files.
- `ts2go library --check` verifies generated constants and manifest identity,
  including machine-readable stale reasons.

- A documented naming rule for exported TS identifiers; the current
  first-letter capitalization is not sufficient for acronyms or `default`.

**Exit condition**

A consumer can compile once, verify freshness deterministically, and call
exported extension factories without bespoke glue.

### 3. Host-call contract

`__ts2goHost_*` ambient declarations lower to Go calls through a host package.
Library generation now requires `--host-abi` or `hostABI` in `ts2go.json` when
such declarations are present, emits `const HostABI`, and records the ABI in
`manifest.json`. Signature and callback-ownership validation remain open.


**Deliverables**

- Schema for declaring host functions: TS declaration, Go signature, callback
  ownership, cancellation behavior, and allowed call contexts.
- Generated host imports that never require hand-added aliases.
- Host ABI compatibility check: generated code refuses a host that is older or
  newer than its declared ABI.
- Tier-B shim packages for the Pi extension API, `pi-tui`, `pi-ai`, and Pi
  utilities, generated from the pinned declaration inventory where possible.
- Explicit rules for event handlers, command handlers, background work, and
  callback lifetimes, matching the PiG host request model.

**Exit condition**

A TypeScript extension can call any documented Pi extension API through a
generated shim with no source rewrite, and unsupported API drift is a compiler
diagnostic instead of a build failure.

### 4. Module resolution and package interop

Static local ESM imports are supported. Pi extensions use package specifiers
and Node resolution behavior.

Status: `ts2go.json` accepts `moduleAliases`, mapping a bare specifier to a
local `.ts` file, and `autoPackageAliases` (default true) resolves bare
specifiers from the project's `node_modules`. Package roots and subpaths use
`exports` (`import`/`types`/`default`), `main`, `module`, `types`, or an
`index.ts` fallback; `.js` targets fall back to `.ts`. Alias targets become
compiler inputs, TypeScript `paths` are configured automatically, validation
accepts resolved bare specifiers, unresolved specifiers produce `TSG1004` with
their name, and the manifest records aliases. CommonJS, JSON imports,
`import.meta`, `__dirname`, and full jiti resolution remain open; a consumer
can supply `moduleAliases` for API shims not present in `node_modules`.



**Deliverables**

- Fail-closed module resolver for `node_modules` packages:
  - `package.json` `main`, `exports`, and `imports`;
  - extensionless and `.js`-to-`.ts` specifiers;
  - directory `index.ts` / `index.js`;
  - JSON imports;
  - `type: module`, CommonJS, and default/interop shapes;
  - `import.meta`, `__dirname`, and `__filename` behavior matching jiti.
- Dependency lock parsing and source hashing for every imported package.
- A rule that arbitrary native modules and dynamic `import`/`require` remain
  tier D with a precise diagnostic.
- Fixtures that compare resolution and module-evaluation side effects with
  Node/jiti.

**Exit condition**

The corpus resolves and compiles unchanged with no manually created local
shim files.

### 5. JavaScript semantic gaps

Current supported subset is documented in `coverage.md`; gaps in
`divergences.md` remain. Prioritize by corpus evidence.

**Required work before full replacement**

- Timers: `setTimeout`, `setInterval`, cancellation, ordering, and host
  shutdown draining.
- Async iterators and cancellation tokens used by extension streams and
  provider code.
- `RegExp` to the extent used by extension parsing code; fail closed for the
  rest.
- `Date` and `Intl` paths used by formatting code, or a documented diagnostic
  with a shim where semantics are closed.
- Dynamic object semantics that Pi extensions actually rely on; keep
  `Proxy`, `Reflect`, descriptors, getters/setters, and prototype mutation
  unsupported unless a conformance proof exists.
- CommonJS interop object shapes and `this` binding.
- UTF-16 string and property enumeration parity under host-call boundaries.

**Exit condition**

No corpus extension is tier D for a language/runtime reason.

### 6. Pi runtime parity

The Node sidecar serves Pi’s own JS classes and modules, not only TypeScript
syntax. ts2go needs a parity suite for those surfaces.

**Deliverables**

- Generated conformance tests from `docs/extension-sdk-exports.md` rows:
  every Node-served `pi-coding-agent`, `pi-tui`, `pi-ai`, and `pi-agent-core`
  export is either implemented by a Go shim or explicitly unsupported.
- Identity tests for class instances, callbacks, arrays/objects crossing the
  host boundary, and ordered `JSON.stringify`.
- Event-order tests for `registerCommand`, `registerTool`, `on`, tools,
  providers, renderers, session replacement, and custom entries.
- TUI component snapshot tests for widgets and overlays; terminal rendering
  must match the Node sidecar byte-for-byte where practical.
- Model registry and provider callback tests, including synchronous reads
  from extension code.

**Exit condition**

The same extension source produces the same command registry, event sequence,
tool results, UI records, and session entries under both runtimes.

### 7. Build, cache, and artifact integration

**Deliverables**

- Content-addressed build cache keyed by all compiler inputs, host ABI, and
  target Go version.
- Artifact manifest suitable for a package manager to store and verify.
- Rebuild-on-drift support for npm/GitHub source updates.
- Deterministic output: two compiles of the same inputs produce identical Go
  files and digests.
- CI job that compiles the acceptance corpus with `TS2GO_NODE` pinned and
  runs the parity suite against the pinned Node oracle.

**Exit condition**

Install-time compilation is reproducible and safe to cache across machines.

### 8. Sidecar-free rollout

**Order**

1. Compile bundled/built-in extensions first.
2. Compile extensions from a curated allowlist.
3. Compile any corpus extension that reaches tier A/B.
4. Default to ts2go artifacts; keep Node as an explicit fallback for tier D.
5. Remove the Node runtime dependency only after no supported package needs
   it.

**Acceptance**

µPi RPC `get_commands` and event traces match a Node-sidecar run, and process
inspection shows no Node child for the sidecar-free run.

## Risks

| Risk | Mitigation |
|---|---|
| Pi’s JS object/class identity cannot be reproduced faithfully | Prove each surface; keep unsupported surfaces tier D instead of approximating |
| Dynamic npm code defeats fail-closed compilation | Resolution failure with precise `TSG` diagnostic; explicit allowlist |
| Timers/cancellation change execution order | Deterministic FIFO queue plus host shutdown/cancellation conformance |
| TUI rendering diverges | Snapshot tests from the Node sidecar for every widget/component used by corpus extensions |
| Generated ABI churn breaks consumers | Versioned host ABI and artifact manifest compatibility check |
| Source hash misses an input | Hash all resolver inputs, config, compiler pins, runtime, and host ABI |

## Current starting point

Committed in `e180167e92`:

- `ts2go library` emits a Go package instead of `main`.
- Exported TS functions get Go wrappers.
- `__ts2goHost_*` calls lower to capitalized Go host calls.
- Library config carries package, host import, host package, and source hash.

Still missing relative to this plan: wrapper arguments/returns, manifest,
stable host ABI, package resolution, full Pi API shims, timer/cancellation
support, and the acceptance corpus/parity suite.

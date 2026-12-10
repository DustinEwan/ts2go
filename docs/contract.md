# Product contract

## Goal

Compile backend TypeScript into a Go binary that runs without Node.js, Bun, a browser, or any JavaScript engine.

## Library ABI

`ts2go build --library` emits two stable entry points per exported TypeScript function:

- `Name(args ...tsgo.Value) tsgo.Value` is always present and uses the dynamic value ABI.
- `NameTyped(<args>) <ret>` is present only when every parameter and the return type maps to a supported Go ABI shape, no parameter is optional/rest/initialized, and the export name does not collide with a Go keyword or a reserved emitted symbol. Supported shapes: `number` → `float64`, `string` → `string`, `boolean` → `bool`, `void`/`undefined`/`null` → no return value, `Promise<T>` → the shape of `T`, and the opaque value types `any`/`unknown` → `tsgo.Value`.

The typed suffix is part of the public ABI. Generated code never renames it for convenience. Consumers select the dynamic wrapper for arbitrary JavaScript values and the typed wrapper for statically known calls.

**Typed-wrapper admissibility rule (D4 / c17).** A TypeScript type is admissible in the typed ABI only if its Go mapping is the identity or a total, invertible conversion — no information is lost in either direction. The scalar shapes map exactly (`number` ↔ `float64`, `string` ↔ `string`, `boolean` ↔ `bool`); `any`/`unknown` map to `tsgo.Value` by identity, so the wrapper passes the runtime value through untouched and the mapping is lossless in both directions (pinned by `TestEmitLibraryTypedWrapperOpaqueValue` and the `TestLibraryTypedWrapperRoundTrip` consumer round-trip). Types without a lossless Go representation — arrays, objects, functions, unions, `bigint`, `symbol` — are rejected (`ScalarShape` returns `ok=false`), and those exports receive only the dynamic variadic wrapper. Because the opaque-value mapping reuses the existing `tsgo.Value` ABI and adds no new runtime surface, `runtimeVersion` stays `"1"`.

## Artifact identity
Generated libraries carry a manifest with the compiler version, TypeScript version, Node oracle version, Go version, runtime ABI identifier, host ABI declaration, module-resolution mode, entry/include set, dependency locks, input digests, config digest, and source hash. The source hash covers the entire manifest input set, not just the entry file. `ts2go library --check` verifies every field and reports machine-readable stale reasons when the source, configuration, toolchain pins, or host ABI no longer match.

## Pinned versions

Versions live in [versions.json](../versions.json):

- TypeScript compiler API: 5.9.3
- Node conformance oracle: v24.22.2
- Go: go1.27.4
- ECMAScript target: ES2020
- Snapshot schema version: 3

## Semantic target

For accepted programs, generated binaries must match observable behavior of the same program run under the pinned Node oracle:

- stdout/stderr and exit status
- returned/serialized values
- thrown values and promise rejection values
- evaluation and property-enumeration order
- async suspension/resumption order on the deterministic FIFO microtask queue
- numeric, string, coercion, array, and object semantics

## Dependency model

- Build time: Node and the pinned TypeScript package may be used by `tools/tsapi`.
- Runtime: only the Go standard library and `runtime/tsgo`.
- Generated code must never import compiler internals.

### Runtime layering (D8 / c21 resolution)

The runtime is deliberately two-layered, and the roadmap item "remove the `runtime/tsgo`
façade" is **not applicable** — `runtime/tsgo` is not a pass-through façade:

- `runtime/tsgo` is the runtime's **value model**: `tsgo.Value`, the boxing primitives
  (`tsgo.Number`, `tsgo.String`, `tsgo.Object`, `tsgo.Array`, `tsgo.Promise`), iterators,
  timers, and the dispatch surface. Generated code references ~101–113 distinct `tsgo.*`
  symbols, most of them the value model itself; removing the package would remove the
  representation generated code is compiled against.
- `runtime/prim` is the **internal kernel layer** (`runtime/tsgo` delegates to it): the
  Value-free primitives (JSString/UTF-16, number coercion, equality, ordered maps, JSON
  scanning/escaping, microtasks, throw model). `prim` is an implementation detail of `tsgo`,
  not a second public ABI; generated code imports only `runtime/tsgo`.

The single-runtime-import contract above is therefore already the intended end state, and the
public `tsgo` surface is pinned by `runtime/tsgo/runtime_api_test.go`. The runtime ABI
identifier (`RuntimeVersion` / `pinnedTSGoRuntime`, currently `"1"`) is bumped only when a
change is observable to generated-library consumers; Phase A–D left the production
(ProfileLegacy) ABI unchanged, so it stays `"1"`.

## Fail-closed policy

Unsupported syntax or semantics produce a stable `TSG####` diagnostic with a source span. The compiler never silently emits an approximation.

# Product contract

## Goal

Compile backend TypeScript into a Go binary that runs without Node.js, Bun, a browser, or any JavaScript engine.

## Library ABI

`ts2go build --library` emits two stable entry points per exported TypeScript function:

- `Name(args ...tsgo.Value) tsgo.Value` is always present and uses the dynamic value ABI.
- `NameTyped(<scalar args>) <scalar>` is present only when every parameter and the return type is one of `number` (Go `float64`), `string` (`string`), or `boolean` (`bool`), no parameter is optional/rest/initialized, and the export name does not collide with a Go keyword or a reserved emitted symbol.

The typed suffix is part of the public ABI. Generated code never renames it for convenience. Consumers select the dynamic wrapper for arbitrary JavaScript values and the typed wrapper for statically known scalar calls.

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

## Fail-closed policy

Unsupported syntax or semantics produce a stable `TSG####` diagnostic with a source span. The compiler never silently emits an approximation.

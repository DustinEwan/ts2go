# Product contract

## Goal

Compile backend TypeScript into a Go binary that runs without Node.js, Bun, a browser, or any JavaScript engine.

Generated Go is a build artifact. It is not intended to be idiomatic or hand-maintained. Correctness and portability take priority over readability.

## Pinned versions

Versions live in [versions.json](../versions.json):

- TypeScript compiler API: 5.9.3
- Node conformance oracle: v24.22.2
- Go: go1.26.8
- ECMAScript target: ES2020
- Snapshot schema version: 2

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

# ts2go

A backend-focused TypeScript-to-Go compiler that produces standalone Go binaries without a Node.js runtime dependency.

The compiler uses a pinned TypeScript compiler API at build time for parsing, symbols, types, and diagnostics. At runtime, generated Go code uses the pure-Go `runtime/tsgo` compatibility library to preserve JavaScript semantics.

```sh
go run ./cmd/ts2go check ./examples/utilities
go run ./cmd/ts2go build ./examples/utilities -o ./build/utilities -m example.com/ts2go/utilities
./build/utilities/app
```

Other commands: `go run ./cmd/ts2go run ./examples/ops` and
`go run ./cmd/ts2go explain TSG1001`.

End-to-end fixtures live in
`examples/{utilities,ops,microtasks,generics,switch,promises,modules,apis,async,throws}` with
Node reference output in `run.js` and expected output in `testdata/cases/*/run.txt`.
The frontend snapshot is cached in `<project>/.ts2go/cache.json` and keyed by
source text, compiler options, cache version, and pinned TypeScript version.

See [docs/contract.md](docs/contract.md), [docs/semantics.md](docs/semantics.md),
[docs/coverage.md](docs/coverage.md), [docs/divergences.md](docs/divergences.md),
[docs/ts2go-json-schema.md](docs/ts2go-json-schema.md), and
[docs/support-matrix.md](docs/support-matrix.md).

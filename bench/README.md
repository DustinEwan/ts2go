# Node-vs-Go benchmark harness

This harness runs the **same TypeScript sources** under two engines:

- **Node sidecar**: a long-lived Node child process that imports TypeScript through microPi's vendored jiti 2.7.0 loader.
- **Go**: binaries produced by `ts2go build`, measured both as one-shot processes and through a persistent hot runner that serves framed requests like the Node sidecar.

It reports cold and warm performance and checks stdout/stderr/exit-status parity before timing.

## Why the Node side looks like microPi

microPi runs TypeScript extensions in a long-lived Node child process:

1. `node <runtime>/node-cli.mjs` self-registers ESM hooks before importing the runner.
2. The runner connects to a private AF_UNIX socket and exchanges 4-byte length-prefixed JSON envelopes with the Go host (`register` → `ready` → `request`/`response`).
3. Extensions are transpiled in-process by vendored jiti 2.7.0 + Babel with `moduleCache:false`, `tryNative:false`, and an identity-keyed filesystem cache. `flushCompileCache()` is called after a reload.

`bench/nodebench/` keeps that loading and transport shape. It deliberately omits microPi's Pi SDK shims, tool/command registration, supervisor, and stdin admissions, because those do not participate in running a ts2go example. The only ts2go-specific adapter is:

```js
globalThis.print = (...args) => console.log(...args);
```

which mirrors `tsgo.Print` in generated Go.

## Layout

- `nodebench/vendor/jiti/`: byte-for-byte copy of microPi's `shims/jiti` (version 2.7.0, MIT). See `ORIGIN.md`.
- `nodebench/bootstrap.mjs`: self-registers hooks, then imports `runner.mjs`.
- `nodebench/hooks.mjs`, `register-hooks.mjs`: lean adaptation of microPi's ESM hooks (format selection, module stamps, edited-module re-evaluation) without the Pi SDK virtual modules.
- `nodebench/loader.mjs`: jiti instance, `print` shim, output capture, compile-cache flush.
- `nodebench/protocol.mjs`, `runner.mjs`: framed socket protocol and long-lived request loop.
- `internal/sidecar/`: Go client that spawns either sidecar, handshakes, sends `run` requests, and shuts it down.
- `gohot/runner.go.tpl`, `internal/gohot/`: persistent Go runner built from generated `main.go`, with the one-shot entry rewritten into a callable function for repeated requests.
- `internal/fixtures/`, `fixtures/scaled/`: parameterized workloads shared by both engines.
- `cases.go`, `bench_test.go`: case manifest, parity test, benchmarks, report writer.

## Commands

```sh
make bench-parity   # build all cases, compare Node vs one-shot Go and hot Go output
make bench          # cold, warm, and hot benchmarks, one sample per benchmark iteration
make bench-report   # 5 samples, writes bench/RESULTS.md and bench/work/report.json
```

Useful environment variables:

| Variable | Default | Meaning |
| --- | --- | --- |
| `TS2GO_NODE` | `node` | Node executable; must match `versions.json` unless overridden |
| `TS2GO_BENCH_ALLOW_NODE_MISMATCH` | unset | Set to `1` to benchmark with a non-pinned Node (version is recorded) |
| `TS2GO_BENCH_ITERATIONS` | `500` | Iteration count baked into scaled fixtures |
| `TS2GO_BENCH_SAMPLES` | `5` | Informational sample count recorded in the report; `-count=N` controls actual repetitions |

All generated files live in `bench/work/` and are gitignored.

## Cases

- The 15 directories under `examples/` are run unchanged. `throws` is an error-path case; its `TypeError` line is compared with Node's.
- Five scaled fixtures (`fib`, `array`, `string`, `json`, `promises`) are rendered with `ITERATIONS=1` and `ITERATIONS=$TS2GO_BENCH_ITERATIONS`. Both engines receive the generated `.ts` file, and each fixture prints one checksum.

## Measurement methodology

- **Cold Node**: fresh sidecar process, fresh jiti cache directory, one `run` request. Timing includes process launch, socket handshake, Babel transform, and script execution. The runner also reports in-process script time (`importMs`).
- **Cold Go**: fresh generated `app` process, one execution. `ts2go build` time is reported separately (`BuildNs`) and never included in cold execution time.
- **Warm Node** (examples): one sidecar process, one warm-up run, then repeated `run` requests. The jiti filesystem cache is warm; module state is fresh per request (`moduleCache:false`).
- **Warm Go** (examples): one process launch per sample with the page cache warm. This is a one-shot CLI shape, not a plugin shape.
- **Hot Go** (examples): persistent Go runner, one warm-up request, then repeated `run` requests over the same framed socket. This is the microPi-shaped comparison against hot Node.
- **Warm/hot scaled**: both engines run the same fixture with `N=1` and `N=iterations`. Steady-state cost is `(median(N) - median(1)) / (N - 1)`, which removes fixed request overhead from both sides.

Benchmark output includes `ns/op`, `script-ns/op` (Node only), and `steady-ns/iter` for scaled fixtures. `bench/RESULTS.md` is regenerated after every `go test ./bench` run; `bench/work/report.json` contains raw samples. A parity-only or test-only invocation preserves the previous measurements, so a full report survives routine test runs.

## Fairness notes

- Node uses the pinned oracle version from `versions.json` by default; the actual version is recorded in the report.
- jiti options match microPi's loader: `moduleCache:false`, `interopDefault:true`, `tryNative:false`, `virtualModules:{}`, `sourceMaps:true`, identity-keyed `fsCache`, `NODE_OPTIONS=--no-warnings`.
- No hand-written JavaScript equivalents are used: both engines load the same `.ts` file.
- Output is captured in memory by the sidecar rather than inherited, so terminal I/O does not skew timings.
- Go's compiler/runtime remains unchanged; only the benchmark harness was added. The hot Go runner rewrites the generated entry point into a callable function, but does not change generated program semantics.
- The hot Go runner keeps module-level values alive across requests, while jiti re-evaluates the TS module per request (`moduleCache:false`). None of the benchmark fixtures use mutable module-level state, so this does not affect their output.

# D1 decision: prim.JSString representation

Phase 0 decision record for the native-lowering refactor.
Benchmark: `bench/d1strings` (`go test ./bench/d1strings -bench .`),
agreement test `TestAgreement` guards semantic equivalence on the corpora.

## Options

- **A — UTF-16 code units (`[]uint16`)**: today's `runtime/tsgo` representation,
  formalized as `prim.JSString`.
- **B — UTF-8 Go string** with validated ASCII fast path + conversion helpers.

## Measured (median of 3 runs, benchtime=500x, ns/op)

| operation | corpus | A (UTF-16) | B (UTF-8) | ratio |
|---|---|---|---|---|
| CharCodeAt | ASCII | ~47 | ~5,300 | 113x A wins* |
| CharCodeAt | mixed | ~45 | ~27,000 | 600x A wins* |
| Substring | ASCII | ~14 | ~212 | 15x A wins |
| Substring | mixed | ~13 | ~305 | 23x A wins |
| Concat | ASCII | ~173 | ~180 | tie |
| Concat | mixed | ~210 | ~267 | ~1.3x A wins |
| Equals | ASCII | ~2,056** | ~11 | 180x B wins** |
| IndexOf | ASCII | ~41 | ~43 | tie |
| IndexOf | mixed | ~48 | ~95 | 2x A wins |
| ToUpper | ASCII | ~663 | ~517 | ~1.3x B wins |
| ToUpper | mixed | ~1,174 | ~1,202 | tie |

\* B's CharCodeAt rescans for ASCII-ness per call in this harness; a cached
flag would close most of the gap for ASCII, but not the decode-scan cost for
non-ASCII indexing.
\** A's Equals is a naive element loop in this harness; production would use
`bytes.Equal`-style comparison, narrowing this to ~2x at worst.

## Decisive factors (beyond raw speed)

1. **Lone surrogates.** JS `substring`/`slice`/`split` can split surrogate
   pairs, producing lone surrogates (observable in `charCodeAt`,
   `JSON.stringify` of `\uD800` escapes, string equality). UTF-8 cannot
   represent lone surrogates; only WTF-8 can — and Go's stdlib string
   functions silently mis-handle invalid UTF-8 (range loops substitute
   U+FFFD). Option B would require WTF-8 discipline across the entire kernel
   plus every Go-native delegation boundary. `TestAgreement` documents this
   divergence directly.
2. **Existing semantics.** The runtime already implements string semantics
   over `[]uint16` (UTF-16-correct `indexOf`, `slice`, comparisons). Option B
   would force a rewrite of every string primitive plus conversion at every
   Go-native boundary, for no semantic gain.
3. **The wins that matter are orthogonal.** Equality/concat speed and Go
   interop come from an internal **ASCII flag + cached length** on the
   UTF-16 representation (skip conversion when both operands are validated
   ASCII), not from switching encodings.

## Decision

**Option A: `prim.JSString` keeps UTF-16 code-unit storage (`[]uint16`)**,
formalized with:

- an internal `ascii` flag (validated on construction; enables `bytes.Equal`,
  `strings.*`, and direct byte conversions without re-validation),
- cached code-unit length,
- explicit conversion helpers at Go-native boundaries
  (`ToGoString` / `FromGoString`), documented as UTF-16↔UTF-8 with
  U+FFFD replacement semantics for lone surrogates (matching JS `String()`
  interop behavior),
- equality/compare via word-at-a-time comparison over the unit slice.

This preserves fail-closed UTF-16 semantics, keeps the P3/P4 lowerings
simple, and leaves the performance optimizations (ASCII fast paths) available
inside the kernel.
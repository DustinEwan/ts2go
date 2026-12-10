# Support matrix

What ts2go compiles, what it rejects, and how each outcome is reported.
This matrix is derived from the compiler and the acceptance corpus; the
coverage policy and work status live in [coverage-plan.md](coverage-plan.md),
the per-fixture status in [coverage.md](coverage.md), and the deliberate
Node divergences in [divergences.md](divergences.md).

Coverage policy: unsupported syntax, APIs, or module forms produce a stable
`TSG####` diagnostic. The compiler never emits an approximation.

## Input discovery

| Extension | Discovered | Notes |
|---|---|---|
| `.ts`, `.mts`, `.tsx` | always | `.d.ts` files are never program inputs. |
| `.js`, `.mjs`, `.cjs` | only with `allowJs` | Gating for walked inputs is separate from the resolution opt-in: a resolved JavaScript package entry opts the synthesized program in, but unrelated walked JavaScript (e.g. Node oracle scripts) requires an explicit `allowJs: true`. |

`include`/`exclude` in `ts2go.json` filter discovery by relative path
(directory prefixes match whole subtrees).

## Module resolution

Bare specifiers resolve through `node_modules` following Node's default
probing order (`types`/`exports`/`main`, then directory index probing
`index.ts`, `index.js`, `index.cjs`, `index.mjs`). The TypeScript family is
tried first and wins when both exist; sibling probes map `.js`→`.ts`,
`.cjs`→`.cts`, `.mjs`→`.mts`. Configured `moduleAliases` shadow resolution
for the same specifier. Unresolved imports remain unaliased and report
TSG1004 with the exact specifier.

## Module forms

### TypeScript / ES modules

- Static `import`/`export` forms, re-exports, and `export default`.
- JSON imports: `with { type: "json" }` (Node) or bare `.json` (jiti)
  specifiers materialize as deterministic TypeScript modules whose default
  export is a frozen-shaped object literal; evaluation order matches Node.
- `import.meta`, `__dirname`, `__filename`, dynamic `import()`, and dynamic
  `require()` are fail closed (TSG1004).

### CommonJS packages

A resolved CommonJS package entry is wrapped in the Node module wrapper:
`exports`, `module`, `require`, `__filename`, and `__dirname` bindings, with
named exports detected from static assignment patterns (function
declarations, `var`/`let`/`const` declarations, `exports.x =`,
`module.exports =`, `Object.defineProperty`, `__exportStar` re-exports) and
re-exported as deterministic TypeScript.

Top-level literal `require("spec")` calls inside CommonJS packages are
rewritten at synthesis time into static import bindings, so the require edges
become part of the module graph. Dependencies are finalized in post-order
and modules are visited in sorted path order, keeping the result
deterministic. The rewrite is fail closed:

| Case | Outcome |
|---|---|
| require cycle | error naming the chain (TSG0002) |
| `require()` of an ES module package | error (TSG0002) |
| computed / nested / non-string specifiers | not rewritten; TSG1004 |
| `require()` of a JSON module | error (TSG0002) |
| `node:` or `#` specifier in `require()` | error (TSG0002) |
| unresolvable specifier | error (TSG0002) |

CommonJS globals outside a wrapped package entry (e.g. in the project entry)
report TSG1004.

## Fail-closed diagnostics

Stable codes (full catalog in `internal/diag`):

| Code | Category | Typical cause |
|---|---|---|
| TSG0001 | Frontend failure | TypeScript diagnostic surfaced through the API bridge. |
| TSG0002 | Frontend failure | Snapshot failure: resolution errors (require cycles, ESM targets, unresolvable specifiers) surface here. |
| TSG1001 | Unsupported syntax | Destructuring declarations, unsupported statement kinds. |
| TSG1002 | Unsupported syntax | Destructuring catch/for-of bindings, catch guards. |
| TSG1003 | Unsupported syntax | Non-whitelisted ambient declarations, unsupported class members. |
| TSG1004 | Unsupported module form | Dynamic `import`/`require`, `import.meta`, CommonJS globals outside wrapped entries, unresolved or non-local imports, default export assignment. |
| TSG2001 | Unsupported runtime behavior | Class inheritance, getters/setters, `this` without a receiver. |
| TSG3001 | Unsupported global | Unsupported or unresolved global identifier. |
| TSG3002 | Unsupported API | Member or namespace absent from the shared JS API registry (e.g. `Number.isNaN`). |
| TSG4001 | Unsupported control flow | Async generators, `for-in`, misplaced `await`/`for await`, async ambient declarations. |
| TSG5001 | Internal invariant | Compiler invariant violation (await without operand, call without callee). |
| TSG6001 | Host contract | Generated host call has no ambient declaration. |
| TSG6002 | Host contract | Malformed host declaration. |
| TSG6003 | Host contract | Host ABI mismatch between generated code and consumer. |
| TSG6004 | Host contract | Host call violates its declared contract. |

## Coverage tiers

`ts2go coverage` classifies every corpus fixture:

| Tier | Meaning | Acceptable for sidecar removal? |
|---|---|---|
| A | Source compiles unchanged and matches the pinned Node oracle | Yes |
| B | Source compiles unchanged with a consumer-owned host declaration/shim and matches parity | Yes |
| C | Requires hand-rewriting source into the compiler subset | No |
| D | Unsupported; Node fallback required | No |

Tier-D fixtures in the acceptance corpus are intentional unsupported-form
fixtures (dynamic module forms, unsupported syntax, require cycles, `require()`
of ES modules) pinned so the fail-closed diagnostics stay stable.

## Node builtins and runtime helpers

Node builtins are not supported: every `node:` specifier fails closed —
static imports report TSG1004 ("not a relative local module or configured
module alias") and `require()` of a `node:` specifier is a resolution error.
There are no builtin shims.

The compiler-visible runtime (`runtime/tsgo`) covers a closed subset of
JavaScript semantics: deterministic timers and shutdown drain, cancellation
tokens, RegExp/Date subset helpers, UTF-16 boundaries, and
property-enumeration parity. `Proxy`, `Reflect`, descriptors, getters/setters,
prototype mutation, full `Intl`, workers, and arbitrary dynamic objects
remain fail-closed. Pinned-Node oracle tests cover each admitted helper.

<!-- BEGIN GENERATED: builtin surface -->
## Builtin surface (generated)

Derived from `internal/builtins`; regenerate with `make generate`. This is
the compiler-admitted JS surface: everything outside this table fails closed.

### Ambient globals

| Name | Kind | Notes |
|---|---|---|
| `assertNotCancelled` | global function (closed: direct calls only) |  |
| `awaitCancellation` | global function (closed: direct calls only) |  |
| `cancelToken` | global function (closed: direct calls only) |  |
| `clearInterval` | global function (closed: direct calls only) |  |
| `clearTimeout` | global function (closed: direct calls only) |  |
| `createCancellationToken` | global function (closed: direct calls only) |  |
| `setInterval` | global function (closed: direct calls only) |  |
| `setTimeout` | global function (closed: direct calls only) |  |
| `tokenCancelled` | global function (closed: direct calls only) |  |

### Namespace members

| Namespace | Members |
|---|---|
| `Array` | `from` `isArray` |
| `Boolean` | `` |
| `Date` | `now` |
| `JSON` | `parse` `stringify` |
| `Math` | `E` `LN10` `LN2` `LOG10E` `LOG2E` `PI` `SQRT1_2` `SQRT2` `abs` `ceil` `exp` `floor` `log` `max` `min` `pow` `random` `round` `sqrt` `trunc` |
| `Number` | `EPSILON` `MAX_SAFE_INTEGER` `MAX_VALUE` `MIN_SAFE_INTEGER` `MIN_VALUE` `NEGATIVE_INFINITY` `NaN` `POSITIVE_INFINITY` `isFinite` `isInteger` `isNaN` `isSafeInteger` `parseFloat` `parseInt` |
| `Object` | `entries` `fromEntries` `keys` `values` |
| `Promise` | `all` `allSettled` `any` `race` `reject` `resolve` |
| `String` | `fromCharCode` `raw` |
| `TS2GO_CANCELLATION` | `assert` `await` `cancel` `cancelled` `new` |
| `TS2GO_CONFORMANCE` | `flags` `fromMillis` `keys` `match` `utc` `utf16At` `utf16CodeUnitAt` `utf16Ensemble` `utf16FromGo` `utf16FromUnits` `utf16Length` `utf16ToGo` |
| `TS2GO_TIMERS` | `clearInterval` `clearTimeout` `drain` `pending` `reset` `run` `setInterval` `setTimeout` |
| `console` | `error` `info` `log` `warn` |
| `process` | `argv` `cwd` `env` `execPath` `exit` `pid` `platform` `version` |

### Prototype methods

| Method | Receivers | Surface |
|---|---|---|
| `add` | Set | prototype |
| `addEventListener` | Object | host |
| `apply` | Function | prototype |
| `at` | String, Array | prototype |
| `bg` | Object | host |
| `bind` | Function | prototype |
| `bold` | Object | host |
| `call` | Function | prototype |
| `catch` | Promise | prototype |
| `charAt` | String | prototype |
| `charCodeAt` | String | prototype |
| `clear` | Map, Set | prototype |
| `codePointAt` | String | prototype |
| `concat` | String, Array | prototype |
| `copyWithin` | Array | prototype |
| `delete` | Map, Set, WeakMap | prototype |
| `end` | Object | host |
| `endsWith` | String | prototype |
| `entries` | Map, Set | prototype |
| `every` | Array | prototype |
| `fg` | Object | host |
| `fill` | Array | prototype |
| `filter` | Array | prototype |
| `finally` | Promise | prototype |
| `find` | Array | prototype |
| `findIndex` | Array | prototype |
| `findLast` | Array | prototype |
| `findLastIndex` | Array | prototype |
| `flat` | Array | prototype |
| `flatMap` | Array | prototype |
| `forEach` | Array, Map, Set | prototype |
| `fromEntries` | Object | prototype |
| `get` | Map, WeakMap | prototype |
| `getBgAnsi` | Object | host |
| `getDate` | Object | intrinsic |
| `getDay` | Object | intrinsic |
| `getFgAnsi` | Object | host |
| `getFullYear` | Object | intrinsic |
| `getHours` | Object | intrinsic |
| `getMilliseconds` | Object | intrinsic |
| `getMinutes` | Object | intrinsic |
| `getMonth` | Object | intrinsic |
| `getSeconds` | Object | intrinsic |
| `getTime` | Object | intrinsic |
| `has` | Map, Set, WeakMap | prototype |
| `hasOwnProperty` | Object | prototype |
| `includes` | String, Array | prototype |
| `indexOf` | String, Array | prototype |
| `inverse` | Object | host |
| `italic` | Object | host |
| `join` | Array | prototype |
| `keys` | Map, Set | prototype |
| `kill` | Object | host |
| `lastIndexOf` | String, Array | prototype |
| `localeCompare` | String | prototype |
| `map` | Array | prototype |
| `match` | String | prototype |
| `padEnd` | String | prototype |
| `padStart` | String | prototype |
| `pop` | Array | prototype |
| `propertyIsEnumerable` | Object | prototype |
| `push` | Array | prototype |
| `reduce` | Array | prototype |
| `reduceRight` | Array | prototype |
| `removeEventListener` | Object | host |
| `repeat` | String | prototype |
| `replace` | String | prototype |
| `requestRender` | Object | host |
| `reverse` | Array | prototype |
| `set` | Map, WeakMap | prototype |
| `setDate` | Object | intrinsic |
| `setHours` | Object | intrinsic |
| `setTime` | Object | intrinsic |
| `shift` | Array | prototype |
| `slice` | String, Array | prototype |
| `some` | Array | prototype |
| `sort` | Array | prototype |
| `splice` | Array | prototype |
| `split` | String | prototype |
| `startsWith` | String | prototype |
| `strikethrough` | Object | host |
| `style` | Object | host |
| `substr` | String | prototype |
| `substring` | String | prototype |
| `test` | RegExp | prototype |
| `then` | Promise | prototype |
| `toFixed` | Number | prototype |
| `toISOString` | Object | intrinsic |
| `toLocaleDateString` | Object | intrinsic |
| `toLocaleLowerCase` | String | prototype |
| `toLocaleString` | Number | prototype |
| `toLocaleTimeString` | Object | intrinsic |
| `toLocaleUpperCase` | String | prototype |
| `toLowerCase` | String | prototype |
| `toString` | Object, Array, Function, Map, Set | prototype |
| `toTimeString` | Object | intrinsic |
| `toUpperCase` | String | prototype |
| `trim` | String | prototype |
| `trimEnd` | String | prototype |
| `trimStart` | String | prototype |
| `underline` | Object | host |
| `unshift` | Array | prototype |
| `valueOf` | Object, Array, Map, Set | prototype |
| `values` | Map, Set | prototype |
<!-- END GENERATED: builtin surface -->

# Coverage matrix

## Supported end-to-end

- Static ESM imports/exports between local files
- Functions, arrow functions, recursion, lexical closures
- `let`/`const`, expressions, `if`, `while`, `for`, `for-of`, `switch`
- `try`/`catch`/`finally`, including `throw`, rethrow, `return`, `break`, and
  `continue` across structured completion tokens
- `number`, `string`, `boolean`, `null`, `undefined`
- Arrays, tuples, object literals, interfaces, type aliases; conditional and
  mapped types are erased when no runtime reflection is required
- Closed classes with fields, constructors, and methods; enums
- Limited unions such as `T | undefined`
- Generic functions with erased type arguments (`identity<T>`, `mapValues<T, U>`)
- Structural `PromiseLike`/thenable classification and await assimilation
- Whitelisted globals: `print`, `NaN`, `Infinity`, `Math`, `JSON`, `Array`,
  `String`, `Number`, `Boolean`, `Promise`, `queueMicrotask`, `console`
- Closed runtime helpers: `setTimeout`, `setInterval`, `clearTimeout`,
  `clearInterval`, cancellation token functions, and the `TS2GO_TIMERS`,
  `TS2GO_CONFORMANCE`, and `TS2GO_CANCELLATION` namespace allowlists
- Conformant `String`/`Array` instance methods from the shared JS API registry;
  unknown instance methods fail with `TSG3002`
- Static package resolution through `main`/`exports`/`imports`, `type: module`,
  CommonJS default/named interop shapes, `.js`-to-`.ts`, directory indexes,
  and JSON imports with deterministic evaluation order
- Top-level literal `require()` edges inside CommonJS packages rewritten into
  static module-graph imports, fail closed on cycles, ES module targets, and
  computed specifiers
- `Promise.resolve`/`reject`/`all`/`race`, `.then`/`.catch`/`.finally`, and
  deterministic FIFO microtasks drained at program exit
- `async` declarations, arrows, and methods; `await` in initializers, returns,
  conditions, calls, loops, compound expressions, and `try`/`catch`/`finally`
- `for await...of` over arrays, strings, and duck-typed `next()` objects
- Top-level `await` via a synthetic async program entry, with rejection
  propagating to a nonzero exit
- Async continuation-passing emission with deterministic FIFO resumption (no goroutines)
- Throwing and top-level thrown-value reporting
- Source spans, `//line file:line:column` directives, and JSON source maps via
  `--sourcemap`
- Stable `TSG####` diagnostics, golden, differential (stdout and stderr),
  negative, and fuzz tests
- Content-addressed frontend snapshot cache with schema/version validation,
  atomic writes, and shared cross-project blob reuse
- Pinned Node `v24.22.2` differential oracle

## Unsupported (hard diagnostic)

- DOM and browser APIs
- `eval`, `new Function`, `with`, dynamic `require`, dynamic `import`
- `Proxy`, `Reflect`, property descriptors, getters/setters, prototype mutation
- Generators, async generators, workers, full cancellation protocol, and full timer semantics beyond the deterministic closed helpers
- `for-in`, catch guards, and destructured catch/for-of bindings
- `await` in parameters, class fields, enum initializers, and non-async functions
- Full `Date`, `Intl`, `RegExp`, `Symbol`, `WeakRef`, finalizers; only closed namespace helpers are admitted
- Class inheritance, mixins, decorators, and JSX
- Arbitrary npm packages, native modules, dynamic `import`, dynamic `require`, `import.meta`, `__dirname`, and `__filename`

## Deferred from the roadmap

- Cancellation APIs and full async-iterator protocol support
- Reflection-driven type semantics for conditional/mapped types beyond erasure

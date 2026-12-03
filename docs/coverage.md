# Coverage matrix

## Supported in the first end-to-end slice

- Static ESM imports/exports between local files
- Functions, arrow functions, recursion, lexical closures
- `let`/`const`, expressions, `if`, `while`, `for`, `switch`
- `number`, `string`, `boolean`, `null`, `undefined`
- Arrays, tuples, object literals, interfaces, type aliases
- Closed classes with fields, constructors, and methods
- Enums
- Limited unions such as `T | undefined`
- Generic functions with erased type arguments (`identity<T>`, `mapValues<T, U>`)
- Whitelisted globals: `print`, `NaN`, `Infinity`, `Math`, `JSON`, `Array`, `String`, `Promise`, `queueMicrotask`
- Deterministic FIFO microtasks drained at program exit
- `Promise.resolve`/`Promise.reject` and chained `.then` on the deterministic microtask queue
- `async` declarations, arrows, and methods; `await` in initializers, returns, conditions, calls, loops, and compound expressions
- Top-level `await` via a synthetic async program entry, with rejection propagating to a nonzero exit
- Async continuation-passing emission with deterministic FIFO resumption (no goroutines)
- Fail-closed rejection of statically `PromiseLike`/`Thenable` awaits (`TSG3002`) and dynamic `.then` objects at runtime
- `String.fromCharCode`/`String.raw` (including UTF-16 code units), `JSON.parse` revivers, and stdout/stderr-correct `console` methods
- Throwing and top-level thrown-value reporting
- Source spans, stable diagnostics, golden, differential (stdout and stderr), negative, and fuzz tests
- Content-addressed frontend snapshot cache for incremental builds

## Unsupported (hard diagnostic)

- DOM and browser APIs
- `eval`, `new Function`, `with`, dynamic `require`, dynamic `import`
- `Proxy`, `Reflect`, property descriptors, getters/setters, prototype mutation
- Generators, async generators, `for await`, iterators, workers, timers
  (`async`/`await`, `Promise.resolve`/`.then`, and `queueMicrotask` are supported)
- `await` in parameters, class fields, enum initializers, non-async functions, and `try`/`catch`/`finally`
- Full `Date`, `Intl`, `RegExp`, `Symbol`, `WeakRef`, finalizers
- JSX, decorators, mixins
- Arbitrary npm packages and native modules

## Roadmap after the synchronous core is conformant

- More backend globals and module formats
- Conditional and mapped types
- Broader async forms (for-await, cancellation, richer thenable interop) on top of the deterministic queue
- Source maps and cross-process cache reuse

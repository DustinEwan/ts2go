# Known divergences and roadmap

The compiler is fail-closed for its supported synchronous and async subset. The following items are deliberately outside the current conformance claim:

- Async execution uses CPS closures over a deterministic FIFO microtask queue:
  async declarations, arrows, methods, `await`, top-level `await`,
  `try`/`catch`/`finally` across awaits, `for await...of`, and structural
  thenable assimilation are supported. Timers, generators, async generators,
  and cancellation remain unsupported and produce `TSG4001`.
- Iteration supports arrays, strings (UTF-16 code units), and duck-typed
  objects with callable `next()`/`return()`. `Symbol.iterator` reflection,
  full async iterators, and arbitrary iterables are not exposed.
- Instance methods are restricted to the shared `jsapi` catalog also used by
  the runtime parity tests. Unknown namespace members and methods produce
  `TSG3002` instead of silently emitting dynamic Go.
- DOM, browser globals, arbitrary npm packages, and native modules.
- `eval`, `new Function`, dynamic `import`, `require` in project sources
  (top-level literal `require()` specifiers inside resolved CommonJS packages
  are rewritten into static imports), and `with`.
- `Proxy`, `Reflect`, property descriptors, getters/setters, prototype mutation.
- Full `RegExp`, `Date`, `Intl`, `Symbol`, `WeakRef`, and finalizers.
- Class inheritance, mixins, decorators, and JSX.
- Full TypeScript type-driven runtime reflection. Conditional and mapped types
  are erased when their use is purely static.

Implemented roadmap items:

1. Deterministic `try`/`catch`/`finally` lowering and thrown-value fixtures.
2. Broader string/array methods with per-method Node-differential conformance.
3. Unified thenable assimilation, `Promise.all`/`race`/`catch`/`finally`, and
   unhandled-rejection fixes.
4. `for-of`/`for-await` over arrays, strings, and `next()` objects.
5. `//line file:line:column` directives plus JSON source maps via `--sourcemap`.
6. Cross-process content-addressed cache reuse with schema/version validation.
7. Conditional/mapped type erasure fixtures and structural thenable tests.

Deferred:

- Cancellation APIs and a full async-iterator protocol.
- Reflection-driven semantics for type-level constructs with runtime behavior.

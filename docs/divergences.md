# Known divergences and roadmap

The compiler is fail-closed for the synchronous backend subset. The following items are deliberately outside the current conformance claim:

- `async`/`await` syntax, generators, iterators, and timers. The supported
  event-loop primitives are `queueMicrotask` and `Promise.resolve`/`.then`,
  drained FIFO at program exit. Unsupported namespace members are rejected
  with `TSG3002` rather than silently emitted.
- DOM, browser globals, arbitrary npm packages, and native modules.
- `eval`, `new Function`, dynamic `import`, `require`, and `with`.
- `Proxy`, `Reflect`, property descriptors, getters/setters, prototype mutation.
- Full `RegExp`, `Date`, `Intl`, `Symbol`, `WeakRef`, and finalizers.
- Class inheritance, mixins, decorators, and JSX.
- Full TypeScript type-driven runtime reflection.

Implementation order after this baseline:

1. Add deterministic try/catch lowering and thrown-value fixtures.
2. Broaden string/array methods with per-method conformance tests.
3. Lower `async`/`await` syntax onto the existing deterministic Promise/microtask queue.
4. Add source maps and cross-process cache reuse.
5. Add conditional and mapped type support where erasure is sufficient.

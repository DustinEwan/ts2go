// Lean version of microPi's runtime-node/register-hooks.mjs: same registration
// order and format rules, without the Pi SDK shim registry.
import * as nodeModule from "node:module";
import { load, resolve } from "./hooks.mjs";

// microPi discards process warnings (the host does the same for the sidecar).
process.emitWarning = () => {};

// Synchronous hooks cover native require(ESM) on Node 22.13+; older releases
// need the asynchronous hook thread. The benchmark pins v24.22.2, but the
// fallback keeps the loader usable for diagnostic runs on other versions.
if (typeof nodeModule.registerHooks === "function") {
  nodeModule.registerHooks({ resolve, load });
} else {
  nodeModule.register(new URL("./hooks.mjs", import.meta.url));
}

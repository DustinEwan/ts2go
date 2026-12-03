// jiti loader for the benchmark, using microPi's vendored jiti with the same
// options as microPi's runtime-node/jiti-loader.mjs. The only ts2go-specific
// adapter is the `print` global that tsgo.Print implements in generated Go.
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync } from "node:fs";
import { flushCompileCache } from "node:module";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createJiti } from "./vendor/jiti/lib/jiti.mjs";
import { reevaluateEdited } from "./hooks.mjs";

const runtimeDir = dirname(fileURLToPath(import.meta.url));
const cacheRoot = resolve(process.env.BENCH_CACHE_DIR || join(runtimeDir, ".cache"));
const jitiVersion = JSON.parse(readFileSync(join(runtimeDir, "vendor/jiti/package.json"), "utf8")).version;
const identity = createHash("sha256")
  .update(`jiti=${jitiVersion}\nnode=${process.versions.node}\n`)
  .digest("hex")
  .slice(0, 16);
export const fsCache = join(cacheRoot, "jiti", identity);
mkdirSync(fsCache, { recursive: true });

const jiti = createJiti(import.meta.url, {
  fsCache,
  moduleCache: false,
  interopDefault: true,
  tryNative: false,
  virtualModules: {},
  sourceMaps: true,
});

let pass = 0;

// Runs one TypeScript entry to completion and returns captured output. A new
// pass forces edited native ESM modules to be re-evaluated, as microPi does on
// /reload; jiti's own per-call parent cache is fresh because moduleCache is off.
export async function runCase(entry) {
  const path = resolve(entry);
  const originalWrite = process.stdout.write;
  const originalErrorWrite = process.stderr.write;
  let stdout = "";
  let stderr = "";
  const started = performance.now();
  let exitCode = 0;

  process.stdout.write = (chunk, encoding, callback) => {
    stdout += typeof chunk === "string" ? chunk : Buffer.from(chunk, encoding).toString("utf8");
    if (typeof encoding === "function") encoding();
    else if (typeof callback === "function") callback();
    return true;
  };
  process.stderr.write = (chunk, encoding, callback) => {
    stderr += typeof chunk === "string" ? chunk : Buffer.from(chunk, encoding).toString("utf8");
    if (typeof encoding === "function") encoding();
    else if (typeof callback === "function") callback();
    return true;
  };
  globalThis.print = (...args) => console.log(...args);

  try {
    await jiti.import(path, { default: false });
    // Promise callbacks without an await still need the microtask queue to
    // drain, matching the deterministic FIFO queue in generated Go.
    await new Promise((done) => setImmediate(done));
    await new Promise((done) => setImmediate(done));
  } catch (error) {
    exitCode = 1;
    const name = error?.name || "Error";
    const message = error?.message || String(error);
    stderr += `${name}: ${message}\n`;
  } finally {
    process.stdout.write = originalWrite;
    process.stderr.write = originalErrorWrite;
    delete globalThis.print;
    try {
      flushCompileCache();
    } catch {
      // Older Node versions have no compile cache to flush.
    }
    reevaluateEdited(++pass);
  }

  return {
    stdout,
    stderr,
    importMs: Math.round((performance.now() - started) * 1000) / 1000,
    exitCode,
  };
}

export { jitiVersion };

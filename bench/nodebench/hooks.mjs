// Lean adaptation of microPi's runtime-node/loader.mjs. It keeps the hook
// semantics that matter for reload fairness (local module stamps and edited
// ESM re-evaluation) and drops all Pi-specific virtual modules.
import { statSync } from "node:fs";
import { fileURLToPath } from "node:url";

const runtimeURL = new URL("./", import.meta.url).href;
const reloadParam = "ts2go-bench-reload";
const reevaluable = new Set(["module", "module-typescript", "json", "wasm"]);

const imports = new Map();
const loads = new Map();
const latest = new Map();

function extensionModule(url) {
  return typeof url === "string" && url.startsWith("file:") && !url.startsWith(runtimeURL) && !url.includes("/node_modules/");
}

function moduleKey(url) {
  const key = new URL(url);
  key.search = "";
  key.hash = "";
  return key.href;
}

function stampOf(url) {
  try {
    const info = statSync(fileURLToPath(url), { bigint: true });
    return `${info.mtimeNs}:${info.size}`;
  } catch {
    return "";
  }
}

function track(result, parentURL) {
  if (!result || !extensionModule(result.url)) return result;
  const key = moduleKey(result.url);
  if (parentURL && extensionModule(parentURL)) {
    if (!imports.has(parentURL)) imports.set(parentURL, new Set());
    imports.get(parentURL).add(key);
  }
  const url = latest.get(key);
  if (!url || result.url !== key) return result;
  return { ...result, url };
}

export function resolve(specifier, context, nextResolve) {
  const result = nextResolve(specifier, context, nextResolve);
  if (typeof result?.then === "function") return result.then((resolved) => track(resolved, context.parentURL));
  return track(result, context.parentURL);
}

export function load(url, context, nextLoad) {
  if (!extensionModule(url)) return nextLoad(url, context);
  const stamp = stampOf(url);
  const remember = (loaded) => {
    loads.set(moduleKey(url), { url, format: loaded?.format, stamp });
    return loaded;
  };
  const result = nextLoad(url, context);
  return typeof result?.then === "function" ? result.then(remember) : remember(result);
}

// Called before each benchmark run, as microPi calls reevaluateEdited on
// reload: edited local ESM modules get a fresh URL so Node evaluates them
// again, and importers of edited modules follow them. CommonJS modules keep
// their instance, as in microPi.
export function reevaluateEdited(pass) {
  const stale = new Set();
  for (const [key, loaded] of loads) {
    if (reevaluable.has(loaded.format) && stampOf(key) !== loaded.stamp) stale.add(key);
  }
  if (stale.size === 0) return;
  const importers = new Map();
  for (const [key, loaded] of loads) {
    if (!reevaluable.has(loaded.format)) continue;
    for (const child of imports.get(loaded.url) ?? []) {
      if (!importers.has(child)) importers.set(child, new Set());
      importers.get(child).add(key);
    }
  }
  const queue = [...stale];
  while (queue.length > 0) {
    for (const importer of importers.get(queue.shift()) ?? []) {
      if (stale.has(importer)) continue;
      stale.add(importer);
      queue.push(importer);
    }
  }
  for (const key of stale) {
    const url = new URL(key);
    url.searchParams.set(reloadParam, pass);
    latest.set(key, url.href);
  }
}

export { extensionModule };

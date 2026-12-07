import { createJiti } from "../../../bench/nodebench/vendor/jiti/lib/jiti.mjs";
const jiti = createJiti(import.meta.url, { interopDefault: true, tryNative: false, moduleCache: false });
const api = await jiti.import("./main.ts", { default: false });
api.RequireGraph("world");

import cjs from "fixture-cjs-dyn";
export function DynRequire(value: string): void {
  console.log("dyn:" + String(cjs.value) + ":" + value);
}

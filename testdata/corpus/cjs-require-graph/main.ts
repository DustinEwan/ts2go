import cjs from "fixture-cjs-req";
export function RequireGraph(value: string): void {
  console.log("require-graph:" + cjs.label + ":" + cjs.depLabel + ":" + cjs.libLabel + ":" + value);
}

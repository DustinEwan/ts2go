import cjs from "fixture-cjs";
export function Interop(value: string): void {
  console.log("interop:" + cjs.label + ":" + String(cjs.answer) + ":" + value);
}

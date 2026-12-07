import cjs from "fixture-cjs-req-esm";
export function RequireEsm(value: string): void {
  console.log("esm:" + String(cjs.value) + ":" + value);
}

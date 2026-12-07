import { esmLabel } from "fixture-js-esm";
import { subLabel } from "fixture-js-esm/sub";
import { mjsLabel } from "fixture-js-mjs";
import { indexLabel } from "fixture-js-index";
export function JsOnly(value: string): void {
  console.log("js-only:" + esmLabel + ":" + subLabel + ":" + mjsLabel + ":" + indexLabel + ":" + value);
}
import isOdd from "is-odd";
import isNumber from "is-number";
export function IsOddIsNumber(value: string): void {
  const n = Number(value);
  console.log("is-odd-is-number:" + String(isOdd(n)) + ":" + String(isNumber(n)) + ":" + value);
}
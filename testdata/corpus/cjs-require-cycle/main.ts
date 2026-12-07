import a from "fixture-cycle-a";
export function RequireCycle(value: string): void {
  console.log("cycle:" + String(a.label) + ":" + value);
}

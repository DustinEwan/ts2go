import first from "fixture-order/first.json" with { type: "json" };
import second from "fixture-order/second.json" with { type: "json" };
export function Ordered(value: string): void {
  console.log("order:" + first.name + ":" + second.count + ":" + value);
}

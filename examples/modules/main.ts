import { add, label } from "./lib";

declare function print(value: string): void;

function main(): void {
  print(label + ": " + String(add(2, 3)));
}

main();

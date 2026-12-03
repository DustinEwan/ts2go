declare function print(value: string): void;
declare function queueMicrotask(callback: () => void): void;

function main(): void {
  print("a");
  queueMicrotask(() => { print("b"); });
  queueMicrotask(() => { print("c"); });
  print("d");
}

main();

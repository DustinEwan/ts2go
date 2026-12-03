declare function print(value: string): void;

function main(): void {
  print("sync-a");
  Promise.resolve(1)
    .then((value: number) => { print("then1:" + String(value)); return value + 1; })
    .then((value: number) => { print("then2:" + String(value)); });
  print("sync-b");
}

main();

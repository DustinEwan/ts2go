declare function print(value: string): void;

function syncForOf(): void {
  const xs: number[] = [1, 2, 3];
  for (const x of xs) {
    print("array:" + String(x));
  }
  for (const ch of "ab") {
    print("string:" + ch);
  }
  for (const x of xs) {
    if (x === 2) { break; }
    print("break:" + String(x));
  }
}

async function asyncForOf(): Promise<void> {
  for await (const x of [Promise.resolve(1), Promise.resolve(2)]) {
    print("for-await:" + String(x));
  }
  for (const x of [1, 2]) {
    await Promise.resolve(0);
    print("await-in-body:" + String(x));
  }
}

syncForOf();
asyncForOf().then(() => { print("done"); });

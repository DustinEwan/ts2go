declare function print(value: string): void;
export {};
const ITERATIONS: number = {{ITERATIONS}};

async function main(): Promise<void> {
  const results: number[] = [];
  const pending: Promise<number>[] = [];
  for (let i = 0; i < ITERATIONS; i = i + 1) {
    const chain = Promise.resolve(i)
      .then((value: number) => {
        const step = (value % 5) + 1;
        results[results.length] = step;
        return value + step;
      })
      .then((value: number) => {
        results[results.length] = value % 7;
        return value;
      });
    pending[pending.length] = chain;
  }
  await Promise.all(pending);
  let checksum = 0;
  for (let i = 0; i < results.length; i = i + 1) {
    checksum = (checksum + results[i]) % 1000000007;
  }
  print(String(checksum));
}

await main();

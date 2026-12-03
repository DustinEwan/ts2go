declare function print(value: string): void;
const ITERATIONS: number = {{ITERATIONS}};

class Counter {
  value: number;

  constructor(start: number) {
    this.value = start;
  }

  inc(step: number): number {
    this.value = this.value + step;
    return this.value;
  }
}

function main(): void {
  const values: number[] = [];
  const counter = new Counter(1);
  let checksum = 0;
  for (let i = 0; i < ITERATIONS; i = i + 1) {
    values[i] = (counter.inc((i % 5) + 1) + (i % 11)) % 23;
    if (values[i] < 0) {
      values[i] = 0 - values[i];
    }
  }
  for (let i = 0; i < values.length; i = i + 1) {
    checksum = (checksum + (values[i] * ((i % 3) + 1))) % 1000000007;
  }
  print(String(checksum));
}

main();

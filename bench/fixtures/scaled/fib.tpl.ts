declare function print(value: string): void;
const ITERATIONS: number = {{ITERATIONS}};

function fib(n: number): number {
  if (n < 2) {
    return n;
  }
  return fib(n - 1) + fib(n - 2);
}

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
  const counter = new Counter(0);
  let checksum = 0;
  for (let i = 0; i < ITERATIONS; i = i + 1) {
    const value = fib(18 + (i % 3));
    checksum = (checksum + value) % 1000000007;
    counter.inc(value % 7);
  }
  checksum = (checksum + counter.value) % 1000000007;
  print(String(checksum));
}

main();

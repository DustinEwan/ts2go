declare function print(value: string): void;
const ITERATIONS: number = {{ITERATIONS}};

function revive(_key: string, value: unknown): unknown {
  if (typeof value === "number") {
    return value + 1;
  }
  return value;
}

function main(): void {
  let checksum = 0;
  for (let i = 0; i < ITERATIONS; i = i + 1) {
    const payload = { a: i, b: "v" + String(i % 7), c: [i % 5, (i + 1) % 5] };
    const text = JSON.stringify(payload);
    const parsed: { a: number; b: string; c: number[] } = JSON.parse(text, revive);
    if (parsed.a > 0) {
      checksum = checksum + parsed.a + parsed.c[0] + parsed.c[1];
    } else {
      checksum = checksum + 1;
    }
    checksum = checksum % 1000000007;
  }
  print(String(checksum));
}

main();

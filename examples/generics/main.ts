declare function print(value: string): void;

function identity<T>(value: T): T {
  return value;
}

function mapValues<T, U>(values: T[], fn: (value: T) => U): U[] {
  const result: U[] = [];
  for (let i = 0; i < values.length; i = i + 1) {
    result[i] = fn(values[i]);
  }
  return result;
}

function main(): void {
  print(String(identity<number>(42)));
  print(String(identity<string>("generic")));
  print(JSON.stringify(mapValues<number, string>([1, 2, 3], (x: number) => String(x * x))));
}

main();

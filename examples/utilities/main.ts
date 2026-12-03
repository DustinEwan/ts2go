declare function print(value: string): void;

interface Point {
  x: number;
  y: number;
}

enum Direction {
  North,
  East,
  South,
  West,
}

function add(a: number, b: number): number {
  return a + b;
}

function fib(n: number): number {
  if (n < 2) {
    return n;
  }
  return fib(n - 1) + fib(n - 2);
}

function distance(p: Point): number {
  return Math.sqrt(p.x * p.x + p.y * p.y);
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
  const origin: Point = { x: 0, y: 0 };
  const counter = new Counter(10);

  print(String(add(2, 3)));
  print(String(fib(10)));
  print(String(distance({ x: 3, y: 4 })));
  print(String(counter.inc(5)));
  const looseLeft: unknown = 1;
  const looseRight: unknown = "1";
  print(JSON.stringify({ a: 1, b: origin }));
  print(String(Direction.East));
  print(String(looseLeft == looseRight));
  print(String(typeof undefined));
}

main();

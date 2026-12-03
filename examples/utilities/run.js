function add(a, b) { return a + b; }
function fib(n) { if (n < 2) return n; return fib(n - 1) + fib(n - 2); }
function distance(p) { return Math.sqrt(p.x * p.x + p.y * p.y); }
class Counter {
  constructor(start) { this.value = start; }
  inc(step) { this.value = this.value + step; return this.value; }
}
var Direction;
(function (Direction) {
  Direction[Direction["North"] = 0] = "North";
  Direction[Direction["East"] = 1] = "East";
  Direction[Direction["South"] = 2] = "South";
  Direction[Direction["West"] = 3] = "West";
})(Direction || (Direction = {}));

function main() {
  const origin = { x: 0, y: 0 };
  const counter = new Counter(10);
  console.log(String(add(2, 3)));
  console.log(String(fib(10)));
  console.log(String(distance({ x: 3, y: 4 })));
  console.log(String(counter.inc(5)));
  const looseLeft = 1;
  const looseRight = "1";
  console.log(JSON.stringify({ a: 1, b: origin }));
  console.log(String(Direction.East));
  console.log(String(looseLeft == looseRight));
  console.log(String(typeof undefined));
}
main();

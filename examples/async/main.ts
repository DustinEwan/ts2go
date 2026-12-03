declare function print(value: string): void;
declare function queueMicrotask(callback: () => void): void;

async function delay(label: string, value: number): Promise<number> {
  print(label + ":start");
  const result = await Promise.resolve(value);
  print(label + ":end");
  return result;
}

const arrow = async (value: number): Promise<number> => await delay("arrow", value);

class Counter {
  value = 0;

  async tick(label: string): Promise<number> {
    this.value = this.value + 1;
    const v = await delay(label, this.value);
    return v + this.value;
  }
}

async function loop(): Promise<void> {
  for (let i = 0; i < 3; i = i + 1) {
    if (i === 2) break;
    await delay("loop" + String(i), i);
  }
  let n = 0;
  while (n < 2) {
    n = n + 1;
    if (n === 1) continue;
    await delay("while", n);
  }
}

async function switchLoop(): Promise<void> {
  switch (await Promise.resolve(1)) {
    case 1:
      for (let i = 0; i < 3; i = i + 1) {
        if (i === 1) break;
        print("sl" + String(i));
      }
      print("after-loop");
      break;
    default:
      print("default");
  }
}

async function fail(): Promise<number> {
  print("fail:start");
  await Promise.resolve(0);
  throw "boom";
}

async function compound(): Promise<string> {
  const parts = await delay("compound", 4) + 1;
  if ((await Promise.resolve(parts)) > 4) {
    return "big:" + String(parts);
  }
  return "small";
}

export {};

print("main:start");
const obj = { a: await Promise.resolve(1) };
print("obj:" + String(obj.a));
const first = delay("first", 1);
queueMicrotask(() => { print("micro"); });
const second = await first;
print("first:" + String(second));
const third = await arrow(2);
print("arrow:" + String(third));
const counter = new Counter();
counter.tick("method").then((v: number) => { print("method:" + String(v)); });
await loop();
print(await compound());
const and = (await Promise.resolve(true)) && (await delay("and", 6)) > 5;
print("and:" + String(and));
const pick = (await Promise.resolve(false)) ? await delay("ternary", 7) : await Promise.resolve(8);
print("pick:" + String(pick));
switch (await delay("switch", 9)) {
  case 9:
    await delay("case", 10);
    break;
  default:
    print("default");
}
await switchLoop();
fail().then(undefined, (reason: string) => { print("caught:" + reason); });
print("main:end");

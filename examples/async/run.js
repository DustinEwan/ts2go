async function delay(label, value) {
  console.log(label + ":start");
  const result = await Promise.resolve(value);
  console.log(label + ":end");
  return result;
}

const arrow = async (value) => await delay("arrow", value);

class Counter {
  value = 0;

  async tick(label) {
    this.value = this.value + 1;
    const v = await delay(label, this.value);
    return v + this.value;
  }
}

async function loop() {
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

async function switchLoop() {
  switch (await Promise.resolve(1)) {
    case 1:
      for (let i = 0; i < 3; i = i + 1) {
        if (i === 1) break;
        console.log("sl" + String(i));
      }
      console.log("after-loop");
      break;
    default:
      console.log("default");
  }
}

async function fail() {
  console.log("fail:start");
  await Promise.resolve(0);
  throw "boom";
}

async function compound() {
  const parts = await delay("compound", 4) + 1;
  if ((await Promise.resolve(parts)) > 4) {
    return "big:" + String(parts);
  }
  return "small";
}

void (async () => {
  console.log("main:start");
  const obj = { a: await Promise.resolve(1) };
  console.log("obj:" + String(obj.a));
  const first = delay("first", 1);
  queueMicrotask(() => { console.log("micro"); });
  const second = await first;
  console.log("first:" + String(second));
  const third = await arrow(2);
  console.log("arrow:" + String(third));
  const counter = new Counter();
  counter.tick("method").then((v) => { console.log("method:" + String(v)); });
  await loop();
  console.log(await compound());
  const and = (await Promise.resolve(true)) && (await delay("and", 6)) > 5;
  console.log("and:" + String(and));
  const pick = (await Promise.resolve(false)) ? await delay("ternary", 7) : await Promise.resolve(8);
  console.log("pick:" + String(pick));
  switch (await delay("switch", 9)) {
    case 9:
      await delay("case", 10);
      break;
    default:
      console.log("default");
  }
  await switchLoop();
  fail().then(undefined, (reason) => { console.log("caught:" + reason); });
  console.log("main:end");
})();

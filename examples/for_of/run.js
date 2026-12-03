function syncForOf() {
  const xs = [1, 2, 3];
  for (const x of xs) {
    console.log("array:" + String(x));
  }
  for (const ch of "ab") {
    console.log("string:" + ch);
  }
  for (const x of xs) {
    if (x === 2) { break; }
    console.log("break:" + String(x));
  }
}

async function asyncForOf() {
  for await (const x of [Promise.resolve(1), Promise.resolve(2)]) {
    console.log("for-await:" + String(x));
  }
  for (const x of [1, 2]) {
    await Promise.resolve(0);
    console.log("await-in-body:" + String(x));
  }
}

syncForOf();
asyncForOf().then(() => { console.log("done"); });

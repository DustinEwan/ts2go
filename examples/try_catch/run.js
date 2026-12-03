function syncTry(x) {
  try {
    console.log("sync:try:" + String(x));
    if (x === 0) throw "zero";
    if (x === 1) return "returned";
    console.log("sync:body");
  } catch (e) {
    console.log("sync:catch:" + String(e));
  } finally {
    console.log("sync:finally:" + String(x));
  }
  return "done:" + String(x);
}

function loopTry() {
  for (let i = 0; i < 4; i = i + 1) {
    try {
      if (i === 1) continue;
      if (i === 3) break;
      console.log("loop:" + String(i));
    } finally {
      console.log("loop-finally:" + String(i));
    }
  }
  return "loop-done";
}

async function asyncTry() {
  try {
    console.log("async:try");
    await Promise.resolve(1);
    throw "async-boom";
  } catch (e) {
    console.log("async:catch:" + String(e));
    await Promise.resolve(2);
  } finally {
    console.log("async:finally");
  }
  return "async-done";
}

async function asyncReturn() {
  try {
    await Promise.resolve(1);
    return "async-return";
  } finally {
    console.log("async-return-finally");
  }
}

console.log(syncTry(0));
console.log(syncTry(1));
console.log(syncTry(2));
console.log(loopTry());
asyncTry().then((v) => {
  console.log(v);
  return asyncReturn();
}).then((v) => { console.log(v); });

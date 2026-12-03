declare function print(value: string): void;

function syncTry(x: number): string {
  try {
    print("sync:try:" + String(x));
    if (x === 0) throw "zero";
    if (x === 1) return "returned";
    print("sync:body");
  } catch (e) {
    print("sync:catch:" + String(e));
  } finally {
    print("sync:finally:" + String(x));
  }
  return "done:" + String(x);
}

function loopTry(): string {
  for (let i = 0; i < 4; i = i + 1) {
    try {
      if (i === 1) continue;
      if (i === 3) break;
      print("loop:" + String(i));
    } finally {
      print("loop-finally:" + String(i));
    }
  }
  return "loop-done";
}

async function asyncTry(): Promise<string> {
  try {
    print("async:try");
    await Promise.resolve(1);
    throw "async-boom";
  } catch (e) {
    print("async:catch:" + String(e));
    await Promise.resolve(2);
  } finally {
    print("async:finally");
  }
  return "async-done";
}

async function asyncReturn(): Promise<string> {
  try {
    await Promise.resolve(1);
    return "async-return";
  } finally {
    print("async-return-finally");
  }
}

print(syncTry(0));
print(syncTry(1));
print(syncTry(2));
print(loopTry());
asyncTry().then((v: string) => {
  print(v);
  return asyncReturn();
}).then((v: string) => { print(v); });

declare function print(value: string): void;

function show(values: unknown[]): string {
  return "[" + values.join(",") + "]";
}

function main(): void {
  const nums = [3, 1, 2];
  print(String((nums as any).at(-1)));
  print(show(nums.slice().sort()));
  print(show(nums.slice().sort((a: number, b: number) => a - b)));

  const overlap = [1, 2, 3, 4, 5];
  print(show(overlap.copyWithin(2, 0)));

  const source = [1, 2, 3];
  print(show(source.splice(1, 1, 9)));
  print(show(source));
  print(show([1, 2, 3, 4].fill(7, 1, 3)));
  print(show([1, [2, [3]]].flat(2)));
  print(show([1, 2].flatMap((v: number) => [v, v * 10])));
  print(String((source as any).findLast((v: number) => v > 1)));
  print(String((source as any).findLastIndex((v: number) => v > 1)));

  const tagged = [1, 2, 3];
  let trace = "";
  const context = { tag: "T" };
  const tag = context.tag;
  (tagged as any).forEach(function (v: number, i: number) {
    trace = trace + tag + i + ":" + v + ";";
  }, context);
  print(trace);

  print(String([1, 2, 3].reduce((a: number, b: number) => a + b, 0)));
  print(String([1, 2, 3].reduceRight((a: any, b: number) => String(a) + b, "")));
}

main();

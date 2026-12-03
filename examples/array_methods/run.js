function show(values) {
  return "[" + values.join(",") + "]";
}

function main() {
  const nums = [3, 1, 2];
  console.log(String(nums.at(-1)));
  console.log(show(nums.slice().sort()));
  console.log(show(nums.slice().sort((a, b) => a - b)));

  const overlap = [1, 2, 3, 4, 5];
  console.log(show(overlap.copyWithin(2, 0)));

  const source = [1, 2, 3];
  console.log(show(source.splice(1, 1, 9)));
  console.log(show(source));
  console.log(show([1, 2, 3, 4].fill(7, 1, 3)));
  console.log(show([1, [2, [3]]].flat(2)));
  console.log(show([1, 2].flatMap((v) => [v, v * 10])));
  console.log(String(source.findLast((v) => v > 1)));
  console.log(String(source.findLastIndex((v) => v > 1)));

  const tagged = [1, 2, 3];
  let trace = "";
  const context = { tag: "T" };
  const tag = context.tag;
  tagged.forEach(function (v, i) {
    trace = trace + tag + i + ":" + v + ";";
  }, context);
  console.log(trace);

  console.log(String([1, 2, 3].reduce((a, b) => a + b, 0)));
  console.log(String([1, 2, 3].reduceRight((a, b) => String(a) + b, "")));
}

main();

function show(name, value) { console.log(name + ": " + String(value)); }
function main() {
  const looseLeft = 0;
  const looseRight = false;
  show("add", 1 + "2");
  show("loose", looseLeft == looseRight);
  show("shift", -1 >>> 1);
  show("mod", -7 % 3);
  show("zero", 1 / 0);
  show("obj", JSON.stringify({ 2: "b", 1: "a", z: undefined }));
  show("ternary", true ? "yes" : "no");
  show("and", 0 && 7);
  show("isArray", Array.isArray([1, 2]));
  show("abs", Math.abs(-3));
}
main();

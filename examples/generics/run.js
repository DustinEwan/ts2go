function identity(value) { return value; }
function mapValues(values, fn) {
  const result = [];
  for (let i = 0; i < values.length; i = i + 1) result[i] = fn(values[i]);
  return result;
}
function main() {
  console.log(String(identity(42)));
  console.log(String(identity("generic")));
  console.log(JSON.stringify(mapValues([1, 2, 3], (x) => String(x * x))));
}
main();

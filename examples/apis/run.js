function main() {
  console.log("out");
  console.error("err");
  console.log(String.fromCharCode(65, 66));
  const holder = JSON.parse('{"value":1}', (_key, value) => typeof value === "number" ? value + 1 : value);
  console.log(String(holder.value));
  const rawTemplate = { raw: ["a", "b"] };
  console.log(String.raw(rawTemplate, 1));
  const extraRawTemplate = { raw: ["x", "y"] };
  console.log(String.raw(extraRawTemplate, 1, 2, 3));
  const toChars = String.fromCharCode;
  console.log(toChars(0xd800, 0x1f600, 65));
}
main();

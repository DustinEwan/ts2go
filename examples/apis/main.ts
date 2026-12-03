declare function print(value: string): void;
declare const console: {
  log(...values: unknown[]): void;
  error(...values: unknown[]): void;
};

function main(): void {
  console.log("out");
  console.error("err");
  print(String.fromCharCode(65, 66));
  const holder: { value: number } = JSON.parse('{"value":1}', (_key: string, value: unknown) => {
    return typeof value === "number" ? value + 1 : value;
  });
  print(String(holder.value));
  const rawTemplate: any = { raw: ["a", "b"] };
  print(String.raw(rawTemplate, 1));
  const extraRawTemplate: any = { raw: ["x", "y"] };
  print(String.raw(extraRawTemplate, 1, 2, 3));
  const toChars: (...codes: number[]) => string = String.fromCharCode;
  print(toChars(0xd800, 0x1f600, 65));
}

main();

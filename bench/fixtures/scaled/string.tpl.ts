declare function print(value: string): void;
const ITERATIONS: number = {{ITERATIONS}};

function main(): void {
  const base = "abcdefghij";
  let checksum = 0;
  for (let i = 0; i < ITERATIONS; i = i + 1) {
    let text = base.replace("cd", "XY");
    text = text.padStart(14, "0" + String(i % 10));
    const chars = text.split("");
    if (chars.length > 0) {
      checksum = checksum + text.charCodeAt(i % text.length);
      checksum = checksum + chars[i % chars.length].charCodeAt(0);
    }
    checksum = checksum + chars.join("").length;
    checksum = checksum % 1000000007;
  }
  print(String(checksum));
}

main();

declare function print(value: string): void;

function units(value: string): string {
  return value.split("").map((ch: string) => String(ch.charCodeAt(0))).join(",");
}

function main(): void {
  const text = "a\ud83d\udca9b";
  print(units((text as any).at(-1)));
  print(units((text as any).at(-3)));
  print(String(text.codePointAt(1)));
  print(String(text.codePointAt(2)));
  print(units(text.replace("b", "[$&|$`|$']")));
  print(String("abcd".substring(1, undefined)));
  print(String("abc".lastIndexOf("", 5)));
  print(String("ab".repeat(NaN)));
  print(units("abc".padStart(8, "01")));
  print(units("abc".padEnd(7, "\ud83d\ude00x")));
  print(String("abc".padStart(3, "x")));
  const lone = String.fromCharCode(0xd800) + "Z";
  const replacement = "$&" + String.fromCharCode(0xdc00);
  print(units(lone.replace("Z", replacement)));
}

main();

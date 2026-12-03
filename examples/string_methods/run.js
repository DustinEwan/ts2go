function units(value) {
  return value.split("").map((ch) => String(ch.charCodeAt(0))).join(",");
}

function main() {
  const text = "a\ud83d\udca9b";
  console.log(units(text.at(-1)));
  console.log(units(text.at(-3)));
  console.log(String(text.codePointAt(1)));
  console.log(String(text.codePointAt(2)));
  console.log(units(text.replace("b", "[$&|$`|$']")));
  console.log(String("abcd".substring(1, undefined)));
  console.log(String("abc".lastIndexOf("", 5)));
  console.log(String("ab".repeat(NaN)));
  console.log(units("abc".padStart(8, "01")));
  console.log(units("abc".padEnd(7, "\ud83d\ude00x")));
  console.log(String("abc".padStart(3, "x")));
  const lone = String.fromCharCode(0xd800) + "Z";
  const replacement = "$&" + String.fromCharCode(0xdc00);
  console.log(units(lone.replace("Z", replacement)));
}

main();

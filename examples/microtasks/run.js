function main() {
  console.log("a");
  queueMicrotask(() => { console.log("b"); });
  queueMicrotask(() => { console.log("c"); });
  console.log("d");
}
main();

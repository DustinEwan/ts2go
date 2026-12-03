function main() {
  console.log("sync-a");
  Promise.resolve(1)
    .then((value) => { console.log("then1:" + String(value)); return value + 1; })
    .then((value) => { console.log("then2:" + String(value)); });
  console.log("sync-b");
}
main();

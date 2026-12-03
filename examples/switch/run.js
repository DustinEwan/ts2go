function describe(value) {
  switch (value) {
    case 1:
      console.log("one");
    case 2:
      console.log("two");
      break;
    default:
      console.log("other");
  }
}
function main() { describe(1); describe(2); describe(3); }
main();

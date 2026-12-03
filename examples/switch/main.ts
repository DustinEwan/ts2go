declare function print(value: string): void;

function describe(value: number): void {
  switch (value) {
    case 1:
      print("one");
    case 2:
      print("two");
      break;
    default:
      print("other");
  }
}

function main(): void {
  describe(1);
  describe(2);
  describe(3);
}

main();

class Base {
  greet(): string {
    return "hi";
  }
}
class Derived extends Base {}
const d = new Derived();
console.log(d.greet());

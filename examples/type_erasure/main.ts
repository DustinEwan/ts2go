declare function print(value: string): void;

type Maybe<T> = T | undefined;
type Box<T> = { value: T };
type Flags<T> = { readonly [K in keyof T]: boolean };

const value: Maybe<number> = 1;
const box: Box<number> = { value: 2 };
const flags: Flags<Box<number>> = { value: true };
const thenable: PromiseLike<number> = {
  then: function(onfulfilled: any): any {
    onfulfilled(7);
  }
};

async function main(): Promise<void> {
  print("maybe:" + String(value));
  print("box:" + String(box.value));
  print("flags:" + String(flags.value));
  print("thenable:" + String(await thenable));
}

main().then(() => { print("done"); });

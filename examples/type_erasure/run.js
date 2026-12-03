const value = 1;
const box = { value: 2 };
const flags = { value: true };
const thenable = {
  then: function(onfulfilled) {
    onfulfilled(7);
  }
};

async function main() {
  console.log("maybe:" + String(value));
  console.log("box:" + String(box.value));
  console.log("flags:" + String(flags.value));
  console.log("thenable:" + String(await thenable));
}

main().then(() => { console.log("done"); });

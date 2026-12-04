// Exercises command registration, argument handling and notification.
export function Greet(args: string): void {
  const name: string = args.trim();
  if (name === "") {
    __ts2goHost_notify("usage: greet <name>", "warning");
    return;
  }
  console.log("hello " + name);
  __ts2goHost_notify("greeted " + name, "info");
}


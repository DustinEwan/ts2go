// Node oracle for the generic coverage fixture. Host calls are stubbed with
// deterministic values so the same TypeScript source can run without a host.
globalThis.__ts2goHost_registerCommand = (name, description) => console.log("cmd:" + name + ":" + description);
globalThis.__ts2goHost_notify = (message, kind) => console.log("notify:" + kind + ":" + message);
const api = await import("./main.ts");
api.Greet("world");

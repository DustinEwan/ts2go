// Self-register the module hooks before the runner's module graph is resolved,
// matching microPi's node-cli.mjs. Keeping registration out of process.execArgv
// also means a child Node process started by a fixture inherits no loader flags.
import "./register-hooks.mjs";
await import("./runner.mjs");

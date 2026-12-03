# TypeScript compiler API bridge

This directory pins the TypeScript version used by `ts2go`. It is a build-time dependency only; generated binaries do not use Node.js.

The Go compiler invokes `node tools/tsapi/bridge.js` and communicates through stdin/stdout JSON.

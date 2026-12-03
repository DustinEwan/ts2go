// Long-lived Node sidecar for benchmark runs. microPi keeps one Node process
// per extension generation and exchanges framed JSON over a private socket;
// this runner keeps that shape without the Pi SDK's tool/command surface.
import net from "node:net";
import { runCase } from "./loader.mjs";
import { encodeEnvelope, FrameDecoder } from "./protocol.mjs";

const socketPath = process.env.BENCH_SOCKET;
if (!socketPath) {
  process.stderr.write("ts2go-nodebench: BENCH_SOCKET is required\n");
  process.exit(1);
}

const socket = net.createConnection(socketPath);
const decoder = new FrameDecoder();
let ready = false;
let closing = false;
let queue = Promise.resolve();

function send(envelope) {
  if (socket.destroyed) return;
  socket.write(encodeEnvelope(envelope));
}

function respond(id, response) {
  send({ type: "response", id, response });
}

async function handleRequest(envelope) {
  const { id, request } = envelope;
  if (!request) {
    respond(id, { error: "missing request" });
    return;
  }
  if (request.method === "shutdown") {
    respond(id, {});
    closing = true;
    socket.end();
    return;
  }
  if (request.method !== "run") {
    respond(id, { error: `unknown method: ${request.method}` });
    return;
  }
  if (!ready) {
    respond(id, { error: "not ready" });
    return;
  }
  if (!request.entry) {
    respond(id, { error: "missing entry" });
    return;
  }
  try {
    const result = await runCase(request.entry);
    respond(id, result);
  } catch (error) {
    respond(id, {
      error: error?.message || String(error),
      exitCode: 1,
      stdout: "",
      stderr: "",
    });
  }
}

socket.on("data", (chunk) => {
  let frames;
  try {
    frames = decoder.push(chunk);
  } catch (error) {
    process.stderr.write(`ts2go-nodebench: bad frame: ${error.message}\n`);
    socket.destroy();
    process.exit(1);
  }
  for (const envelope of frames) {
    if (envelope.type === "ready") {
      ready = true;
      continue;
    }
    if (envelope.type !== "request") continue;
    queue = queue.then(() => handleRequest(envelope)).catch((error) => {
      respond(envelope.id, { error: error?.message || String(error), exitCode: 1 });
    });
  }
});

socket.on("error", (error) => {
  if (!closing) process.stderr.write(`ts2go-nodebench: socket error: ${error.message}\n`);
});

socket.on("close", () => {
  if (!closing) process.exitCode = 1;
});

socket.on("connect", () => {
  send({ type: "register", register: { name: "ts2go-nodebench", version: "1" } });
});

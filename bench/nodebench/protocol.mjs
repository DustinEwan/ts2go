// Framing mirrors microPi's Go host protocol: 4-byte big-endian length prefix
// followed by one JSON envelope. The benchmark uses a much smaller envelope
// shape, but the wire framing and frame cap are identical.
export const MAX_FRAME_SIZE = 128 * 1024 * 1024;

export function encodeEnvelope(envelope) {
  const body = Buffer.from(JSON.stringify(envelope), "utf8");
  if (body.length > MAX_FRAME_SIZE) throw new Error(`frame too large: ${body.length} bytes`);
  const header = Buffer.alloc(4);
  header.writeUInt32BE(body.length, 0);
  return Buffer.concat([header, body]);
}

export class FrameDecoder {
  constructor() {
    this.pending = Buffer.alloc(0);
  }

  push(chunk) {
    this.pending = this.pending.length === 0 ? chunk : Buffer.concat([this.pending, chunk]);
    const frames = [];
    while (this.pending.length >= 4) {
      const size = this.pending.readUInt32BE(0);
      if (size > MAX_FRAME_SIZE) throw new Error(`frame too large: ${size} bytes`);
      if (this.pending.length < 4 + size) break;
      const body = this.pending.subarray(4, 4 + size);
      this.pending = this.pending.subarray(4 + size);
      frames.push(JSON.parse(body.toString("utf8")));
    }
    return frames;
  }
}

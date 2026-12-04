// Exercises custom message construction and round-tripping through JSON.
interface CustomEntry {
  type: string;
  customType: string;
  payload: { text: string; count: number };
}

export function RegisterCustom(): void {
  __ts2goHost_registerCommand("custom", "Emit a custom entry");
}

export function MakeEntry(text: string, count: number): CustomEntry {
  return {
    type: "custom",
    customType: "counter",
    payload: { text: text, count: count },
  };
}

export function EncodeEntry(entry: CustomEntry): string {
  return JSON.stringify(entry);
}

export function DecodeEntry(raw: string): CustomEntry {
  return JSON.parse(raw) as CustomEntry;
}

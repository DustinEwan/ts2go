// Exercises MCP-style helper registration and payload validation.
interface Helper {
  name: string;
  description: string;
}

export function RegisterHelpers(): void {
  __ts2goHost_registerCommand("helpers", "List MCP helpers");
}

export function ValidatePayload(payload: string): boolean {
  if (payload.length === 0) return false;
  const parsed = JSON.parse(payload) as { ok?: boolean };
  return parsed.ok === true;
}

export function Describe(helper: Helper): string {
  return helper.name + ": " + helper.description;
}

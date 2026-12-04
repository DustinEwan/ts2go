// Exercises event handlers and event-scoped notifications.
export function RegisterEvents(): void {
  __ts2goHost_registerCommand("events", "Report event counts");
}

export function OnStart(): void {
  __ts2goHost_notify("start " + String(__ts2goHost_now()), "info");
}

export function OnMessage(text: string): void {
  if (text.length === 0) return;
  console.log("message-length=" + String(text.length));
}

export function OnEnd(startMs: number): void {
  const elapsed = __ts2goHost_now() - startMs;
  __ts2goHost_notify("elapsed=" + String(elapsed), "info");
}

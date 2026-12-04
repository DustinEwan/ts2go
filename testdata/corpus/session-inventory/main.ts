// Exercises session state and inventory callbacks.
interface Session {
  name: string;
  path: string;
}

export function RegisterSession(): void {
  __ts2goHost_registerCommand("sessions", "List sessions");
}

export function CurrentSession(): Session {
  return { name: "current", path: "/sessions/current" };
}

export function ListSessions(sessions: Session[]): string {
  const names: string[] = [];
  for (let i = 0; i < sessions.length; i = i + 1) {
    names.push(sessions[i].name);
  }
  return names.join(",");
}

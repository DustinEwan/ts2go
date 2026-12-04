// Exercises custom UI widgets and notification surfaces.
export function RegisterUI(): void {
  __ts2goHost_registerCommand("ui", "Render a widget");
}

export function RenderLines(lines: string[]): string {
  let width = 0;
  for (let i = 0; i < lines.length; i = i + 1) {
    if (lines[i].length > width) width = lines[i].length;
  }
  const border = "-".repeat(width);
  console.log(border);
  for (let i = 0; i < lines.length; i = i + 1) {
    console.log(lines[i]);
  }
  console.log(border);
  return border;
}

export function Notify(text: string): void {
  __ts2goHost_notify(text, "info");
}

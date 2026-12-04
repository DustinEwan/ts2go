// Exercises tool registration and structured result construction.
interface ToolResult {
  content: Array<{ type: string; text: string }>;
  details: { total: number };
}

function makeResult(text: string, total: number): ToolResult {
  return {
    content: [{ type: "text", text: text }],
    details: { total: total },
  };
}

export function RegisterTools(): void {
  __ts2goHost_registerCommand("total", "Sum a list of numbers");
}

export function Total(values: number[]): ToolResult {
  let sum = 0;
  for (let i = 0; i < values.length; i = i + 1) {
    sum = sum + values[i];
  }
  console.log("total=" + String(sum));
  return makeResult("sum=" + String(sum), sum);
}

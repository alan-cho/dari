import type { Message } from "../../shared/api.ts";

const chartTools = ["bars", "place_order"];
const symbolPattern = /^[A-Z.]{1,10}$/;

export function validSymbol(symbol: string): boolean {
  return symbolPattern.test(symbol);
}

export function latestChartSymbol(messages: Message[]): string | undefined {
  const symbols = messages.flatMap((message) =>
    message.blocks.flatMap((block) => (block.type === "tool_use" && chartTools.includes(block.name) ? symbolOf(block.input) : [])),
  );
  return symbols.at(-1);
}

function symbolOf(input: unknown): string[] {
  const symbol = (input as { symbol?: unknown } | null)?.symbol;
  if (typeof symbol !== "string" || symbol.trim() === "") {
    return [];
  }
  return [symbol.trim().toUpperCase()];
}

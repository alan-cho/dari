import type { Block, Message, Order, ToolResultBlock, ToolUseBlock } from "../../shared/api.ts";

export type ToolCard = {
  id: string;
  name: string;
  summary: string;
  input: unknown;
  output: string;
  warning: string | undefined;
  isError: boolean;
};

type Summarize = (input: Record<string, unknown>, output: string) => string | undefined;

const emptyOutput = "(no output)";
const barsLine = /^wrote (\d+) bars to (?:.*\/)?([A-Z.]+)_(\w+)_(\d{4})(\d{2})(\d{2})_(\d{4})(\d{2})(\d{2})\.csv/;
const jsonTools = ["quote", "account", "place_order", "cancel_order"];

const summaries: Record<string, Summarize> = {
  bash: summarizeBash,
  bars: summarizeBars,
  quote: (_input, output) => {
    const quote = parseJSON<{ symbol: string; bid: number; ask: number }>(output);
    return quote && `${quote.symbol} bid ${quote.bid} ask ${quote.ask}`;
  },
  account: (_input, output) => {
    const account = parseJSON<{ equity: number; cash: number; positions: unknown[] }>(output);
    return account && `equity ${dollars(account.equity)}, cash ${dollars(account.cash)}, ${plural(account.positions.length, "position")}`;
  },
  place_order: (_input, output) => {
    const order = parseJSON<Order>(output);
    if (!order) {
      return undefined;
    }
    const limit = order.type === "limit" && order.limit_price !== undefined ? ` ${order.limit_price}` : "";
    const fill = order.filled_avg_price !== undefined && order.filled_qty > 0 ? ` @ ${order.filled_avg_price.toFixed(2)}` : "";
    return `${order.side} ${order.qty} ${order.symbol} ${order.type}${limit} → ${order.status}${fill}`;
  },
  cancel_order: (_input, output) => {
    const order = parseJSON<Order>(output);
    return order && `cancel ${order.symbol} ${order.side} ${order.qty} → ${order.status}`;
  },
};

export function toolCards(messages: Message[]): ToolCard[] {
  const results = new Map<string, ToolResultBlock>();
  for (const block of messages.flatMap((message) => message.blocks)) {
    if (block.type === "tool_result") {
      results.set(block.tool_use_id, block);
    }
  }
  return messages.flatMap((message) => message.blocks.filter(isToolUse)).map((use) => toolCard(use, results.get(use.id)));
}

function isToolUse(block: Block): block is ToolUseBlock {
  return block.type === "tool_use";
}

function toolCard(use: ToolUseBlock, result: ToolResultBlock | undefined): ToolCard {
  const output = result?.content ?? "";
  const isError = result?.is_error ?? false;
  const [first = "", ...rest] = output.split("\n");
  const split = jsonTools.includes(use.name) && !isError;
  const body = split ? first : output;
  const warning = split && rest.join("\n").trim() !== "" ? rest.join("\n").trim() : undefined;
  const input = (use.input ?? {}) as Record<string, unknown>;
  const summary = (isError ? undefined : summaries[use.name]?.(input, body)) ?? fallbackSummary(use, input, output, isError);
  return { id: use.id, name: use.name, summary, input: use.input, output, warning, isError };
}

function fallbackSummary(use: ToolUseBlock, input: Record<string, unknown>, output: string, isError: boolean): string {
  if (use.name === "bash" && typeof input.command === "string") {
    return summarizeBash(input, output) ?? `$ ${input.command}`;
  }
  if (isError || output !== "") {
    return firstLine(output);
  }
  return `${use.name} ${JSON.stringify(use.input)}`;
}

function summarizeBash(input: Record<string, unknown>, output: string): string | undefined {
  if (typeof input.command !== "string") {
    return undefined;
  }
  const [status = "", ...rest] = output.split("\n");
  const exit = /^exit code: (\d+)$/.exec(status);
  if (!exit) {
    return `$ ${input.command} → ${firstLine(output)}`;
  }
  const shown = rest.find((line) => line.trim() !== "");
  return `$ ${input.command} → exit ${exit[1]}${shown === undefined ? "" : ` · ${shown}`}`;
}

function summarizeBars(_input: Record<string, unknown>, output: string): string | undefined {
  const match = barsLine.exec(output);
  if (!match) {
    return undefined;
  }
  const [, count, symbol, timeframe, sy, sm, sd, ey, em, ed] = match;
  const truncated = output.includes("\ntruncated at") ? " (truncated)" : "";
  return `${symbol} ${timeframe} ${sy}-${sm}-${sd}…${ey}-${em}-${ed} → ${count} bars${truncated}`;
}

function parseJSON<T>(text: string): T | undefined {
  try {
    const parsed = JSON.parse(text) as unknown;
    return typeof parsed === "object" && parsed !== null ? (parsed as T) : undefined;
  } catch {
    return undefined;
  }
}

function firstLine(text: string): string {
  const line = text.split("\n").find((candidate) => candidate.trim() !== "");
  return line ?? emptyOutput;
}

function dollars(value: number): string {
  return value.toLocaleString("en-US", { style: "currency", currency: "USD" });
}

function plural(count: number, noun: string): string {
  return `${count} ${noun}${count === 1 ? "" : "s"}`;
}

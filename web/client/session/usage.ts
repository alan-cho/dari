import type { Usage } from "../../shared/api.ts";

export function total(usage: Usage): number {
  return usage.prompt + usage.output;
}

export function messageInput(turn: Usage, previousTotal: number): number {
  return total(turn) - previousTotal - turn.output;
}

export function formatUsage(input: number, output: number, total: number): string {
  return `[input ${groupDigits(input)} · output ${groupDigits(output)} | total ${groupDigits(total)}]`;
}

export function groupDigits(n: number): string {
  return n.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
}

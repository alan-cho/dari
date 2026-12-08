import type { Timeframe } from "../../shared/api.ts";

export const ranges = ["1D", "5D", "1M", "3M", "6M", "1Y", "5Y"] as const;

export type Range = (typeof ranges)[number];

type RangeSpec = {
  defaultTimeframe: Timeframe;
  allowed: Timeframe[];
  windowDays: number;
};

export const rangeSpecs: Record<Range, RangeSpec> = {
  "1D": { defaultTimeframe: "5Min", allowed: ["1Min", "5Min", "15Min"], windowDays: 1 },
  "5D": { defaultTimeframe: "15Min", allowed: ["5Min", "15Min", "1Hour"], windowDays: 7 },
  "1M": { defaultTimeframe: "1Hour", allowed: ["15Min", "1Hour", "1Day"], windowDays: 31 },
  "3M": { defaultTimeframe: "1Day", allowed: ["1Hour", "1Day"], windowDays: 92 },
  "6M": { defaultTimeframe: "1Day", allowed: ["1Day"], windowDays: 183 },
  "1Y": { defaultTimeframe: "1Day", allowed: ["1Day"], windowDays: 366 },
  "5Y": { defaultTimeframe: "1Day", allowed: ["1Day"], windowDays: 1827 },
};

export const warmupDays: Record<Timeframe, number> = { "1Min": 3, "5Min": 7, "15Min": 18, "1Hour": 66, "1Day": 450 };

const longWeekendDays = 4;
const secondsPerDay = 86400;

export function isRange(value: unknown): value is Range {
  return (ranges as readonly unknown[]).includes(value);
}

export function rangeTimeframe(range: Range, timeframe: Timeframe | undefined): Timeframe {
  const spec = rangeSpecs[range];
  return timeframe !== undefined && spec.allowed.includes(timeframe) ? timeframe : spec.defaultTimeframe;
}

export function rangeRequest(range: Range, timeframe: Timeframe): { timeframe: Timeframe; days: number } {
  const chosen = rangeTimeframe(range, timeframe);
  return { timeframe: chosen, days: rangeSpecs[range].windowDays + warmupDays[chosen] + longWeekendDays };
}

export function visibleWindow(range: Range, lastBarTime: number): { from: number; to: number } {
  return { from: lastBarTime - rangeSpecs[range].windowDays * secondsPerDay, to: lastBarTime };
}

const rightMarginShare = 0.1;
const minRightMarginBars = 3;

export function logicalWindow(times: number[], window: { from: number; to: number }): { from: number; to: number } | undefined {
  if (times.length === 0) {
    return undefined;
  }
  const last = times.length - 1;
  const first = Math.max(0, times.findIndex((time) => time >= window.from));
  const margin = Math.max(minRightMarginBars, Math.ceil((last - first) * rightMarginShare));
  return { from: first, to: last + margin };
}

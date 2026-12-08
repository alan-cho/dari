import type { Timeframe } from "../../shared/api.ts";
import { addIndicator, validIndicator, type Indicator } from "../market/indicators.ts";
import { isRange, rangeTimeframe, type Range } from "../market/ranges.ts";
import { validSymbol } from "../market/symbol.ts";

export const chartKinds = ["candles", "line"] as const;

export type ChartKind = (typeof chartKinds)[number];

export type ChartView = {
  symbol: string;
  range: Range;
  timeframe: Timeframe;
  kind: ChartKind;
  indicators: Indicator[];
};

export const chartViewKey = "dari.chart";

export const defaultChartView: ChartView = { symbol: "", range: "1Y", timeframe: "1Day", kind: "candles", indicators: [] };

export function chooseView(view: ChartView, change: Partial<ChartView>): ChartView {
  const range = change.range ?? view.range;
  const wantedTimeframe = change.timeframe ?? (change.range === undefined ? view.timeframe : undefined);
  return { ...view, ...change, range, timeframe: rangeTimeframe(range, wantedTimeframe) };
}

export function needsReload(before: ChartView, after: ChartView): boolean {
  return before.symbol !== after.symbol || before.range !== after.range || before.timeframe !== after.timeframe;
}

export function parseChartView(raw: string | null): ChartView {
  if (raw === null) {
    return defaultChartView;
  }
  let parsed: Partial<Record<keyof ChartView, unknown>>;
  try {
    parsed = (JSON.parse(raw) ?? {}) as typeof parsed;
  } catch {
    return defaultChartView;
  }
  if (typeof parsed !== "object") {
    return defaultChartView;
  }
  const range = isRange(parsed.range) ? parsed.range : defaultChartView.range;
  const indicators = Array.isArray(parsed.indicators) ? parsed.indicators.filter(validIndicator).reduce<Indicator[]>(addIndicator, []) : [];
  return {
    symbol: typeof parsed.symbol === "string" && validSymbol(parsed.symbol) ? parsed.symbol : "",
    range,
    timeframe: rangeTimeframe(range, parsed.timeframe as Timeframe | undefined),
    kind: (chartKinds as readonly unknown[]).includes(parsed.kind) ? (parsed.kind as ChartKind) : defaultChartView.kind,
    indicators,
  };
}

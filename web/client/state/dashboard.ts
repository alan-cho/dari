import type { BarsResponse, OrderView } from "../../shared/api.ts";
import { getAccount, getAssets, getBars, getOrders, getSettings } from "../api/send.ts";
import { rangeRequest } from "../market/ranges.ts";
import type { ChartData, DashboardData } from "./app.ts";
import type { ChartView } from "./chartView.ts";
import { idle, loaded, loadFailed, type Loadable } from "./loadable.ts";

export type StatusLine = {
  text: string;
  kind: "muted" | "error";
};

export async function loadAccount(): Promise<Partial<DashboardData>> {
  try {
    return { account: loaded(await getAccount()), accountLoadedAt: Date.now() };
  } catch (error) {
    return { account: loadFailed(error), accountLoadedAt: undefined };
  }
}

export async function loadSettingsInfo(): Promise<Partial<DashboardData>> {
  try {
    return { settings: loaded(await getSettings()) };
  } catch (error) {
    return { settings: loadFailed(error) };
  }
}

export async function loadAssets(): Promise<Partial<DashboardData>> {
  try {
    return { assets: loaded(await getAssets()) };
  } catch (error) {
    return { assets: loadFailed(error) };
  }
}

export async function loadChart(chart: ChartView): Promise<ChartData> {
  if (chart.symbol === "") {
    return { bars: idle, orders: await loadOrders(undefined, undefined) };
  }
  const request = rangeRequest(chart.range, chart.timeframe);
  let bars: BarsResponse;
  try {
    bars = await getBars(chart.symbol, request.timeframe, request.days);
  } catch (error) {
    return { bars: loadFailed(error), orders: await loadOrders(chart.symbol, undefined) };
  }
  return { bars: loaded(bars), orders: await loadOrders(chart.symbol, bars.start) };
}

async function loadOrders(symbol: string | undefined, since: string | undefined): Promise<Loadable<OrderView>> {
  try {
    return loaded(await getOrders(symbol, since));
  } catch (error) {
    return loadFailed(error);
  }
}

export function chartStatus(bars: Loadable<BarsResponse>, orders: Loadable<OrderView>): StatusLine {
  switch (bars.status) {
    case "idle":
      return { text: "enter a symbol to chart it", kind: "muted" };
    case "error":
      return { text: bars.message, kind: "error" };
    case "ok": {
      const notes = [`${bars.value.symbol} ${bars.value.timeframe}, ${bars.value.bars.length} bars`];
      if (bars.value.truncated) {
        notes.push("truncated at the row limit");
      }
      if (bars.value.iex_from !== undefined) {
        notes.push("last 15 min and live: IEX only");
      }
      if (orders.status === "error") {
        notes.push("orders unavailable, no fills drawn");
      }
      return { text: notes.join(" · "), kind: "muted" };
    }
  }
}

export function emptyChartMessage(bars: Loadable<BarsResponse>): string | undefined {
  switch (bars.status) {
    case "idle":
      return "pick a symbol to chart it";
    case "error":
      return `no chart: ${bars.message}`;
    case "ok":
      return bars.value.bars.length === 0 ? `no ${bars.value.timeframe} bars for ${bars.value.symbol} in this range; try a longer range or another timeframe` : undefined;
  }
}

export function orderNotes(view: OrderView): string[] {
  const notes: string[] = [];
  if (view.truncated) {
    notes.push("only the latest 500 orders are shown");
  }
  if (view.skipped > 0) {
    notes.push(`${view.skipped} unreadable order log lines skipped`);
  }
  return notes;
}

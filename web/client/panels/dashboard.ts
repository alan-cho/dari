import { timeframes, type BarsResponse, type OrderView, type Timeframe } from "../../shared/api.ts";
import { getAccount, getBars, getOrders } from "../api/send.ts";
import { candles, toSeconds, volumes } from "../market/candles.ts";
import { fillMarkers } from "../market/markers.ts";
import { orderRows } from "../market/orders.ts";
import { renderAccount, renderMessage, renderOrders } from "./account.ts";
import { createPriceChart } from "./chart.ts";

export type DashboardElements = {
  form: HTMLFormElement;
  symbol: HTMLInputElement;
  timeframe: HTMLSelectElement;
  chart: HTMLElement;
  readout: HTMLElement;
  status: HTMLElement;
  account: HTMLElement;
  orders: HTMLElement;
};

export type Dashboard = {
  refresh(): Promise<void>;
  follow(symbol: string | undefined): void;
};

export function createDashboard(elements: DashboardElements): Dashboard {
  const chart = createPriceChart(elements.chart, elements.readout);
  elements.timeframe.replaceChildren(...timeframes.map((timeframe) => new Option(timeframe, timeframe, timeframe === "1Day", timeframe === "1Day")));
  const refresh = async () => {
    const symbol = elements.symbol.value.trim().toUpperCase();
    elements.symbol.value = symbol;
    await Promise.all([refreshAccount(elements.account), refreshChart(elements, chart, symbol, elements.timeframe.value as Timeframe)]);
  };
  elements.form.addEventListener("submit", (event) => {
    event.preventDefault();
    void refresh();
  });
  elements.timeframe.addEventListener("change", () => void refresh());
  return {
    refresh,
    follow: (symbol) => {
      if (symbol !== undefined) {
        elements.symbol.value = symbol;
      }
    },
  };
}

async function refreshAccount(element: HTMLElement): Promise<void> {
  try {
    renderAccount(element, await getAccount());
  } catch (error) {
    renderMessage(element, messageOf(error), "error");
  }
}

async function refreshChart(elements: DashboardElements, chart: ReturnType<typeof createPriceChart>, symbol: string, timeframe: Timeframe): Promise<void> {
  if (symbol === "") {
    chart.clear();
    showStatus(elements.status, "enter a symbol to chart it", "muted");
    await refreshOrders(elements, undefined, undefined);
    return;
  }
  let bars: BarsResponse;
  try {
    bars = await getBars(symbol, timeframe);
  } catch (error) {
    chart.clear();
    showStatus(elements.status, messageOf(error), "error");
    await refreshOrders(elements, symbol, undefined);
    return;
  }
  const view = await refreshOrders(elements, symbol, bars.start);
  const markers = view === undefined ? [] : fillMarkers(view.orders, candles(bars.bars).map((candle) => candle.time), toSeconds(bars.end));
  chart.show(candles(bars.bars), volumes(bars.bars), markers);
  showStatus(elements.status, chartStatus(bars, view), "muted");
}

async function refreshOrders(elements: DashboardElements, symbol: string | undefined, since: string | undefined): Promise<OrderView | undefined> {
  try {
    const view = await getOrders(symbol, since);
    renderOrders(elements.orders, orderRows(view), orderNotes(view));
    return view;
  } catch (error) {
    renderMessage(elements.orders, `orders: ${messageOf(error)}`, "error");
    return undefined;
  }
}

function showStatus(element: HTMLElement, text: string, kind: "muted" | "error"): void {
  element.className = kind;
  element.textContent = text;
}

function chartStatus(bars: BarsResponse, view: OrderView | undefined): string {
  const notes = [`${bars.symbol} ${bars.timeframe}, ${bars.bars.length} bars`];
  if (bars.truncated) {
    notes.push("truncated at the row limit");
  }
  if (view === undefined) {
    notes.push("orders unavailable, no fills drawn");
  }
  return notes.join(" · ");
}

function orderNotes(view: OrderView): string[] {
  const notes: string[] = [];
  if (view.truncated) {
    notes.push("only the latest 500 orders are shown");
  }
  if (view.skipped > 0) {
    notes.push(`${view.skipped} unreadable order log lines skipped`);
  }
  return notes;
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

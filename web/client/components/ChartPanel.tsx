import { useEffect, useRef, useState } from "preact/hooks";
import type { BarsResponse, OrderView, Timeframe } from "../../shared/api.ts";
import { candles, toSeconds, volumes } from "../market/candles.ts";
import { fillMarkers } from "../market/markers.ts";
import { createPriceChart, type PriceChart } from "../panels/chart.ts";
import { rangeSpecs } from "../market/ranges.ts";
import type { ChartView } from "../state/chartView.ts";
import { chartStatus } from "../state/dashboard.ts";
import type { Loadable } from "../state/loadable.ts";

type Props = {
  chart: ChartView;
  bars: Loadable<BarsResponse>;
  orders: Loadable<OrderView>;
  visible: boolean;
  onChoose: (change: Partial<ChartView>) => void;
};

export function ChartPanel({ chart, bars, orders, visible, onChoose }: Props) {
  const [symbol, setSymbol] = useState(chart.symbol);
  const container = useRef<HTMLDivElement>(null);
  const readout = useRef<HTMLPreElement>(null);
  const priceChart = useRef<PriceChart | undefined>(undefined);
  useEffect(() => setSymbol(chart.symbol), [chart.symbol]);
  useEffect(() => {
    priceChart.current = createPriceChart(container.current!, readout.current!);
  }, []);
  useEffect(() => {
    if (bars.status !== "ok") {
      priceChart.current?.clear();
      return;
    }
    const series = candles(bars.value.bars);
    const markers = orders.status === "ok" ? fillMarkers(orders.value.orders, series.map((candle) => candle.time), toSeconds(bars.value.end)) : [];
    priceChart.current?.show(series, volumes(bars.value.bars), markers);
  }, [bars, orders]);
  useEffect(() => {
    if (visible) {
      priceChart.current?.fit();
    }
  }, [visible]);
  const status = chartStatus(bars, orders);
  const submit = (event: Event) => {
    event.preventDefault();
    onChoose({ symbol: symbol.trim().toUpperCase() });
  };
  return (
    <section id="chart-panel" class="panel">
      <form id="chart-form" onSubmit={submit}>
        <input
          id="chart-symbol"
          placeholder="symbol"
          autocomplete="off"
          spellcheck={false}
          aria-label="symbol"
          value={symbol}
          onInput={(event) => setSymbol(event.currentTarget.value)}
        />
        <select id="chart-timeframe" aria-label="timeframe" value={chart.timeframe} onChange={(event) => onChoose({ timeframe: event.currentTarget.value as Timeframe })}>
          {rangeSpecs[chart.range].allowed.map((timeframe) => (
            <option key={timeframe} value={timeframe}>
              {timeframe}
            </option>
          ))}
        </select>
        <button type="submit">refresh</button>
        <span id="chart-status" class={status.kind}>
          {status.text}
        </span>
      </form>
      <pre id="chart-readout" class="muted" ref={readout} />
      <div id="chart" ref={container} />
    </section>
  );
}

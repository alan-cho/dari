import {
  CandlestickSeries,
  ColorType,
  createChart,
  createSeriesMarkers,
  createTextWatermark,
  CrosshairMode,
  HistogramSeries,
  LineSeries,
  LineStyle,
  type CandlestickData,
  type IChartApi,
  type IPriceLine,
  type ISeriesApi,
  type ISeriesMarkersPluginApi,
  type MouseEventParams,
  type SeriesMarker,
  type Time,
  type UTCTimestamp,
} from "lightweight-charts";
import type { Candle, VolumeBar } from "../market/candles.ts";
import type { FillMarker } from "../market/markers.ts";
import { logicalWindow } from "../market/ranges.ts";
import type { PositionLine } from "../market/position.ts";
import type { ChartKind } from "../state/chartView.ts";
import { palette } from "./palette.ts";

export type Overlay = {
  label: string;
  color: string;
  points: { time: number; value: number }[];
};

export type PriceChart = {
  setBars(candles: Candle[], volumes: VolumeBar[]): void;
  setMarkers(markers: FillMarker[]): void;
  setKind(kind: ChartKind): void;
  setOverlays(overlays: Overlay[]): void;
  setPosition(line: PositionLine | undefined): void;
  showWindow(window: { from: number; to: number } | undefined): void;
  clear(): void;
};

type Layers = {
  chart: IChartApi;
  candles: ISeriesApi<"Candlestick">;
  closes: ISeriesApi<"Line">;
  volume: ISeriesApi<"Histogram">;
  candleMarkers: ISeriesMarkersPluginApi<Time>;
  closeMarkers: ISeriesMarkersPluginApi<Time>;
  overlays: { label: string; series: ISeriesApi<"Line"> }[];
  times: number[];
  kind: ChartKind;
  markers: FillMarker[];
  position: PositionLine | undefined;
  priceLine: { series: ISeriesApi<"Candlestick"> | ISeriesApi<"Line">; line: IPriceLine } | undefined;
};

export function createPriceChart(container: HTMLElement, readout: HTMLElement): PriceChart {
  const chart = createChart(container, {
    autoSize: true,
    layout: {
      background: { type: ColorType.Solid, color: palette.surface },
      textColor: palette.textSecondary,
      fontFamily: palette.font,
      attributionLogo: false,
      panes: { separatorColor: palette.grid },
    },
    grid: { vertLines: { color: palette.grid }, horzLines: { color: palette.grid } },
    crosshair: { mode: CrosshairMode.Normal },
    rightPriceScale: { borderColor: palette.grid },
    timeScale: { borderColor: palette.grid, timeVisible: true, rightOffsetPixels: 96 },
  });
  const candles = chart.addSeries(CandlestickSeries, {
    upColor: palette.up, downColor: palette.down, wickUpColor: palette.up, wickDownColor: palette.down, borderVisible: false,
  });
  const closes = chart.addSeries(LineSeries, { color: palette.up, lineWidth: 2, visible: false });
  const volume = chart.addSeries(HistogramSeries, { priceFormat: { type: "volume" }, priceLineVisible: false, lastValueVisible: false }, 1);
  const [pricePane, volumePane] = chart.panes();
  pricePane?.setStretchFactor(4);
  volumePane?.setStretchFactor(1);
  for (const [pane, text] of [[pricePane, "price (USD)"], [volumePane, "volume"]] as const) {
    if (pane !== undefined) {
      createTextWatermark(pane, { horzAlign: "left", vertAlign: "top", lines: [{ text, color: palette.watermark, fontSize: 11, fontFamily: palette.font }] });
    }
  }
  const layers: Layers = {
    chart, candles, closes, volume,
    candleMarkers: createSeriesMarkers(candles, []),
    closeMarkers: createSeriesMarkers(closes, []),
    overlays: [], times: [], kind: "candles", markers: [], position: undefined, priceLine: undefined,
  };
  chart.subscribeCrosshairMove((event) => showReadout(readout, event, layers));
  return {
    setBars: (bars, volumes) => {
      layers.times = bars.map((candle) => candle.time);
      candles.setData(bars.map((candle) => ({ ...candle, time: candle.time as UTCTimestamp })));
      closes.setData(bars.map((candle) => ({ time: candle.time as UTCTimestamp, value: candle.close })));
      volume.setData(volumes.map((bar) => ({ time: bar.time as UTCTimestamp, value: bar.value, color: bar.rising ? palette.upMuted : palette.downMuted })));
    },
    setMarkers: (markers) => {
      layers.markers = markers;
      drawMarkers(layers);
    },
    setKind: (kind) => {
      layers.kind = kind;
      candles.applyOptions({ visible: kind === "candles" });
      closes.applyOptions({ visible: kind === "line" });
      drawMarkers(layers);
      drawPosition(layers);
    },
    setOverlays: (overlays) => {
      layers.overlays.forEach((overlay) => chart.removeSeries(overlay.series));
      layers.overlays = overlays.map((overlay) => {
        const series = chart.addSeries(LineSeries, { color: overlay.color, lineWidth: 2, title: overlay.label, priceLineVisible: false, crosshairMarkerVisible: false });
        series.setData(overlay.points.map((point) => ({ time: point.time as UTCTimestamp, value: point.value })));
        return { label: overlay.label, series };
      });
    },
    setPosition: (line) => {
      layers.position = line;
      drawPosition(layers);
    },
    showWindow: (window) => {
      const logical = window === undefined ? undefined : logicalWindow(layers.times, window);
      if (logical === undefined) {
        chart.timeScale().fitContent();
        return;
      }
      chart.timeScale().setVisibleLogicalRange(logical);
    },
    clear: () => {
      candles.setData([]);
      closes.setData([]);
      volume.setData([]);
      layers.times = [];
      layers.markers = [];
      drawMarkers(layers);
      readout.textContent = "";
    },
  };
}

function priceSeries(layers: Layers): ISeriesApi<"Candlestick"> | ISeriesApi<"Line"> {
  return layers.kind === "candles" ? layers.candles : layers.closes;
}

function drawMarkers(layers: Layers): void {
  const markers = layers.markers.map(toSeriesMarker);
  layers.candleMarkers.setMarkers(layers.kind === "candles" ? markers : []);
  layers.closeMarkers.setMarkers(layers.kind === "line" ? markers : []);
}

function drawPosition(layers: Layers): void {
  if (layers.priceLine !== undefined) {
    layers.priceLine.series.removePriceLine(layers.priceLine.line);
    layers.priceLine = undefined;
  }
  if (layers.position === undefined) {
    return;
  }
  const series = priceSeries(layers);
  const line = series.createPriceLine({
    price: layers.position.price, title: layers.position.title, color: palette.positionLine, lineStyle: LineStyle.Dashed, lineWidth: 1, axisLabelVisible: true,
  });
  layers.priceLine = { series, line };
}

function toSeriesMarker(marker: FillMarker): SeriesMarker<Time> {
  const buy = marker.side === "buy";
  return {
    time: marker.time as UTCTimestamp,
    position: buy ? "belowBar" : "aboveBar",
    shape: buy ? "arrowUp" : "arrowDown",
    color: buy ? palette.up : palette.down,
    text: marker.text,
    size: 1,
  };
}

function showReadout(readout: HTMLElement, event: MouseEventParams<Time>, layers: Layers): void {
  const candle = event.seriesData.get(layers.candles) as CandlestickData<Time> | undefined;
  if (event.time === undefined || candle === undefined) {
    readout.textContent = "";
    return;
  }
  const bar = event.seriesData.get(layers.volume) as { value?: number } | undefined;
  const time = new Date((event.time as number) * 1000).toISOString().replace("T", " ").slice(0, 16);
  const values = [`O ${candle.open}`, `H ${candle.high}`, `L ${candle.low}`, `C ${candle.close}`, `V ${bar?.value ?? 0}`];
  const overlays = layers.overlays.flatMap((overlay) => {
    const point = event.seriesData.get(overlay.series) as { value?: number } | undefined;
    return point?.value === undefined ? [] : [`${overlay.label} ${point.value.toFixed(2)}`];
  });
  readout.textContent = `${time} UTC  ${[...values, ...overlays].join("  ")}`;
}

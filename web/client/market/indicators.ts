export const indicatorTypes = ["sma", "ema"] as const;

export type IndicatorType = (typeof indicatorTypes)[number];

export type Indicator = {
  type: IndicatorType;
  period: number;
};

export const maxIndicators = 4;
export const minPeriod = 2;
export const maxPeriod = 200;

export function validIndicator(value: unknown): value is Indicator {
  const candidate = value as Partial<Indicator> | null;
  return (
    (indicatorTypes as readonly unknown[]).includes(candidate?.type) &&
    Number.isInteger(candidate?.period) &&
    candidate!.period! >= minPeriod &&
    candidate!.period! <= maxPeriod
  );
}

export function sameIndicator(left: Indicator, right: Indicator): boolean {
  return left.type === right.type && left.period === right.period;
}

export function addIndicator(indicators: Indicator[], indicator: Indicator): Indicator[] {
  if (!validIndicator(indicator) || indicators.length >= maxIndicators || indicators.some((existing) => sameIndicator(existing, indicator))) {
    return indicators;
  }
  return [...indicators, indicator];
}

export function removeIndicator(indicators: Indicator[], indicator: Indicator): Indicator[] {
  return indicators.filter((existing) => !sameIndicator(existing, indicator));
}

export function indicatorLabel(indicator: Indicator): string {
  return `${indicator.type.toUpperCase()} ${indicator.period}`;
}

export function sma(values: number[], period: number): (number | undefined)[] {
  let sum = 0;
  return values.map((value, index) => {
    sum += value;
    if (index >= period) {
      sum -= values[index - period]!;
    }
    return index >= period - 1 ? sum / period : undefined;
  });
}

export function ema(values: number[], period: number): (number | undefined)[] {
  const seed = sma(values, period);
  const weight = 2 / (period + 1);
  let previous: number | undefined;
  return values.map((value, index) => {
    if (index < period - 1) {
      return undefined;
    }
    previous = previous === undefined ? seed[index]! : value * weight + previous * (1 - weight);
    return previous;
  });
}

export function indicatorValues(indicator: Indicator, closes: number[]): (number | undefined)[] {
  return indicator.type === "sma" ? sma(closes, indicator.period) : ema(closes, indicator.period);
}

export function indicatorPoints(indicator: Indicator, candles: { time: number; close: number }[]): { time: number; value: number }[] {
  const values = indicatorValues(indicator, candles.map((candle) => candle.close));
  return candles.flatMap((candle, index) => {
    const value = values[index];
    return value === undefined ? [] : [{ time: candle.time, value }];
  });
}

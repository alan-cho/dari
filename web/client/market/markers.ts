import type { PlacedOrder, Side } from "../../shared/api.ts";
import { toSeconds } from "./candles.ts";

export type FillMarker = {
  time: number;
  side: Side;
  text: string;
};

export function fillMarkers(orders: PlacedOrder[], barTimes: number[], end: number): FillMarker[] {
  return orders
    .flatMap((order) => fillMarker(order, barTimes, end))
    .sort((left, right) => left.time - right.time);
}

function fillMarker(order: PlacedOrder, barTimes: number[], end: number): FillMarker[] {
  if (order.filled_at === undefined) {
    return [];
  }
  const filledAt = toSeconds(order.filled_at);
  const bar = barContaining(barTimes, filledAt);
  if (bar === undefined || filledAt > end) {
    return [];
  }
  const label = order.side === "buy" ? "B" : "S";
  return [{ time: bar, side: order.side, text: `${label} ${order.filled_qty} @ ${(order.filled_avg_price ?? 0).toFixed(2)}` }];
}

export function barContaining(barTimes: number[], moment: number): number | undefined {
  let low = 0;
  let high = barTimes.length - 1;
  let found: number | undefined;
  while (low <= high) {
    const middle = Math.floor((low + high) / 2);
    const time = barTimes[middle]!;
    if (time <= moment) {
      found = time;
      low = middle + 1;
    } else {
      high = middle - 1;
    }
  }
  return found;
}

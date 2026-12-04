import type { OrderLogEntry, OrderView, PlacedOrder } from "../../shared/api.ts";

export const outsideAgent = "outside the agent";

export type OrderRow = {
  time: string;
  symbol: string;
  side: string;
  qty: number | undefined;
  status: string;
  price: number | undefined;
  placedBy: string;
  detail: string;
};

export function orderRows(view: OrderView): OrderRow[] {
  return [...view.orders.map(placedRow), ...view.rejected.map(rejectedRow)].sort((left, right) => Date.parse(right.time) - Date.parse(left.time));
}

function placedRow(order: PlacedOrder): OrderRow {
  return {
    time: order.filled_at ?? order.submitted_at,
    symbol: order.symbol,
    side: order.side,
    qty: order.filled_qty > 0 ? order.filled_qty : order.qty,
    status: order.status,
    price: order.filled_avg_price ?? order.limit_price,
    placedBy: order.placed_by?.model ?? outsideAgent,
    detail: "",
  };
}

function rejectedRow(entry: OrderLogEntry): OrderRow {
  const input = (entry.input ?? {}) as { symbol?: unknown; side?: unknown; qty?: unknown };
  return {
    time: entry.time,
    symbol: typeof input.symbol === "string" ? input.symbol.trim().toUpperCase() : "",
    side: typeof input.side === "string" ? input.side : "",
    qty: Number.isFinite(Number(input.qty)) && input.qty !== undefined ? Number(input.qty) : undefined,
    status: entry.outcome,
    price: undefined,
    placedBy: entry.model,
    detail: entry.error ?? "",
  };
}

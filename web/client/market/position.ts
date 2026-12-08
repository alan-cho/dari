import type { Account } from "../../shared/api.ts";

export type PositionLine = {
  price: number;
  title: string;
};

export function positionLine(account: Account | undefined, symbol: string): PositionLine | undefined {
  const position = account?.positions.find((held) => held.symbol === symbol && held.qty !== 0);
  if (position === undefined) {
    return undefined;
  }
  const side = position.qty > 0 ? "long" : "short";
  return { price: position.avg_entry_price, title: `${side} ${Math.abs(position.qty)} @ ${position.avg_entry_price.toFixed(2)}` };
}

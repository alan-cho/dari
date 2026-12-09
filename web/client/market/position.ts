import type { Account } from "../../shared/api.ts";
import { signedMoney } from "../format.ts";
import { positionPnl } from "./live.ts";

export type PositionLine = {
  price: number;
  title: string;
};

export function positionLine(account: Account | undefined, symbol: string, price: number | undefined): PositionLine | undefined {
  const position = account?.positions.find((held) => held.symbol === symbol && held.qty !== 0);
  if (position === undefined) {
    return undefined;
  }
  const side = position.qty > 0 ? "long" : "short";
  const title = `${side} ${Math.abs(position.qty)} @ ${position.avg_entry_price.toFixed(2)}`;
  const pnl = price === undefined ? "" : ` · ${signedMoney(positionPnl(position, price))}`;
  return { price: position.avg_entry_price, title: title + pnl };
}

import type { Account } from "../../shared/api.ts";
import type { OrderRow } from "../market/orders.ts";

export function renderAccount(element: HTMLElement, account: Account): void {
  const clock = account.clock.is_open ? `open, closes ${shortTime(account.clock.next_close)}` : `closed, opens ${shortTime(account.clock.next_open)}`;
  element.replaceChildren(
    summary([
      ["equity", money(account.equity)],
      ["cash", money(account.cash)],
      ["buying power", money(account.buying_power)],
      ["market", clock],
    ]),
    heading("positions"),
    table(
      ["symbol", "qty", "avg entry", "value"],
      account.positions.map((position) => [position.symbol, String(position.qty), money(position.avg_entry_price), money(position.market_value)]),
      "no positions",
    ),
  );
}

export function renderOrders(element: HTMLElement, rows: OrderRow[], notes: string[]): void {
  element.replaceChildren(
    heading("orders"),
    ...notes.map((note) => line(note, "muted")),
    table(
      ["time", "symbol", "side", "qty", "status", "price", "placed by"],
      rows.map((row) => [shortTime(row.time), row.symbol, row.side, row.qty === undefined ? "" : String(row.qty), row.status.replaceAll("_", " "), row.price === undefined ? "" : money(row.price), row.placedBy]),
      "no orders",
      rows.map((row) => row.detail),
    ),
  );
}

export function renderMessage(element: HTMLElement, text: string, kind: "muted" | "error"): void {
  element.replaceChildren(line(text, kind));
}

function summary(pairs: [string, string][]): HTMLElement {
  const list = document.createElement("dl");
  for (const [label, value] of pairs) {
    const term = document.createElement("dt");
    term.textContent = label;
    const detail = document.createElement("dd");
    detail.textContent = value;
    list.append(term, detail);
  }
  return list;
}

function table(headers: string[], rows: string[][], empty: string, titles: string[] = []): HTMLElement {
  if (rows.length === 0) {
    return line(empty, "muted");
  }
  const element = document.createElement("table");
  const head = element.createTHead().insertRow();
  for (const header of headers) {
    const cell = document.createElement("th");
    cell.textContent = header;
    head.append(cell);
  }
  const body = element.createTBody();
  rows.forEach((row, index) => {
    const tableRow = body.insertRow();
    tableRow.title = titles[index] ?? "";
    for (const value of row) {
      tableRow.insertCell().textContent = value;
    }
  });
  return element;
}

function heading(text: string): HTMLElement {
  const element = document.createElement("h2");
  element.textContent = text;
  return element;
}

function line(text: string, kind: "muted" | "error"): HTMLElement {
  const element = document.createElement("p");
  element.className = kind;
  element.textContent = text;
  return element;
}

function money(value: number): string {
  return value.toLocaleString("en-US", { style: "currency", currency: "USD" });
}

function shortTime(iso: string): string {
  return new Date(iso).toISOString().replace("T", " ").slice(0, 16);
}

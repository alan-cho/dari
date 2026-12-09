import type { Account, OrderView } from "../../shared/api.ts";
import { money, shortTime, signedMoney } from "../format.ts";
import { liveEquity, positionPnl, positionValue, type LivePrices } from "../market/live.ts";
import { orderRows } from "../market/orders.ts";
import { orderNotes } from "../state/dashboard.ts";
import { useStore, type LiveFeed } from "../state/liveFeed.ts";
import type { Loadable } from "../state/loadable.ts";

type Props = {
  account: Loadable<Account>;
  orders: Loadable<OrderView>;
  feed: LiveFeed;
};

export function AccountPanel({ account, orders, feed }: Props) {
  const prices = useStore(feed.prices);
  return (
    <aside id="account-panel" class="panel">
      <section id="account">
        <AccountSummary account={account} prices={prices} />
      </section>
      <section id="orders">
        <Orders orders={orders} />
      </section>
    </aside>
  );
}

function AccountSummary({ account, prices }: { account: Loadable<Account>; prices: LivePrices }) {
  if (account.status === "idle") {
    return <p class="muted">loading account…</p>;
  }
  if (account.status === "error") {
    return <p class="error">{account.message}</p>;
  }
  const value = account.value;
  const clock = value.clock.is_open ? `open, closes ${shortTime(value.clock.next_close)}` : `closed, opens ${shortTime(value.clock.next_open)}`;
  return (
    <>
      <dl>
        <dt>equity</dt>
        <dd>{money(liveEquity(value, prices))}</dd>
        <dt>cash</dt>
        <dd>{money(value.cash)}</dd>
        <dt>buying power</dt>
        <dd>{money(value.buying_power)}</dd>
        <dt>market</dt>
        <dd>{clock}</dd>
      </dl>
      <h2>positions</h2>
      <Table
        headers={["symbol", "qty", "avg entry", "price", "value", "P&L"]}
        rows={value.positions.map((position) => {
          const price = prices.get(position.symbol);
          return [
            position.symbol,
            String(position.qty),
            money(position.avg_entry_price),
            price === undefined ? "-" : money(price),
            money(positionValue(position, prices)),
            price === undefined ? "-" : signedMoney(positionPnl(position, price)),
          ];
        })}
        empty="no positions"
      />
    </>
  );
}

function Orders({ orders }: { orders: Loadable<OrderView> }) {
  if (orders.status === "idle") {
    return null;
  }
  if (orders.status === "error") {
    return <p class="error">orders: {orders.message}</p>;
  }
  const rows = orderRows(orders.value);
  return (
    <>
      <h2>orders</h2>
      {orderNotes(orders.value).map((note) => (
        <p key={note} class="muted">
          {note}
        </p>
      ))}
      <Table
        headers={["time", "symbol", "side", "qty", "status", "price", "placed by"]}
        rows={rows.map((row) => [
          shortTime(row.time),
          row.symbol,
          row.side,
          row.qty === undefined ? "" : String(row.qty),
          row.status.replaceAll("_", " "),
          row.price === undefined ? "" : money(row.price),
          row.placedBy,
        ])}
        titles={rows.map((row) => row.detail)}
        empty="no orders"
      />
    </>
  );
}

function Table({ headers, rows, empty, titles = [] }: { headers: string[]; rows: string[][]; empty: string; titles?: string[] }) {
  if (rows.length === 0) {
    return <p class="muted">{empty}</p>;
  }
  return (
    <table>
      <thead>
        <tr>
          {headers.map((header) => (
            <th key={header}>{header}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row, index) => (
          <tr key={index} title={titles[index] ?? ""}>
            {row.map((value, column) => (
              <td key={column}>{value}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

# Plan: Trading Dashboard

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Turn the web terminal into a dashboard that shows, beside the chat, a price chart with the agent's orders on it and the paper account with its orders, so the user can judge the agent's trading work without reading tool lines. This is the first half of showing trading strategies; strategy reports follow in a later plan.

## Out of Scope

- Streaming, websockets, or live-ticking prices: panels refresh after each reply and on demand
- A UI framework (React, Preact, etc.): plan 005's decision stands
- Indicators, drawing tools, or backtests computed by the harness or the browser: analysis stays in the model's scripts (plan 011)
- Placing or cancelling orders from the UI: only the agent trades
- Authentication: the server and web stay local (plans 004, 005)
- Changes to the CLI beyond rendering any new tool as a `name {json}` line, as it does today
- Wiring `BUILDING_STRATEGIES.md` into the system prompt (left out by plan 008; still a separate plan)
- Strategy reports: a `save_report` tool, a report store, and a Strategies panel. They move to a later plan (015), which must first decide how a strategy reaches the UI
- Any new tool or change to what the model sees: this plan only reads what the harness already records

## Context

- *Initial problem:* the harness exists to build trading strategies (`CLAUDE.md`, `BUILDING_STRATEGIES.md`), but the web UI is a single terminal log (`web/client/index.html`, `web/client/main.ts`). Market tool calls appear only as `name {json}` lines and the first line of each result (`web/client/session/tools.ts`). There is no way to see prices, where the agent bought or sold, the account, or a strategy.
- *Currently built:*
  - Web: Bun serves `web/client/index.html` with HMR and forwards `POST /messages` and `GET|POST /settings` to the Go server (`web/server/main.ts`). `forward` in `web/server/proxy.ts` fetches a fixed path and drops the request's query string. The client is vanilla TS with pure session transitions (`web/client/session/session.ts`). On a failed `POST /messages` the client gets no messages (`failed` in `session.ts`). `make check` typechecks `client`, `server`, and `shared`; `web/client/tsconfig.json` has `"types": []`, and there are no web tests.
  - Go server routes: `POST /messages`, `POST /fixture/reset`, `GET|POST /settings` (`harness/server/server.go`). `server.NewHandler` takes only `agent.Client`, whose `startup` is private (`harness/agent/client.go`). Plain errors become `INTERNAL` 500, and only `clientFixable` codes expose their cause (`harness/server/status.go`). `API_REQUEST` means "request to the model failed" (`harness/errors/codes.go`).
  - Broker: `market.Broker` has `Clock`, `Bars`, `Quote`, `Account`, `PlaceOrder`, `CancelOrder` (`harness/market/broker.go`). There is no order history call, and `market.Order` has no submit or fill times. The fixture clock is fixed at `2026-06-01T20:30:00Z` and fills market orders at the clock (`harness/market/fixture.go`, `evals/suites/market/fixture/fixture.json`). Without Alpaca keys and without `-fixture`, there is no broker.
  - `bars` tool: `parseBarsRequest` and `parseRange` default `start` to one year before `end` (`harness/tools/market.go`). Brokers page forward from `start` and truncate at `MaxRows`.
  - Order log: one JSONL file outside the model workspace, default `~/.dari/orders.jsonl`. Each `OrderLogEntry` has the model, agent strategy, harness commit, wall-clock time, tool, input, outcome, and the order as returned at submission. Rejected entries have no `Order` (`finishOrderCall` in `harness/tools/orders.go`). Entries do not record the broker. `harness/eval/orders.go` `parseOrderLog` fails on the first malformed line.
  - Tools are registered in `harness/tools/registry.go` with requirements in `harness/tools/config.go`. Plan 013 makes every available tool on by default for chat; evals pass `-tools` explicitly, and `MARKET_TOOLS` in the `Makefile` lists the market eval's tools. The planning pass of `strategy=plan` drops only the order tools (`withoutOrderTools`, `harness/agent/strategy.go`). Lenient numbers (`harness/tools/number.go`) accept `10` and `"10"` but not `"15%"`.
- *Strategies today:* there is no strategy object in the harness. A strategy exists only as scripts and text the model writes in its workspace, and as the reply. `BUILDING_STRATEGIES.md` "Reporting" lists what a strategy report contains; nothing collects it. `agent.Strategy` is the agent's reasoning strategy (`single`, `plan`), a different thing with the same word.
- *Past results:* `llama3.2:3b` scores 2/8 on the market suite (plans 011, 013). It calls market tools with valid inputs but does not run scripts over the CSVs. Plan 013 measured run-to-run noise of 3 to 9 out of 15.
- *Missing:* read-only routes for bars, orders, and the account; a chart; a multi-panel layout.

## Design

### Flow

```
 Browser (web/client)
   ├─ terminal panel ──(1) POST /messages──────────────────────────────┐
   ├─ chart panel    ──(2) GET /market/bars?symbol&timeframe&start&end─┤
   │                 ──(3) GET /orders?symbol&since────────────────────┤
   └─ account panel  ──(4) GET /market/account─────────────────────────┤
                                                                       ▼
 Bun server (web/server) ── forwards the request's own path and query ──► Go server
 Go server (harness/server), read-only handlers:
   (2) parses the query (timeframe-dependent default range) ──► Broker.Bars ──► {bars, truncated}
   (3) Broker.Orders (what actually happened) joined by client_order_id with ORDER_LOG
       (who placed it, and harness rejections) ──► {orders, rejected, skipped}
   (4) Broker.Account ──► account
 Browser after (1), whether it succeeded or failed: refreshes the chart, orders, and account
```

### Go

- **Wiring.** `server.NewHandler` gains a read-model argument (`server.Reads{Broker, OrderLog}`) built in `cmd/server` from `tools.Startup`, so `agent.Client` stays unchanged.
- **Errors.** New code `BROKER_REQUEST` (502, client-fixable so its cause is shown) wraps broker errors in the routes. Query parse errors are `BAD_REQUEST`. No broker is `TOOL_UNAVAILABLE`.
- **Routes** (paths in `harness/api/client.go`, mirrored in `web/shared/api.ts`):
  - `GET /market/bars` parses `symbol`, `timeframe`, `start`, `end` with the `bars` tool's parsers. When `start` is omitted, a pure `defaultLookback(timeframe)` picks it: `1Day` 1 year, `1Hour` 60 days, `15Min` 20 days, `5Min` 7 days, `1Min` 2 days, so the default range fits under `maxBarRows` and ends at the broker clock. `MaxRows` is `DefaultSettings.MaxBarRows`; the response reports truncation.
  - `GET /market/account` returns `market.Account`.
  - `GET /orders` returns what actually happened to the orders, so the chart never shows a request as a trade:
    - `Broker.Orders(ctx, OrdersRequest{Symbol, Since})` is a new broker call returning `[]market.OrderRecord{Order, SubmittedAt, FilledAt}`. Alpaca: `GET /v2/orders?status=all&symbols=&after=&direction=desc&limit=500`, the endpoint the adapter already calls with `status=open`; `filled_avg_price` arrives as a string, as in the existing order decoding. Fixture: the ledger's orders, stamped with the fixture clock when placed and filled. `market.Order` itself is unchanged, so `place_order` and `account` results, and what the model sees, stay the same.
    - Each broker order is joined to the order log by `client_order_id` (the `tool_use_id`), which adds the model, agent strategy, and harness commit. A broker order with no log entry is marked as placed outside the agent.
    - Orders rejected by the harness never reached the broker; they come from the order log only, are listed, and get no chart arrow.
    - `since` defaults to the chart's start. More than 500 orders in range is reported as truncated.
  - The order log is read leniently. Lines that do not parse (a partial write) are skipped and counted; a missing file is an empty list. Only entries whose `broker` matches the server's broker are returned, so fixture orders never mix with Alpaca ones. The optional `symbol` matches the order's symbol, or, for rejected entries without an order, the uppercased `symbol` in the input.
- **Order log.** `OrderLogEntry` gains `broker` (`alpaca` or `fixture`, from `market.Name`). Entries written before this plan have no broker and are shown only under `alpaca`. The strict parser moves from `harness/eval` to `harness/tools` beside `appendOrderLog`, and the eval tests move with it; a lenient variant serves the route.

### Web

- **Proxy.** `forward` sends the request's own path and query string to the Go server. Bun routes the new paths.
- **Layout.** A CSS grid with three panels: chart (top left, largest), terminal (bottom left), account and orders (right column). Same dark terminal palette. One column below 1100px. The grid leaves room for a Strategies panel in plan 015.
- **Chart.** TradingView `lightweight-charts` (Apache 2.0, about 45 KB, canvas): candlesticks, a volume histogram, and an arrow for each filled or partly filled order at the bar containing its fill time, labelled with quantity and fill price: buy below, sell above. Open, cancelled, expired, and rejected orders get no arrow and appear only in the orders list with their status. If `GET /orders` fails, the candles still draw and the error shows above the chart. A symbol and timeframe field above the chart; the chart also follows the symbol of the latest `bars` or `place_order` call.
- **Account panel.** Cash, equity, buying power, positions, open orders, and market clock, then the orders for the chart's symbol with status, submit and fill times, fill price, and who placed them (model tag, or outside the agent).
- **Code shape.** Pure transforms (bars → candles, filled orders → markers, messages → chart symbol) in `web/client/market/` return plain types; only `web/client/panels/` imports `lightweight-charts`. Tests are `*.test.ts` run by `bun test`, typechecked by a separate `web/client/tsconfig.test.json` with `"types": ["bun"]`, and excluded from the client project. `make check` runs both.
- **No broker.** Chart and account panels show the `TOOL_UNAVAILABLE` message ("no broker: set the Alpaca keys"); the terminal still works, since order history also comes from the broker.

## Pattern

- [Materialized View](https://learn.microsoft.com/en-us/azure/architecture/patterns/materialized-view): the order log is an append-only record; the read routes project them into the shapes the panels need, and the file stays the only truth.
- [Gateway Routing](https://learn.microsoft.com/en-us/azure/architecture/patterns/gateway-routing): the Bun server keeps one origin for the browser and forwards the new read routes, as plan 005 did for `/messages`.
- [Anti-Corruption Layer](https://learn.microsoft.com/en-us/azure/architecture/patterns/anti-corruption-layer): the browser gets typed `api` responses and never parses JSONL or broker JSON.
- [Backends for Frontends](https://learn.microsoft.com/en-us/azure/architecture/patterns/backends-for-frontends) stays rejected: the new routes are general read resources the CLI could use too.

## Accepted Decisions

- 2026-12-04 - ~~The new object is called a strategy report (`report` in code and routes).~~ Superseded: strategy reports move to plan 015, which keeps this naming rule because `agent.Strategy` already means `single`/`plan`.
- 2026-12-04 - The chart's bars come from the broker through the `bars` tool's parsers, not from workspace CSVs: the broker is the source of truth, and the model can edit its workspace.
- 2026-12-04 - Panels refresh after every reply, failed or not, and on demand; no streaming: keeps plan 004's stateless request and response, and a failed turn may still have placed an order.
- 2026-12-04 - ~~Saved reports are versioned and stored outside the model workspace.~~ Superseded: moved to plan 015.
- 2026-12-04 - Order log entries record the broker, and the orders route shows only the current broker's entries: fixture and paper orders never mix in one view.
- 2026-12-04 - Broker failures in the read routes get their own client-fixable code, `BROKER_REQUEST`: `API_REQUEST` means the model failed, and the user needs the cause to fix a symbol or timeframe.
- 2026-12-04 - Split: this plan covers the chart, account, and orders; strategy reports, the `save_report` tool, and the Strategies panel move to plan 015: chosen by the user, so the dashboard ships without deciding how strategies reach the UI or overriding plan 011's tool rule.
- 2026-12-04 - The chart uses TradingView `lightweight-charts`: chosen by the user; it is a chart library, not the UI framework plan 005 ruled out, and has candles, volume, and markers built in.
- 2026-12-04 - The dashboard has three panels: price chart with orders, account and orders, and the chat terminal: chosen by the user.
- 2026-12-04 - Chart arrows show actual fills from the broker's order history, not the agent's requests from the order log: chosen by the user; an order queued after hours that expires, or fills the next day at another price, must not look like a trade at the request time.
- 2026-12-04 - Fill and submit times live in a new `market.OrderRecord` returned only by `Broker.Orders`; `market.Order` is unchanged: tool results, and so the model's prompt, stay identical.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | "Display trading strategies" has no object behind it: the harness has no strategy record, so the panel has nothing to show unless the agent produces one in a known shape. | BLOCKING | MITIGATED | Moved to plan 015 with `save_report`. |
| 2 | A chart library is a new dependency, and plan 005 rejected UI libraries. | BLOCKING | MITIGATED | The user chose `lightweight-charts`, a chart library rather than a UI framework. |
| 3 | Which panels the user means by "more comprehensive" is not stated. | BLOCKING | MITIGATED | The user chose chart with orders, account and orders, and the terminal. |
| 4 | `agent.Strategy` and "trading strategy" share a word, so routes and code would be ambiguous. | MINOR | MITIGATED | Moved to plan 015, which names the object a strategy report. |
| 5 | A partial last line in the order log fails the whole read, as `parseOrderLog` does in eval. | MINOR | MITIGATED | The route uses a lenient reader that skips and counts bad lines. |
| 6 | `save_report`'s `equity_csv` names `../../.env` or a huge file. | BLOCKING | MITIGATED | Moved to plan 015 with `save_report`. |
| 7 | The model edits the workspace CSV after saving, and the report changes under the user. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |
| 8 | Adding a default tool changes existing eval scores. | MINOR | MITIGATED | No new tool in this plan, so the model's prompt is unchanged. |
| 9 | The new web transforms have no tests; `make check` only typechecks. | MINOR | MITIGATED | `bun test` added to `make check`. |
| 10 | With no broker, the chart and account panels fail on every load. | MINOR | MITIGATED | `TOOL_UNAVAILABLE` renders as a message; other panels work. |
| 11 | Order log entries record the order at submission; Alpaca market orders show `accepted` with no fill price, so markers cannot sit at a fill price. | MINOR | MITIGATED | Superseded by risk 22: arrows come from broker fills. |
| 12 | `llama3.2:3b` will rarely call `save_report` with good content, so the strategies panel stays empty in practice. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |
| 13 | The Bun proxy fetches a fixed path, so `?symbol=` is dropped. | BLOCKING | MITIGATED | `forward` sends the request's own path and query. |
| 14 | Broker and query errors become `INTERNAL` 500, or `API_REQUEST` ("request to the model failed"), with no cause shown. | BLOCKING | MITIGATED | New client-fixable `BROKER_REQUEST` (502); query errors are `BAD_REQUEST`. |
| 15 | `*.test.ts` files importing `bun:test` fail the client typecheck (`"types": []`). | BLOCKING | MITIGATED | Separate `tsconfig.test.json`; tests excluded from the client project. |
| 16 | `GET /reports/..%2F..%2Fx` reaches the disk, because `ServeMux` decodes `%2F` in a wildcard. | BLOCKING | MITIGATED | Moved to plan 015 with `save_report`. |
| 17 | A name like "SMA Crossover (20/50)" fails a lowercase-only id rule. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |
| 18 | `1Min` with a one-year default range truncates at the oldest 10000 rows, so the chart shows weeks from a year ago. | MINOR | MITIGATED | `defaultLookback(timeframe)` picks a range that fits. |
| 19 | Fixture orders written to the default log mix with paper orders. | MINOR | MITIGATED | Entries record `broker`; the route shows only the current broker's. |
| 20 | A filter on the order's symbol drops rejected entries (no order), and a cancelled buy draws as a second buy. | MINOR | MITIGATED | Rejected entries match on the input symbol and are listed without an arrow; cancels have no fill and get no arrow. |
| 21 | One unparseable metric (`"-15%"`, `"1.2 (annualized)"`) fails the whole `save_report` call, and units differ across reports. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |
| 22 | Markers and the orders list show submissions as trades: an expired or unfilled order still draws as a buy or sell. Fixture order times (wall clock, 2026-12) fall after the fixture's last bar, so no marker appears. | BLOCKING | MITIGATED | The user chose actual fills: `Broker.Orders` returns fill times and prices; the fixture stamps them with its clock, so fixture fills land on its last bar. |
| 23 | The task 6 eval reran the market suite, whose tool list excludes `save_report`, so it measured nothing this plan changes. | MINOR | MITIGATED | No change reaches the model in this plan, so no eval is run; plan 015 measures `save_report`. |
| 24 | `strategy=plan` would save drafts from its planning pass. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |
| 25 | Panels stay stale when a turn fails after an order or report was saved. | MINOR | MITIGATED | Panels refresh after failed replies too. |
| 26 | Transforms returning `lightweight-charts` types would make task 4 depend on task 5's dependency. | MINOR | MITIGATED | Transforms return plain types; only panels import the library. |
| 27 | No task covers handing the broker, order log, and report dir to the server's handler. | MINOR | MITIGATED | `server.Reads{Broker, OrderLog}` is built in `cmd/server`; covered in task 2. |
| 28 | Version files named by second-precision RFC 3339 sort by `tool_use_id` within a second. | MINOR | MITIGATED | Moved to plan 015 with `save_report`. |

| 29 | Orders placed by hand in the Alpaca dashboard, or by an older harness, show up in the history with no log entry. | MINOR | MITIGATED | They are drawn and marked as placed outside the agent. |
| 30 | Adding fill times to `market.Order` would change `place_order` and `account` results, and so the model's prompt. | MINOR | MITIGATED | Times live in `market.OrderRecord`, returned only by `Broker.Orders`. |
| 31 | The Alpaca order-history response shape is wrong (plan 011 risk 15 found some doc pages missing), so the orders panel fails on a live paper account. | MINOR | MITIGATED | The adapter already decodes `GET /v2/orders?status=open`; the `httptest` fixture reuses that shape, and task 2's manual check runs once against a paper account. |
| 32 | An account with more than 500 orders in the chart's range loses the oldest. | MINOR | ACCEPTED | Reported as truncated; paper accounts driven by one agent stay well below it. |
## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/014-trading-dashboard.md` | YES |
| 2 | `server.Reads` wiring; `BROKER_REQUEST`; `broker` on order log entries; strict and lenient order log readers in `harness/tools` (eval tests moved); `Broker.Orders` and `market.OrderRecord` in the fixture and Alpaca adapters (`httptest` test); `GET /orders` joining broker orders with the log, `GET /market/bars` with `defaultLookback`, `GET /market/account`. Tests: lenient read with a partial line, the join (agent, outside the agent, harness-rejected), fixture fill times, broker and symbol filtering, lookback per timeframe, error codes. Run `GET /orders` once against a paper account | YES |
| 3 | Web: proxy forwards path and query, routes for the new paths, `api.ts` types, `tsconfig.test.json` and `bun test` in `make check`, pure transforms with tests | YES |
| 4 | Web: add `lightweight-charts`; grid layout, chart panel with markers, account and orders panel, refresh after every reply. Typecheck, and run `make run:web` by hand against the fixture broker with a temporary `-order-log` | YES |
| 5 | README: the dashboard, its routes, and what each panel shows | YES |

## Results

- **Paper account (task 2).** `GET /orders`, `GET /market/account`, and `GET /market/bars?symbol=SPY&timeframe=1Hour` ran against the Alpaca paper account. Order history decoded `submitted_at` with microseconds and a null `filled_at` on cancelled orders. The two existing orders showed as placed outside the agent, which is correct: the default order log had no entries for them. This settles plan 011's risk 15 for the order-history endpoint.
- **Dashboard (task 4).** Checked in headless Chrome at 1500 and 900 pixels wide, against a copy of the market fixture with `is_open: true`. The committed fixture's market is closed, so its orders queue and never fill, and correctly get no arrow.
  - Through the terminal, `llama3.2:3b` bought 3 ACME, sold 1 ACME, and bought 2 BOLT. A 100000-share order was refused by the harness.
  - The chart switched to BOLT after the agent traded it, and drew one arrow per fill at the fill bar, labelled `B 2 @ 231.50`.
  - The orders list showed the fills with their model tag and the rejection from the order log. The account panel showed the new positions.
  - Asking for `1Hour` bars, which the fixture lacks, showed the `BROKER_REQUEST` cause above an empty chart.
- **Deviations.**
  - The lookback function is `chartLookback` in `harness/tools/chart.go`, not `defaultLookback`.
  - Eval's `ReadOrdersSince` stays in `harness/eval` and calls the moved strict parser, so its test did not move.
- **Colors.** Up and down use the dataviz reference pair blue `#338ced` and red `#eb6263`. It passed the palette validator on the page surface `#0d1117`: CVD ΔE 20.7, contrast ≥ 3:1. Fills are also told apart by arrow direction and the B/S label, not by color alone.

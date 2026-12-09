# dari

## Requirements

- Go
- [Ollama](https://ollama.com)
- [Bun](https://bun.sh), for the web UI only
- [uv](https://docs.astral.sh/uv), for `make check` and training

Copy `.env.example` to `.env` and set its values.

Run `make hooks` once per clone. New git worktrees then get a copy of `.env` automatically. Orca skips git hooks, so `orca.yaml` copies `.env` into worktrees Orca creates, once you approve its setup script in Orca.

## Run

- `make run:cli` starts the server and the terminal client.
- `make run:web` starts the server and the web dashboard on `WEB_URL`.
- `make run:eval` starts the server, runs the suites in `evals/suites`, and saves the run to `evals/runs`. There are no suites today (see `evals/README.md`). Pass eval flags with `EVAL_FLAGS`, for example `make run:eval EVAL_FLAGS='-strategy plan -tools bash'`.

`.env` holds only `SERVER_URL`, `WEB_URL`, and the Alpaca keys. Everything else is chosen at runtime.

## Training

`model/` fine-tunes an open model with LoRA on Apple silicon and imports it into Ollama as `dari-<run>`, for use with `/set model`. It needs [uv](https://docs.astral.sh/uv). See [model/README.md](model/README.md) for the pipeline and for how to build a dataset.

## Settings

The CLI and web client send settings with every message. The server fills in whatever is not sent from its defaults, and checks every value.

- `/settings` shows the current settings and marks your changes.
- `/set <key> <value>` changes one, for example `/set strategy plan`, `/set tools bash,bars`, or `/set tools none`.
- `/reset <key>` goes back to the default, and `/reset` resets everything.

In the web client, the ⚙ button in the chat opens the same settings as a form. A field you change counts as set, as with `/set`, even if it matches the default. Its reset button works like `/reset <key>`.

| Key | Default | Limit |
| --- | ------- | ----- |
| `model` | `llama3.2:3b` | |
| `maxTokens` | 4096 | 32768 |
| `strategy` | `single` | `single` or `plan` |
| `thinking` | `auto` | `auto`, `on`, or `off` |
| `tools` | every tool the server can run | |
| `maxTurns` | 20 | 100 |
| `bashTimeoutS` | 120 | 3600 |
| `toolOutputMax` | 20000 | 200000 |
| `maxBarRows` | 10000 | 100000 |
| `maxOrderNotional` | 1000 | 100000 |

`thinking` is for models that can think before answering, such as Qwen3.5. `auto` leaves it to the model's Ollama default, `on` asks for thinking, and `off` turns it off. Models without thinking ignore it. dari does not show the thinking, but it counts towards `maxTokens`. A reply with no text and no tool call fails with `EMPTY_REPLY`, which usually means a model trained without thinking needs `/set thinking off`.

`make model` pulls only the default model. Pull any other model with `ollama pull` before you `/set model` to it.

## Tools

| Tool | Does | Needs |
| ---- | ---- | ----- |
| `bash` | Runs a command in the model workspace. Its environment has no `ALPACA_*` or `ANTHROPIC_*` variables. | model workspace |
| `bars` | Saves split- and dividend-adjusted price bars as a CSV in the model workspace's `data` folder. | model workspace, broker |
| `quote` | Latest bid and ask, from the `-live-feed` exchange data (IEX, or SIP after an upgrade). | broker |
| `account` | Cash, equity, positions, open orders, and the market clock. | broker |
| `place_order` | Sends an order to the paper account. Orders worth more than `maxOrderNotional` dollars are refused. | broker |
| `cancel_order` | Cancels an open order. | broker |

The server takes these flags (`make server SERVER_FLAGS='...'`):

- `-model-workspace`: the model's own folder, default `~/.dari/model-workspace`. It must not contain this repository.
- `-order-log`: where every order and cancel is appended as JSON lines, default `~/.dari/orders.jsonl`. Each line records the model, the strategy, the order cap, and the harness commit. It must lie outside the model workspace.
- `-live-feed`: where live prices come from, `iex` (default), `sip`, or `test`. See [Live data](#live-data).

The broker is [Alpaca](https://alpaca.markets) whenever its keys are set. To get them:

1. Create a free account and open the paper-trading dashboard.
2. Generate an API key.
3. Set `ALPACA_API_KEY_ID` and `ALPACA_API_SECRET_KEY` in `.env`.

Without keys, the server starts without a broker, and only `bash` is available. Only the paper endpoint is supported. On the free plan, the `bars` tool serves only bars older than 16 minutes.

`bash` is not sandboxed, so a model can still read the keys from `.env` or the process list. Use paper keys only.

The CLI and web UI show market tool calls as `name {input}` lines.

## Live data

While the market is open, the dashboard streams prices from Alpaca: the forming candle moves with every trade, and the header's equity and each position's value and P&L follow the latest price.

Alpaca has two kinds of stock data:

- **SIP** is the consolidated tape of every US exchange.
- **IEX** is one exchange, with about 2–3% of US stock volume. Its prices track the market closely, but its volume is a small fraction of the real volume, its highs and lows are narrower, and thinly traded symbols can go minutes without an IEX trade.

The free Basic plan streams IEX only, at most 30 symbols, and serves SIP history only up to 15 minutes ago. Algo Trader Plus streams SIP for any number of symbols. `-live-feed` picks the source:

| `-live-feed` | Stream | Chart history | `quote` tool |
| ------------ | ------ | ------------- | ------------ |
| `iex` (default, free plan) | IEX | SIP up to 16 minutes ago, then IEX minute bars up to now | IEX |
| `sip` (Algo Trader Plus) | SIP | SIP up to now | SIP |
| `test` | Alpaca's test stream: only the symbol `FAKEPACA`, at all hours | as `iex` | IEX |

On `iex`, the chart says "last 15 min and live: IEX only", and the volume bars from that point on are drawn lighter. The `bars` tool always saves SIP bars only, so the model's files never mix the two sources.

The server opens one stream connection to Alpaca, and only while a browser tab is listening. It drops the connection a minute after the last tab leaves, and a tab stops listening while it is hidden. Alpaca allows one stream connection per account, so a second dari server on the same keys shows "live data in use by another dari server" until the first lets go. After the stream drops and comes back, the chart reloads its bars to recover what it missed.

## Dashboard

The web client is a Preact app with a header and two tabs. The open tab is kept in the URL (`#trade`, `#account`).

- **Header:** the broker, whether the market is open and when that changes next (re-checked every 30 seconds), the model and agent strategy in use, and equity.
- **Trade tab:** the chart and the chat side by side.
  - **Chart:** candles and volume for a symbol, from the broker. An arrow marks each fill, at the bar and price where the order actually filled. Orders that are open, cancelled, expired, or rejected get no arrow. The chart switches to the symbol of the agent's latest `bars` or `place_order` call.
    - **Symbol:** type a ticker or a company name. The list shows matching tradable US stocks and ETFs on listed exchanges (no OTC). Up and Down pick a row; Enter charts it, or else an exact ticker, or else the first name match ("apple" charts AAPL), or else what you typed. A ticker missing from the list is still charted.
    - **Favorites:** the star beside the symbol, or in a list row, saves a favorite in this browser. Favorites show as buttons under the symbol.
    - **Ranges:** `1D` `5D` `1M` `3M` `6M` `1Y` `5Y`. Each sets a timeframe (5-minute bars for `1D`, daily bars from `3M` up), and the timeframe menu lists only the timeframes that fit the range. The chart shows the range ending at the last bar; scroll left for the older bars it loaded.
    - **Candles or line:** the line plots closing prices.
    - **Indicators:** up to 4 SMA or EMA lines, with periods from 2 to 200, each named on the price axis.
    - **Position:** a dashed line marks the average entry price of a held position, and its live P&L, such as `long 4 @ 231.50 · +$12.40`.
    - **Live:** the status beside the chart shows the stream: `live`, `live: reconnecting…`, or why there is no live data.
    - The browser remembers the symbol, range, timeframe, chart type, and indicators. On first open the chart shows SPY, or the first listed symbol when SPY is not listed.
  - **Chat:**
    - Drag the divider to resize it; double-click the divider to reset. The `›` button collapses it to a rail, which shows a dot when a reply arrives. The browser remembers the width and whether it is collapsed.
    - Each tool call is a one-line card, such as `place_order buy 2 AAPL market → filled @ 102.00`. Click it to see the full input and output.
    - Replies render as markdown. Images and scripts are removed, and links open in a new tab.
    - Enter sends, and Shift+Enter adds a line. Up and Down step through what you sent.
    - While the agent works, a timer shows and you can keep typing.
- **Account tab:** cash, equity, positions with their live price, value, and P&L, and the market clock, then the orders for the charted symbol. Each order shows who placed it: the model, from the order log, or "outside the agent" for orders placed another way. Orders the harness refused come from the order log.

The panels refresh after every reply, including failed ones, and when you press refresh. Without a broker, the header shows "no broker", the chart and account panels say so, and the chat still works.

The dashboard reads these server routes, which the CLI can use too:

| Route | Returns |
| ----- | ------- |
| `GET /market/bars?symbol=&timeframe=&start=&end=&days=` | Bars from the broker. `days` (1 to 3,660) counts back from `end`, or from the broker's clock; it cannot be given with `start`. Without either, the range depends on the timeframe: 2 days of `1Min`, 7 of `5Min`, 20 of `15Min`, 60 of `1Hour`, a year of `1Day`. On `-live-feed iex`, `iex_from` marks where IEX minute bars take over from SIP; a candle that ends after it contains IEX data. |
| `GET /market/stream?symbols=AAPL,MSFT` | Server-Sent Events for 1 to 30 symbols: `trade` (each trade), `bar` (each minute bar, and its corrections), and `status` (`connecting`, `live`, `reconnecting`, `limited`, `symbol_limit`, `unsubscribed`, `slow`, `no_broker`, `bad_symbols`). It always answers `200`; problems arrive as `status` events, and a heartbeat comment comes every 5 seconds. |
| `GET /market/assets` | Tradable US stocks and ETFs on listed exchanges, as `{assets, fetched_at, stale}`. The server keeps the list for 24 hours. If the broker fails, it serves the old list marked `stale` and waits 5 minutes before asking again. |
| `GET /market/account` | The account, as the `account` tool returns it. |
| `GET /orders?symbol=&since=` | The broker's order history (up to 500 orders), joined with the order log, plus the orders the harness rejected. |

Broker failures return `BROKER_REQUEST` with the broker's message.

The chat's tool-card tests read `web/client/session/testdata/tool-results.json`, which a Go test writes from the tools' real output. When a tool's output changes, run `UPDATE_GOLDEN=1 go test ./harness/tools` and check the cards.

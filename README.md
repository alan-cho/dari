# dari

## Requirements

- Go
- [Ollama](https://ollama.com)
- [Bun](https://bun.sh), for the web UI only

Copy `.env.example` to `.env` and set its values.

Run `make hooks` once per clone. New git worktrees then get a copy of `.env` automatically. Orca skips git hooks, so `orca.yaml` copies `.env` into worktrees Orca creates, once you approve its setup script in Orca.

## Run

- `make run:cli` starts the server and the terminal client.
- `make run:web` starts the server and the web dashboard on `WEB_URL`.
- `make run:eval` starts the server, runs the default suites in `evals/suites`, and saves the run to `evals/runs`. Pass eval flags with `EVAL_FLAGS`, for example `make run:eval EVAL_FLAGS='-strategy plan -tools bash'`.
- `make run:eval:market` runs the market suite against the fixture broker. `MARKET_TOOLS` picks the tools (default: all).

`.env` holds only `SERVER_URL`, `WEB_URL`, and the Alpaca keys. Everything else is chosen at runtime.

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
| `tools` | every tool the server can run | |
| `maxTurns` | 20 | 100 |
| `bashTimeoutS` | 120 | 3600 |
| `toolOutputMax` | 20000 | 200000 |
| `maxBarRows` | 10000 | 100000 |
| `maxOrderNotional` | 1000 | 100000 |

`make model` pulls only the default model. Pull any other model with `ollama pull` before you `/set model` to it.

## Tools

| Tool | Does | Needs |
| ---- | ---- | ----- |
| `bash` | Runs a command in the model workspace. Its environment has no `ALPACA_*` or `ANTHROPIC_*` variables. | model workspace |
| `bars` | Saves split- and dividend-adjusted price bars as a CSV in the model workspace's `data` folder. | model workspace, broker |
| `quote` | Latest bid and ask. | broker |
| `account` | Cash, equity, positions, open orders, and the market clock. | broker |
| `place_order` | Sends an order to the paper account. Orders worth more than `maxOrderNotional` dollars are refused. | broker |
| `cancel_order` | Cancels an open order. | broker |

The server takes these flags (`make server SERVER_FLAGS='...'`):

- `-model-workspace`: the model's own folder, default `~/.dari/model-workspace`. It must not contain this repository.
- `-order-log`: where every order and cancel is appended as JSON lines, default `~/.dari/orders.jsonl`. Each line records the model, the strategy, the order cap, and the harness commit. It must lie outside the model workspace.
- `-fixture <dir>`: use saved data with a fixed clock instead of Alpaca. Only the market eval uses this.

The broker is [Alpaca](https://alpaca.markets) whenever its keys are set. To get them:

1. Create a free account and open the paper-trading dashboard.
2. Generate an API key.
3. Set `ALPACA_API_KEY_ID` and `ALPACA_API_SECRET_KEY` in `.env`.

Without keys, the server starts without a broker, and only `bash` is available. Only the paper endpoint is supported. On the free plan, bars from the last 15 minutes are not available.

`bash` is not sandboxed, so a model can still read the keys from `.env` or the process list. Use paper keys only.

The CLI and web UI show market tool calls as `name {input}` lines.

## Dashboard

The web client is a Preact app with a header and two tabs. The open tab is kept in the URL (`#trade`, `#account`).

- **Header:** the broker, whether the market is open and when that changes next (re-checked every 30 seconds), the model and agent strategy in use, and equity.
- **Trade tab:** the chart and the chat side by side.
  - **Chart:** candles and volume for a symbol and timeframe, from the broker. An arrow marks each fill, at the bar and price where the order actually filled. Orders that are open, cancelled, expired, or rejected get no arrow. The chart switches to the symbol of the agent's latest `bars` or `place_order` call.
  - **Chat:**
    - Drag the divider to resize it; double-click the divider to reset. The `›` button collapses it to a rail, which shows a dot when a reply arrives. The browser remembers the width and whether it is collapsed.
    - Each tool call is a one-line card, such as `place_order buy 2 AAPL market → filled @ 102.00`. Click it to see the full input and output.
    - Replies render as markdown. Images and scripts are removed, and links open in a new tab.
    - Enter sends, and Shift+Enter adds a line. Up and Down step through what you sent.
    - While the agent works, a timer shows and you can keep typing.
- **Account tab:** cash, equity, positions, and the market clock, then the orders for the charted symbol. Each order shows who placed it: the model, from the order log, or "outside the agent" for orders placed another way. Orders the harness refused come from the order log.

The panels refresh after every reply, including failed ones, and when you press refresh. Without a broker, the header shows "no broker", the chart and account panels say so, and the chat still works.

The dashboard reads these server routes, which the CLI can use too:

| Route | Returns |
| ----- | ------- |
| `GET /market/bars?symbol=&timeframe=&start=&end=` | Bars from the broker. Without `start`, the range depends on the timeframe: 2 days of `1Min`, 7 of `5Min`, 20 of `15Min`, 60 of `1Hour`, a year of `1Day`. |
| `GET /market/account` | The account, as the `account` tool returns it. |
| `GET /orders?symbol=&since=` | The broker's order history (up to 500 orders), joined with the order log, plus the orders the harness rejected. |

Broker failures return `BROKER_REQUEST` with the broker's message.

The chat's tool-card tests read `web/client/session/testdata/tool-results.json`, which a Go test writes from the tools' real output. When a tool's output changes, run `UPDATE_GOLDEN=1 go test ./harness/tools` and check the cards.

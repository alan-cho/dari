# dari

## Requirements

- Go
- [Ollama](https://ollama.com)
- [Bun](https://bun.sh), for the web UI only

Copy `.env.example` to `.env` and set its values.

Run `make hooks` once per clone. New git worktrees then get a copy of `.env` automatically. Orca skips git hooks, so `orca.yaml` copies `.env` into worktrees Orca creates, once you approve its setup script in Orca.

## Run

- `make run:cli` starts the server and the terminal client.
- `make run:web` starts the server and the web client on `WEB_URL`.
- `make run:eval` starts the server, runs the default suites in `evals/suites`, and saves the run to `evals/runs`. Pass eval flags with `EVAL_FLAGS`, for example `make run:eval EVAL_FLAGS='-strategy plan -tools bash'`.
- `make run:eval:market` runs the market suite against the fixture broker. `MARKET_TOOLS` picks the tools (default: all).

`.env` holds only `SERVER_URL`, `WEB_URL`, and the Alpaca keys. Everything else is chosen at runtime.

## Settings

The CLI and web client send settings with every message. The server fills in whatever is not sent from its defaults, and checks every value.

- `/settings` shows the current settings and marks your changes.
- `/set <key> <value>` changes one, for example `/set strategy plan`, `/set tools bash,bars`, or `/set tools none`.
- `/reset <key>` goes back to the default, and `/reset` resets everything.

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

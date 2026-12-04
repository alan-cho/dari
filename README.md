# dari

## Requirements

- Go
- [Ollama](https://ollama.com)
- [Bun](https://bun.sh), for the web UI only

Copy `.env.example` to `.env` and set its values.

Run `make hooks` once per clone. New git worktrees, including ones Orca creates, then get a copy of `.env` automatically.

## Run

- `make run:cli` starts the server and the terminal client.
- `make run:web` starts the server and the web client on `WEB_URL`.
- `make run:eval` starts the server, runs the suites in `evals/suites`, and saves the run to `evals/runs`.

## Tools

Set `TOOLS` to a comma-separated list of tools the model may call. It is empty by default.

| Tool | Does |
| ---- | ---- |
| `bash` | Runs a command in `WORKSPACE`. Its environment has no `ALPACA_*` or `ANTHROPIC_*` variables. |
| `bars` | Saves split- and dividend-adjusted price bars as a CSV in `WORKSPACE/data`. |
| `quote` | Latest bid and ask. |
| `account` | Cash, equity, positions, open orders, and the market clock. |
| `place_order` | Sends an order to the paper account. Orders worth more than `MAX_ORDER_NOTIONAL` dollars are refused. |
| `cancel_order` | Cancels an open order. |

`WORKSPACE` must be a directory that does not contain this repository.

The market tools need:

- `BROKER`: `alpaca` for an [Alpaca](https://alpaca.markets) paper account, or `fixture` for saved data with a fixed clock.
- `MAX_BAR_ROWS` and `MAX_ORDER_NOTIONAL`.
- `ORDER_LOG`: where every order and cancel is appended as JSON lines. It must be outside `WORKSPACE`.

To use Alpaca:

1. Create a free account and open the paper-trading dashboard.
2. Generate an API key.
3. Set `ALPACA_API_KEY_ID` and `ALPACA_API_SECRET_KEY`.

Only the paper endpoint is supported. On the free plan, bars from the last 15 minutes are not available.

`bash` is not sandboxed, so a model can still read the keys from `.env` or the process list. Use paper keys only.

The CLI and web UI show market tool calls as `name {input}` lines.

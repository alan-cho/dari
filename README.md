# dari

## Requirements

- Go
- [Ollama](https://ollama.com)
- [Bun](https://bun.sh), for the web UI only

Copy `.env.example` to `.env` and set its values.

## Run

- `make run:cli` starts the server and the terminal client.
- `make run:web` starts the server and the web client on `WEB_URL`.
- `make run:eval` starts the server, runs the suites in `evals/suites`, and saves the run to `evals/runs`.

OLLAMA_URL := http://localhost:11434
OLLAMA_LOG := .ollama.log
OLLAMA_PID := .ollama.pid
DEFAULT_MODEL := llama3.2:3b
SERVER_BIN := .bin/server
EVAL_BIN := .bin/eval
LOG_DIR := .logs
SERVER_LOG := $(LOG_DIR)/.$(shell date +%Y%m%d-%H%M%S).server.log
SERVER_ENV := ANTHROPIC_BASE_URL=$(OLLAMA_URL) ANTHROPIC_API_KEY=ollama
START_SERVER = $(SERVER_ENV) $(SERVER_BIN) $(SERVER_FLAGS) >$(SERVER_LOG) 2>&1 & \
	trap "kill $$! 2>/dev/null" EXIT; \
	for attempt in $$(seq 20); do curl -s -o /dev/null $(SERVER_URL) && break; sleep 0.25; done; \
	curl -s -o /dev/null $(SERVER_URL) || { echo "dari server did not start, see $(SERVER_LOG)"; exit 1; };
-include .env
export

.PHONY: hooks check require-uv train\:prepare train\:run train\:export train\:check run\:cli run\:web run\:eval build-server build-eval require-free-ports require-bun server cli model serve stop

hooks:
	@git config core.hooksPath "$$(dirname "$$(git rev-parse --path-format=absolute --git-common-dir)")/.githooks"
	@echo "git hooks enabled from $$(git config core.hooksPath)"

check: require-bun require-uv
	@test -z "$$(gofmt -l harness)" || { gofmt -l harness; echo "run gofmt -w on the files above"; exit 1; }
	@go vet ./...
	@go build ./...
	@go test ./...
	@cd web && bun install --frozen-lockfile --silent
	@cd web && for config in client/tsconfig.json client/tsconfig.test.json server/tsconfig.json shared/tsconfig.json; do bunx --bun tsc --noEmit -p $$config || exit 1; done
	@cd web && bun test
	@cd model && uv run --frozen pytest -q

run\:cli: model build-server require-free-ports
	@$(START_SERVER) go run ./harness/cmd/cli

run\:web: model require-bun build-server require-free-ports
	@$(START_SERVER) cd web && bun install --silent && bun run dev

run\:eval: model build-server build-eval require-free-ports
	@$(START_SERVER) $(EVAL_BIN) $(EVAL_FLAGS)

DATASET ?= wikisql

train\:prepare: require-uv
	@cd model && uv run python -m dari_model.prepare $(DATASET)

train\:run: require-uv
	@cd model && uv run python -m dari_model.train $(DATASET) $(TRAIN_FLAGS)

train\:export: require-uv serve
	@test -n "$(RUN)" || { echo "set RUN to a folder in model/runs"; exit 1; }
	@cd model && uv run python -m dari_model.export $(RUN)

train\:check: require-uv serve
	@test -n "$(RUN)" || { echo "set RUN to a folder in model/runs"; exit 1; }
	@cd model && uv run python -m dari_model.check $(RUN)

build-eval:
	@go build -o $(EVAL_BIN) ./harness/cmd/eval

build-server:
	@go build -o $(SERVER_BIN) ./harness/cmd/server
	@mkdir -p $(LOG_DIR)

require-free-ports:
	@! curl -s -o /dev/null $(SERVER_URL) || { echo "$(SERVER_URL) is already in use, stop that process first"; exit 1; }
	@test -z "$(WEB_URL)" || ! curl -s -o /dev/null $(WEB_URL) || { echo "$(WEB_URL) is already in use, stop that process first"; exit 1; }

require-uv:
	@command -v uv >/dev/null || { echo "uv is not installed, see https://docs.astral.sh/uv"; exit 1; }

require-bun:
	@command -v bun >/dev/null || { echo "bun is not installed, see https://bun.sh"; exit 1; }

server: model build-server
	$(SERVER_ENV) $(SERVER_BIN) $(SERVER_FLAGS)

cli:
	go run ./harness/cmd/cli

model: serve
	@ollama show $(DEFAULT_MODEL) >/dev/null 2>&1 || ollama pull $(DEFAULT_MODEL)

serve:
	@curl -sf $(OLLAMA_URL)/api/version >/dev/null || { ollama serve >$(OLLAMA_LOG) 2>&1 & echo $$! >$(OLLAMA_PID); }
	@for attempt in $$(seq 20); do curl -sf $(OLLAMA_URL)/api/version >/dev/null && exit 0; sleep 0.5; done; \
		echo "ollama server did not start, see $(OLLAMA_LOG)"; exit 1

stop:
	@test -f $(OLLAMA_PID) && kill $$(cat $(OLLAMA_PID)) && rm $(OLLAMA_PID) || echo "no ollama server started by make"

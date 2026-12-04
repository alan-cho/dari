OLLAMA_URL := http://localhost:11434
OLLAMA_LOG := .ollama.log
OLLAMA_PID := .ollama.pid
SERVER_BIN := .bin/server
EVAL_BIN := .bin/eval
LOG_DIR := .logs
SERVER_LOG := $(LOG_DIR)/.$(shell date +%Y%m%d-%H%M%S).server.log
SERVER_ENV := ANTHROPIC_BASE_URL=$(OLLAMA_URL) ANTHROPIC_API_KEY=ollama
START_SERVER = $(SERVER_ENV) $(SERVER_BIN) >$(SERVER_LOG) 2>&1 & \
	trap "kill $$! 2>/dev/null" EXIT; \
	for attempt in $$(seq 20); do curl -s -o /dev/null $(SERVER_URL) && break; sleep 0.25; done; \
	curl -s -o /dev/null $(SERVER_URL) || { echo "dari server did not start, see $(SERVER_LOG)"; exit 1; };
-include .env
export

.PHONY: hooks check run\:cli run\:web run\:eval run\:eval\:market build-server build-eval require-free-ports require-bun server cli model serve stop require-model

hooks:
	@git config core.hooksPath "$$(dirname "$$(git rev-parse --path-format=absolute --git-common-dir)")/.githooks"
	@echo "git hooks enabled from $$(git config core.hooksPath)"

check: require-bun
	@test -z "$$(gofmt -l harness)" || { gofmt -l harness; echo "run gofmt -w on the files above"; exit 1; }
	@go vet ./...
	@go build ./...
	@go test ./...
	@cd web && bun install --frozen-lockfile --silent
	@cd web && for project in client server shared; do bunx --bun tsc --noEmit -p $$project/tsconfig.json || exit 1; done

run\:cli: model build-server require-free-ports
	@$(START_SERVER) go run ./harness/cmd/cli

run\:web: model require-bun build-server require-free-ports
	@$(START_SERVER) cd web && bun install --silent && bun run dev

run\:eval: model build-server build-eval require-free-ports
	@$(START_SERVER) $(EVAL_BIN)

MARKET_TOOLS ?= bash,bars,quote,account,place_order,cancel_order
MARKET_FIXTURE := $(CURDIR)/evals/suites/market/fixture

run\:eval\:market:
	@workspace=$$(mktemp -d); \
	case ",$(MARKET_TOOLS)," in *,bars,*) ;; *) mkdir -p $$workspace/data && cp $(MARKET_FIXTURE)/bars/*.csv $$workspace/data/ ;; esac; \
	$(MAKE) --no-print-directory run:eval SUITES=market TOOLS=$(MARKET_TOOLS) BROKER=fixture FIXTURE_DIR=$(MARKET_FIXTURE) \
		WORKSPACE=$$workspace ORDER_LOG=$(CURDIR)/$(LOG_DIR)/market-eval-$$(date +%Y%m%d-%H%M%S).orders.jsonl \
		MAX_BAR_ROWS=10000 MAX_ORDER_NOTIONAL=1000; \
	status=$$?; rm -rf $$workspace; exit $$status

build-eval:
	@go build -o $(EVAL_BIN) ./harness/cmd/eval

build-server:
	@go build -o $(SERVER_BIN) ./harness/cmd/server
	@mkdir -p $(LOG_DIR)

require-free-ports:
	@! curl -s -o /dev/null $(SERVER_URL) || { echo "$(SERVER_URL) is already in use, stop that process first"; exit 1; }
	@test -z "$(WEB_URL)" || ! curl -s -o /dev/null $(WEB_URL) || { echo "$(WEB_URL) is already in use, stop that process first"; exit 1; }

require-bun:
	@command -v bun >/dev/null || { echo "bun is not installed, see https://bun.sh"; exit 1; }

server: model
	$(SERVER_ENV) go run ./harness/cmd/server

cli:
	go run ./harness/cmd/cli

model: require-model serve
	@ollama show $(MODEL) >/dev/null 2>&1 || ollama pull $(MODEL)

serve:
	@curl -sf $(OLLAMA_URL)/api/version >/dev/null || { ollama serve >$(OLLAMA_LOG) 2>&1 & echo $$! >$(OLLAMA_PID); }
	@for attempt in $$(seq 20); do curl -sf $(OLLAMA_URL)/api/version >/dev/null && exit 0; sleep 0.5; done; \
		echo "ollama server did not start, see $(OLLAMA_LOG)"; exit 1

stop:
	@test -f $(OLLAMA_PID) && kill $$(cat $(OLLAMA_PID)) && rm $(OLLAMA_PID) || echo "no ollama server started by make"

require-model:
	@test -n "$(MODEL)" || { echo "set MODEL in .env or run: make server MODEL=<ollama model name>"; exit 1; }

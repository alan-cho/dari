# Plan: Web UI

Status: `COMPLETE`

Date: 2026-11-28

## Goal

Add a local, terminal-styled web page that chats with the agent through the plan 004 HTTP API, started by `make run:web`.

## Out of Scope

- Streaming responses
- Sessions or persistence across page reloads
- Authentication
- A production build or serving the page from the Go binary
- A UI library (React, Preact, etc.)
- Markdown rendering of replies

## Context

- *Initial problem:* the only frontend is the terminal REPL.
- *Currently built:* a stateless `POST /messages` API (plan 004) with wire types in `harness/api` and usage formatting in `harness/repl/usage.go`.
- *Missing:* a browser client for that contract, a dev server to host it, and a Makefile target to run everything together.

## Design

```
 Browser (web/index.html + web/main.ts)
   │ (1) POST /messages {messages, input}
   ▼
 Bun server (web/server.ts) on WEB_URL
   │ (2) serves index.html (with HMR) and forwards /messages to
   ▼
 Go server (harness/cmd/server) on SERVER_URL ──► agent.Send ──► model
   │ (3) 200 {messages, reply, usage} or 4xx/5xx {code, description}
   ▼
 Browser: on success it replaces the transcript, appends the reply and usage line, and updates previousTotal.
          On failure it keeps its state and appends the error line.
```

- `web/api.ts` mirrors `harness/api/types.go` and `api.Send`.
- `web/usage.ts` ports `harness/repl/usage.go` so the browser prints the same usage line as the CLI.
- `web/main.ts` is the REPL loop from `harness/repl/repl.go`, in DOM form.
- `web/server.ts` serves the page and forwards `/messages` to `SERVER_URL`, so the browser sees a single origin and the Go server needs no CORS.

## Pattern

- [Gateway Routing](https://learn.microsoft.com/en-us/azure/architecture/patterns/gateway-routing): the Bun server routes `/messages` to the Go API.
- [Static Content Hosting](https://learn.microsoft.com/en-us/azure/architecture/patterns/static-content-hosting) is the option to take once Go serves `bun build` output.
- [Backends for Frontends](https://learn.microsoft.com/en-us/azure/architecture/patterns/backends-for-frontends) stays rejected: the web UI uses the plan 004 contract unchanged.

## Accepted Decisions

- [2026-11-28] - The web UI lives in this repo under `web/`: `Go convention for web assets, and it matches make run:web`
- [2026-11-28] - Bun is the toolchain: `runs TS and serves HTML with hot reload in one binary, with no Node, npm, Vite or tsc`
- [2026-11-28] - ~~Vanilla TS with no UI library: `the page is one input and one scrolling log, and every DOM update stays explicit`~~ Superseded 2026-12-07 by plan 015: the web client adopts Preact once it grows into a tabbed dashboard.
- [2026-11-28] - Bun proxies /messages to the Go server: `same-origin in the browser, so the Go server has no browser-only CORS code`
- [2026-11-28] - Terminal-styled page that prints the CLI's usage line: `the web and CLI clients look and count the same`
- [2026-11-28] - `WEB_URL` is required and has no default: `follows the plan 004 decision on explicit configuration`

## Work Breakdown

| #   | Task                                                   | Completed |
| --- | ------------------------------------------------------ | --------- |
| 1   | Write `plans/005-web-ui.md`                            | `YES`     |
| 2   | Scaffold `web/` with Bun (package.json, tsconfig)      | `YES`     |
| 3   | Bun server: serve the page and proxy `/messages`       | `YES`     |
| 4   | Wire types, `send`, and usage helpers in TS            | `YES`     |
| 5   | Terminal-styled page and REPL loop                     | `YES`     |
| 6   | `make run:web`, `.env.example`, `.gitignore`, README   | `YES`     |

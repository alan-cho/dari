# Plan: UI Shell

Status: `COMPLETE`

Date: 2026-12-07

## Goal

Rebuild the web client on Preact as a tabbed app with a status header, resizable and collapsible panels, and a chat that shows tool calls as readable cards, renders markdown replies, takes multi-line input, and edits settings in a form. The chart (plan 016) and account (plan 017) features plug into this shell.

## Out of Scope

- New chart features: symbol picker, favorites, axis labels, ranges, line toggle, position line, indicators (plan 016)
- New account features: P&L, equity curve, order filters, click to chart (plan 017)
- Strategy reports and a Strategies tab (plan 018)
- Streaming replies, or stopping a running turn: the request stays one `POST /messages` (plan 004)
- Server-side sessions, or keeping the chat across page reloads
- Any change to the Go server's behavior, the CLI, or what the model sees. The only Go change is a golden-file test of tool results (task 4).
- A component library or CSS framework: plain CSS, as today
- Placing orders from the UI: only the agent trades (plan 014)
- Images in replies: the sanitizer removes them (see Risks)

## Context

- *Base:* this plan stacks on plan 014's dashboard, which is in open PR #13 (`feat/trading-dashboard`) and not yet on `main`. The branch `feat/ui-shell` starts from that branch and is rebased onto `main` once #13 merges. Everything below describes the code on #13.
- *Initial problem:* the user wants a much fuller UI. The current client is hand-written DOM code in TypeScript (`web/client/main.ts`, `web/client/panels/*.ts`, `web/client/terminal/*.ts`), chosen when the page was one terminal (plan 005: "Vanilla TS with no UI library"). The planned features (tabs, resizable panels, tool cards, a settings form, filters) would multiply that DOM code.
- *Currently built:*
  - One page with a fixed grid: chart, terminal, and account panels (`web/client/index.html`, `web/client/styles/dashboard.css`). The chart is `lightweight-charts` 5.3 (`web/client/panels/chart.ts`), which calls `fitContent()` after each load.
  - Pure, DOM-free modules:
    - `web/client/session/session.ts`: transcript transitions returning `{session, lines}`, where `Line` is `{kind, text}`. `replied` rebuilds the session from the one captured before the request, so it would undo overrides changed during a turn.
    - `commands.ts` (`/settings`, `/set`, `/reset`): `/set` keeps a value even when it equals the default.
    - `usage.ts` (the usage line), and `web/client/market/*` (candles, markers, orders, symbol), tested with `bun test` (plan 014).
  - The visible log is DOM only (`terminal/log.ts`): it is not part of any state.
  - The chat prints each tool call as `name {json}` and each result's first line (`web/client/session/tools.ts`). Tool result formats (`harness/tools`):
    - `bars`: first line `wrote <n> bars to data/<SYMBOL>_<TF>_<start>_<end>.csv`, then the first and last rows.
    - `quote`, `account`: one JSON object.
    - `place_order`, `cancel_order`: one JSON order. A line `warning: the order log was not written: …` follows if the log write failed. Alpaca market orders usually come back `accepted`, not `filled`.
    - `bash`: the command's output.
    - Errors: `is_error` with the message.
  - Replies are plain text in `<pre>`, so line breaks and aligned columns show as written. Input is a one-line `<input>` (`terminal/prompt.ts`), disabled while a request runs.
  - Settings: `GET /settings` returns `{defaults, limits, options: {strategy, tools}, broker}`. `POST /settings` validates overrides and returns one error whose `detail` names the first bad value in free text (`MergeSettings`, `harness/agent/settings.go`). The client keeps only overrides and sends them with each message (plan 013).
  - Without a broker, the read routes return `TOOL_UNAVAILABLE` (plan 014).
  - `make check` runs `bun install --frozen-lockfile`, typechecks `client/tsconfig.json` (`"types": []`, `**/*.ts`) and `client/tsconfig.test.json`, then runs `bun test`.
  - Bun bundles `client/index.html` and its scripts with HMR (`web/server/main.ts`). A check on 2026-12-07 with Bun 1.4.5 showed `Bun.build` on an HTML entry compiling `.tsx` through `preact/jsx-runtime` from the tsconfig, and `tsc` 7.0.2 typechecking it.
- *Missing:* a component framework, app state that includes the log, tabs, a status header, resizable and collapsible panels, tool cards, markdown rendering, multi-line input with history, and a settings form.

## Design

### Structure

```
 App (Preact, web/client/app.tsx)
   ├─ Header ─ broker · market open/closed and next open/close · model · agent strategy · equity
   ├─ Tabs ─ Trade | Account          (hash route: #trade, #account; Strategies joins in plan 018)
   └─ Tab content (every tab stays mounted; hidden tabs use display: none)
        Trade:   [ Chart panel ]│[ Chat panel ]   ← resizable divider; the chat collapses to a rail
        Account: [ Account and orders panel ]    (today's panel; plan 017 extends it)
 State: one pure reducer (web/client/state/app.ts), tested with bun test
   session   transcript, previousTotal, overrides
   log       entries: input | reply | usage | error | notice | toolCard
   busy      whether a request is running, and since when
   history   this session's sent inputs and the cursor
   data      account, settings info, bars, orders, and each one's load error
   layout    chat width, chat collapsed     ── localStorage "dari.layout"
```

- **Preact.** `preact` with hooks; no router or state library. Components are `.tsx`. `client/tsconfig.json` sets `"jsx": "react-jsx"` and `"jsxImportSource": "preact"`, and includes `**/*.tsx`. `preact` and the updated `bun.lock` land in the same commit, since `make check` installs with `--frozen-lockfile`.
- **Reducer.**
  - `session.ts` and `tools.ts` change: their transitions now return log entries for the reducer instead of DOM lines. `Line` becomes a `LogEntry` union with a `toolCard` variant.
  - A reply action merges only `transcript` and `previousTotal` into the current state. Overrides changed during a turn survive the reply.
  - Commands and settings changes are allowed while a request runs. Only Send is disabled.
  - The reducer, the transitions, and the pure helpers below are covered by `bun test`.
- **Migration first.** Task 2 rebuilds today's page in Preact with the same behavior before adding anything, so regressions show up against a known baseline. `lightweight-charts` mounts in a component through `useRef` and `useEffect`, created once and kept.
- **Browser storage.** One `storage.ts` wraps `localStorage` reads and writes in `try`/`catch`. When storage throws (disabled, or over quota), values live in memory for the session, and a one-time notice says layout will not be saved. Plan 016's favorites use the same wrapper.

### Layout

- **Tabs.** `Trade` (chart and chat) and `Account` (account and orders). The active tab follows `location.hash`, so a reload keeps it. Tabs use `role="tablist"` and switch with arrow keys.
- **Chart in a hidden tab.** The chart may be created while the Trade tab is hidden (a reload on `#account`), or receive bars while hidden. When the Trade tab becomes visible, the chart calls `fitContent()`, so it never keeps a 0-width fit.
- **Header.**
  - Broker comes from `GET /settings`; model and agent strategy from the merged settings.
  - Equity comes from the account, refreshed with the panels.
  - Market state is computed on the client by a pure `marketState(clock, now)` from the account's `next_open` and `next_close`, re-evaluated every 30 seconds. A page left open across the close then turns to "closed" on its own.
  - Each field shows "-" until loaded. A source that failed shows a red dot with the error as its tooltip. `TOOL_UNAVAILABLE` shows "no broker" in grey instead, since it is a state, not a failure.
- **Resizable chat.** A vertical divider dragged with pointer events sets the chat's width. A pure `clampWidth(width, viewport)` keeps it between 280 px and 60% of the viewport, on load and on window resize. Double-clicking the divider resets it.
- **Collapsible chat.** A button collapses the chat to a 32 px rail, with an unread dot when a reply arrives while it is collapsed. Collapsing gives the chart the full width. Width and collapsed state persist in `localStorage["dari.layout"]`, parsed by a pure `parseLayout` that returns the defaults on bad data.
- **Narrow screens.** Below 1100 px the Trade tab stacks chart over chat, and the divider is hidden.

### Chat

- **Tool cards.** A pure `toolCards(messages)` pairs each `tool_use` with its `tool_result` by id. It returns `{name, summary, input, output, warning, isError}`. A `tool_use` without a result cannot reach the client: on a turn-limit or other error the server returns no messages. The summaries:

  | Tool | Summary |
  | ---- | ------- |
  | `bash` | `$ <command>`, then the first output line |
  | `bars` | `<symbol> <timeframe> <start>…<end> → <n> bars`. Symbol, timeframe, and dates come from the file name in the first line (`<SYMBOL>_<TF>_<start>_<end>.csv`), the count from `wrote <n> bars` |
  | `quote` | `<symbol> bid <bid> ask <ask>` |
  | `account` | `equity <equity>, cash <cash>, <n> positions` |
  | `place_order` | `<side> <qty> <symbol> <type> → <status>`, plus `@ <fill price>` when filled |
  | `cancel_order` | `cancel <symbol> <side> <qty> → <status>` |
  | other | `<name> <compact input>` |

  - JSON results parse from the first line. Any later line becomes the card's `warning`, shown under the summary.
  - A result that does not parse falls back to the first line of the output, as today. An error result shows the tool name and its error message, in red.
  - A card is one line and expands on click to the full input (pretty JSON) and the full output (`<pre>`, scrollable).
- **Real result formats in tests.** A Go golden-file test in `harness/tools` runs every tool against the fixture broker in a temporary workspace: `bash`, `bars`, `quote`, `account`, `place_order` filled and queued, a rejected order, `cancel_order`, and an order whose log write fails. It writes the results to `web/client/session/testdata/tool-results.json` when `UPDATE_GOLDEN=1` is set, and otherwise fails if the file differs from the tools' current output. The `toolCards` tests read that file, so a change to a tool's output fails a test on one side or the other.
- **Markdown.**
  - Replies render with `marked` (`breaks: true`, `gfm: true`), so single line breaks stay breaks as they did in `<pre>`. The result passes through `DOMPurify.sanitize` with `img` forbidden, and a hook gives every link `target="_blank" rel="noopener noreferrer"`. User input and tool output stay plain text.
  - Forbidding images stops a reply from making the browser fetch a URL that could carry account data. A link opening in a new tab keeps the chat, which does not survive navigation.
  - If rendering throws, the reply shows as plain text. Code blocks keep the monospace font; tables use the panel's table style.
  - `renderMarkdown` is built by `createMarkdownRenderer(purifier)`. The browser passes the default DOMPurify, and `bun test` passes a DOMPurify bound to a `jsdom` window. Under test:
    - a reply with `<script>`, an `onerror` handler, `<img>`, and `javascript:` links comes out without them;
    - single line breaks become `<br>`;
    - links get the new-tab attributes.
- **Input.**
  - A `<textarea>` that grows to 8 lines: Enter sends, Shift+Enter adds a line.
  - Up and Down step through this session's sent inputs when the caret is on the first or last line, using the history state in the reducer.
  - While a request runs, typing and commands work but Send is disabled. A "working…" line with the elapsed seconds shows under the last entry.
- **Commands.** `/settings`, `/set`, and `/reset` keep working, through the same `commands.ts`.

### Settings panel

- A gear button in the chat header opens a form built from `GET /settings`:
  - `model`: text;
  - `strategy`: a select from `options.strategy`;
  - `tools`: checkboxes from `options.tools`;
  - each number: a number field with `min` 1 and `max` from `limits`.
- **Overrides.** Each field is either overridden or default, the same set `/set` and `/reset` edit.
  - The form opens with the session's current overrides.
  - Editing a field overrides it, even when the new value equals the default, matching `/set`.
  - Each field's reset control removes its override, matching `/reset <key>`.
  - A pure `formOverrides(state)` returns exactly the overridden fields.
- **Unavailable tools.** A saved `tools` override can name a tool this server cannot run (for example, no broker after a restart). Those tools show as checkboxes marked "not available on this server". They are kept unless unchecked, so Apply never drops one silently; the server then refuses them with its usual `TOOL_UNAVAILABLE` detail.
- **Apply.** Apply sends the overrides to `POST /settings`. On success they become the session's overrides, through the same reducer action as `/set`. On an error, the server's `detail` shows at the top of the form, since the response names no field. Number fields also enforce their `min` and `max` in the browser before sending.

## Pattern

- Component-based UI with a single reducer for app state, as in Preact's and React's guides. Pure state transitions stay outside components, so `bun test` covers them without a browser.
- Plan 014's Gateway Routing proxy is unchanged: the UI reads only through it.
- No eval is needed: no tool, prompt, or tool result changes. The golden-file test only records tool output.

## Accepted Decisions

- 2026-12-07 - The UI revision is split into three plans: 015 shell (framework, tabs, header, panels, chat, settings), 016 chart, 017 account; strategy reports move to 018: chosen by the user, so each PR stays reviewable.
- 2026-12-07 - The web client adopts Preact: chosen by the user. This supersedes plan 005's "Vanilla TS with no UI library" decision, marked there in task 1.
- 2026-12-07 - Replies render as markdown with `marked` and are sanitized with `DOMPurify`: chosen by the user; model replies are untrusted, so all HTML from them passes through the sanitizer.
- 2026-12-07 - Plan 015 stacks on PR #13 and rebases onto `main` after it merges: the shell rebuilds plan 014's page, which is not on `main` yet.
- 2026-12-07 - Plans run in order 015, 016, 017: 016 and 017 are designed against the Preact shell, so plan 016's draft is redone in its own review after 015.
- 2026-12-07 - Tabs stay mounted and hide with CSS; the chart re-fits when its tab is shown: the chart and chat keep their state.
- 2026-12-07 - The rebuild keeps today's behavior first (task 2), then adds features: regressions are caught against a known page.
- 2026-12-07 - The app reducer owns the log, and a reply merges only the transcript and token total: overrides changed during a turn survive the reply.
- 2026-12-07 - Images are removed from rendered replies, and links open in a new tab: a reply cannot make the browser fetch a URL carrying data, and following a link does not lose the chat.
- 2026-12-07 - Tool card tests read a golden file the Go tools generate: the TypeScript summaries break visibly when a tool's output changes.
- 2026-12-07 - The settings form follows `/set` semantics: an edited field is an override even at its default value, and unavailable tools are kept until unchecked.
- 2026-12-07 - The markdown tests use `jsdom`, not happy-dom: under happy-dom, DOMPurify 3.5.1 returned the input unchanged (scripts and handlers kept), so a happy-dom test would have passed on an unsanitized page. jsdom is the environment DOMPurify supports outside browsers.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | A model reply carrying `<img onerror>`, `<script>`, or `javascript:` links runs in the page once replies render as HTML. | BLOCKING | MITIGATED | `DOMPurify.sanitize` with `img` forbidden; a `bun test` with jsdom proves the dangerous parts are removed, and the bundled renderer was run in Chrome against the same payload. |
| 2 | The rebuild breaks behavior the user relies on: the usage line, error lines, `/` commands, refresh after every reply, the chart following the agent's symbol, the no-broker messages. | BLOCKING | MITIGATED | Task 2 is behavior-only, with reducer tests and a browser checklist of those behaviors. |
| 3 | Bun's HTML bundler does not apply `jsxImportSource` from the client tsconfig. | MINOR | MITIGATED | Checked with Bun 1.4.5 and `tsc` 7.0.2; task 2 confirms it under `client/tsconfig.json`. |
| 4 | A chart created or loaded in a hidden tab keeps a 0-width fit. | MINOR | MITIGATED | `fitContent()` runs when the Trade tab is shown; task 3 checks a reload on `#account`. |
| 5 | A saved layout from a larger screen leaves no room for the chart. | MINOR | MITIGATED | `clampWidth` on load and resize; `parseLayout` falls back to defaults. |
| 6 | Tool results change shape, and the summaries break. | MINOR | MITIGATED | Golden file generated by the Go tools and read by the TS tests; summaries fall back to the first line. |
| 7 | A second message races the first. | MINOR | MITIGATED | Send is disabled until the reply or error arrives. |
| 8 | `/set` or Apply during a running turn is undone when the reply arrives. | BLOCKING | MITIGATED | The reply action merges only `transcript` and `previousTotal`; a reducer test covers it. |
| 9 | The settings form drops a `/set` value equal to the default, or a tool the server cannot run now. | MINOR | MITIGATED | Form fields carry override state like `/set`; unavailable tools stay until unchecked. |
| 10 | A disabled or full `localStorage` throws on read and blanks the page. | MINOR | MITIGATED | `storage.ts` catches, keeps values in memory, and shows a one-time notice. |
| 11 | Markdown collapses single line breaks that `<pre>` used to keep. | MINOR | MITIGATED | `breaks: true`, covered by a test. |
| 12 | The `bars` and order summaries cannot be built from the results as they are. | MINOR | MITIGATED | `bars` reads the file name; order results parse the first line, with later lines as a warning. |
| 13 | Market open/closed goes stale on a page left open. | MINOR | MITIGATED | `marketState` is computed from the clock every 30 seconds. |
| 14 | Without a broker, the header shows red failure dots. | MINOR | MITIGATED | `TOOL_UNAVAILABLE` renders as "no broker" in grey. |
| 15 | Plan 016's draft describes the plain-DOM page this plan removes, and plan numbers in 014 and 016 disagree with this split. | MINOR | MITIGATED | Task 1 renumbers 014's strategy reports to 018 on PR #13's branch and marks 016's draft as needing a redesign on the shell. |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/015-ui-shell.md`; mark plan 005's vanilla-TS decision superseded; retitle plan 016 as the chart plan, noting its redesign on the shell; renumber strategy reports to 018 in plan 014 on PR #13's branch | YES |
| 2 | Add `preact` and `bun.lock`; tsconfig JSX; `storage.ts`; app reducer with the log, busy, and history state; rebuild today's page as components with the same behavior. Tests: reducer (reply keeps overrides set mid-turn, errors keep state, commands while busy), storage fallback. Browser checklist: usage line, error lines, `/` commands, refresh after replies, chart follow, no-broker messages | YES |
| 3 | Tabs with hash route, header with `marketState`, resizable and collapsible chat with persisted layout, chart re-fit on show. Tests: `clampWidth`, `parseLayout`, `marketState`. Browser check at wide and narrow widths, and a reload on `#account` | YES |
| 4 | Golden-file Go test of tool results; tool cards; `marked`, `dompurify`, and `jsdom` (dev) with `renderMarkdown`; multi-line input with history; working indicator. Tests: `toolCards` against the golden file, `renderMarkdown` sanitizing, line breaks, and links; history | YES |
| 5 | Settings panel. Tests: `formOverrides` (default-valued edits kept, reset removes, unavailable tools kept). Browser check: apply, server error at the top, reset, agreement with `/set` | YES |
| 6 | README: the tabs, the chat, and the settings panel | YES |

## Results

Checked in headless Chrome against the fixture broker (a copy with the market open) and against a server with no broker, with `llama3.2:3b`.

- **Rebuild (task 2).** The Preact page matched the old one on every checklist item:
  - the usage line and red error lines;
  - `/settings`, `/set`, a rejected `/set maxTurns 0`, and an unknown command;
  - a `TURN_LIMIT` failure;
  - the chart switching to BOLT after the agent bought it, with the fill arrow;
  - the position and order;
  - the "no broker" messages.
- **Layout (task 3).**
  - Dragging the divider resized the chat and saved the width. Collapsing gave the chart the full width.
  - A reply that arrived while the chat was collapsed lit the unread dot, and opening the chat cleared it.
  - A reload on `#account` showed the Account tab. The chart loaded while hidden, and fitted correctly when the Trade tab was shown.
  - Two bugs were found by these checks and fixed: `#trade { display: flex }` outranked `.view.hidden`, so the Trade view never hid, and an old `#terminal` rule centered the chat text.
  - Below 1100 px the header wraps and the chat stacks under the chart.
- **Chat (task 4).**
  - Cards summarized real `quote`, failed `place_order`, and `bash` calls. Clicking a card expanded it, and Up recalled the last input. While the agent worked, Send was disabled but typing was not.
  - The bundled renderer ran in Chrome against a reply carrying `<img onerror>`, `<script>`, `<svg onload>`, and a `javascript:` link. All four were removed and the page title stayed unchanged.
- **Settings (task 5).**
  - `/set maxTurns 20` (the default) showed as set in the form.
  - An over-limit number was flagged inline and blocked Apply. An empty model showed the server's `BAD_REQUEST` at the top.
  - Apply logged a notice, and `/settings` agreed with the form.
- **Deviations.**
  - The form's state is the overrides object itself, with pure helpers (`setNumber`, `setText`, `resetField`, `toggleTool`, `toolChoices`), instead of a single `formOverrides`.
  - Markdown tests use `jsdom`, not happy-dom (see Accepted Decisions).

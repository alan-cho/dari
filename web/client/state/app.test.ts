import { describe, expect, test } from "bun:test";
import type { Message, SendResponse } from "../../shared/api.ts";
import { initialState, reduce, type AppState } from "./app.ts";
import { idle, loaded } from "./loadable.ts";

const userTurn: Message = { role: "user", blocks: [{ type: "text", text: "hi" }] };

function reply(text: string): SendResponse {
  return {
    messages: [userTurn, { role: "assistant", blocks: [{ type: "text", text }] }],
    reply: text,
    usage: { prompt: 100, output: 20 },
    settings: { model: "m", maxTokens: 1, strategy: "single", thinking: "auto", tools: [], maxTurns: 1, bashTimeoutS: 1, toolOutputMax: 1, maxBarRows: 1, maxOrderNotional: 1 },
  };
}

const run = (state: AppState, ...actions: Parameters<typeof reduce>[1][]) => actions.reduce(reduce, state);

describe("reduce", () => {
  test("a reply keeps overrides set while the request was running", () => {
    const state = run(
      initialState,
      { type: "submitted", input: "hi", at: 1 },
      { type: "configured", input: "/set maxTurns 5", overrides: { maxTurns: 5 }, lines: ["maxTurns: 5 (set)"] },
      { type: "replied", response: reply("hello") },
    );
    expect(state.session.overrides).toEqual({ maxTurns: 5 });
    expect(state.session.transcript).toHaveLength(2);
    expect(state.busySince).toBeUndefined();
    expect(state.log.map((line) => line.kind)).toEqual(["input", "input", "reply", "reply", "usage"]);
  });

  test("a failure keeps the transcript and records the error", () => {
    const state = run(
      initialState,
      { type: "submitted", input: "hi", at: 1 },
      { type: "replied", response: reply("hello") },
      { type: "submitted", input: "again", at: 2 },
      { type: "failed", error: new Error("TURN_LIMIT: model reached the turn limit") },
    );
    expect(state.session.transcript).toHaveLength(2);
    expect(state.busySince).toBeUndefined();
    expect(state.log.at(-1)).toEqual({ kind: "error", text: "TURN_LIMIT: model reached the turn limit" });
  });

  test("submitting marks the state busy and records the input in history", () => {
    const state = run(initialState, { type: "submitted", input: "hi", at: 42 });
    expect(state.busySince).toBe(42);
    expect(state.history).toEqual(["hi"]);
  });

  test("a rejected command leaves the overrides alone", () => {
    const state = run(
      initialState,
      { type: "configured", input: "/set maxTurns 5", overrides: { maxTurns: 5 }, lines: [] },
      { type: "rejected", input: "/set maxTurns 0", error: new Error("BAD_REQUEST") },
    );
    expect(state.session.overrides).toEqual({ maxTurns: 5 });
    expect(state.log.at(-1)?.kind).toBe("error");
  });

  test("dashboard loads merge without dropping other panels' data", () => {
    const account = { cash: 1, equity: 1, buying_power: 1, positions: [], open_orders: [], clock: { now: "", is_open: false, next_open: "", next_close: "" } };
    const state = run(initialState, { type: "dashboardLoaded", data: { account: loaded(account) } }, { type: "dashboardLoaded", data: { orders: loaded({ orders: [], rejected: [], truncated: false, skipped: 0 }) } });
    expect(state.data.account.status).toBe("ok");
    expect(state.data.orders.status).toBe("ok");
    expect(state.data.bars.status).toBe("idle");
  });
});

describe("settings form apply", () => {
  test("replaces the overrides and logs a notice, keeping the transcript", () => {
    const state = run(
      initialState,
      { type: "submitted", input: "hi", at: 1 },
      { type: "replied", response: reply("hello") },
      { type: "settingsApplied", overrides: { tools: [] }, text: "settings applied: tools none" },
    );
    expect(state.session.overrides).toEqual({ tools: [] });
    expect(state.session.transcript).toHaveLength(2);
    expect(state.log.at(-1)).toEqual({ kind: "notice", text: "settings applied: tools none" });
  });
});

describe("chart loads", () => {
  const bars = (symbol: string) => loaded({ symbol, timeframe: "1Day" as const, start: "", end: "", bars: [], truncated: false });
  const orders = loaded({ orders: [], rejected: [], truncated: false, skipped: 0 });

  test("keeps a load for the current view", () => {
    const state = run(initialState, { type: "chartChosen", change: { symbol: "ACME" } });
    const next = reduce(state, { type: "chartLoaded", view: state.chart, data: { bars: bars("ACME"), orders } });
    expect(next.data.bars).toEqual(bars("ACME"));
  });

  test("drops a load for a view the user has left", () => {
    const first = run(initialState, { type: "chartChosen", change: { symbol: "ACME", range: "5Y" } });
    const second = reduce(first, { type: "chartChosen", change: { range: "1D" } });
    const next = reduce(second, { type: "chartLoaded", view: first.chart, data: { bars: bars("ACME"), orders } });
    expect(next.data.bars).toEqual(idle);
  });

  test("keeps a load after a change that needs no reload", () => {
    const first = run(initialState, { type: "chartChosen", change: { symbol: "ACME" } });
    const second = reduce(first, { type: "chartChosen", change: { kind: "line" } });
    const next = reduce(second, { type: "chartLoaded", view: first.chart, data: { bars: bars("ACME"), orders } });
    expect(next.data.bars).toEqual(bars("ACME"));
  });
});

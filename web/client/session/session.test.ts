import { describe, expect, test } from "bun:test";
import type { Message } from "../../shared/api.ts";
import golden from "./testdata/tool-results.json";
import { startHistory, stepHistory } from "./history.ts";
import { toolCards } from "./tools.ts";

type GoldenResult = { name: string; input: unknown; content: string; is_error: boolean };

function cardsFor(results: GoldenResult[]) {
  const messages: Message[] = results.flatMap((result, index): Message[] => [
    { role: "assistant", blocks: [{ type: "tool_use", id: `t${index}`, name: result.name, input: result.input }] },
    { role: "user", blocks: [{ type: "tool_result", tool_use_id: `t${index}`, content: result.content, is_error: result.is_error }] },
  ]);
  return toolCards(messages);
}

describe("toolCards on the tools' real results", () => {
  const cards = cardsFor(golden as GoldenResult[]);
  test("summarizes every result in the golden file", () => {
    expect(cards.map((card) => [card.name, card.summary, card.isError])).toEqual([
      ["bash", "$ echo hello && echo world → exit 0 · hello", false],
      ["bash", "$ echo broken >&2; exit 3 → exit 3 · broken", true],
      ["bars", "AAPL 1Day 2025-06-03…2026-06-03 → 3 bars", false],
      ["quote", "AAPL bid 102 ask 102", false],
      ["quote", "unknown symbol: MSFT", true],
      ["place_order", "buy 2 AAPL market → filled @ 102.00", false],
      ["place_order", "buy 1 AAPL limit 50 → accepted", false],
      ["place_order", "order is worth $10200.00 (100 × $102.00), above the $1000 limit per order", true],
      ["cancel_order", "cancel AAPL buy 1 → canceled", false],
      ["account", "equity $1,000.00, cash $796.00, 1 position", false],
      ["place_order", "sell 1 AAPL market → filled @ 102.00", false],
    ]);
  });

  test("moves lines after a JSON result into the warning", () => {
    expect(cards.at(-1)?.warning).toStartWith("warning: the order log was not written");
    expect(cards.slice(0, -1).every((card) => card.warning === undefined)).toBe(true);
  });

  test("keeps the full output for expanding", () => {
    expect(cards[0]?.output).toBe("exit code: 0\nhello\nworld\n");
  });
});

describe("toolCards fallbacks", () => {
  const call = (name: string, input: unknown, content: string, is_error = false): Message[] => [
    { role: "assistant", blocks: [{ type: "tool_use", id: "x", name, input }] },
    { role: "user", blocks: [{ type: "tool_result", tool_use_id: "x", content, is_error }] },
  ];
  test.each([
    ["falls back to the first line when JSON does not parse", call("place_order", {}, "not json\nmore"), "not json"],
    ["shows a bash timeout's first line", call("bash", { command: "sleep 9" }, "timed out after 1s and was killed\n", true), "$ sleep 9 → timed out after 1s and was killed"],
    ["shows an unknown tool with its input", call("future_tool", { a: 1 }, ""), 'future_tool {"a":1}'],
    ["marks bars truncation", call("bars", {}, "wrote 2 bars to data/AAPL_1Hour_20260101_20260102.csv\nfirst: x\nlast: y\ntruncated at 2 rows: request the range after the last row in another call"), "AAPL 1Hour 2026-01-01…2026-01-02 → 2 bars (truncated)"],
  ])("%s", (_name, messages, want) => {
    expect(toolCards(messages)[0]?.summary).toBe(want);
  });
});

describe("stepHistory", () => {
  const history = ["first", "second"];
  test("walks back through sent inputs and returns to the draft", () => {
    let state = { cursor: startHistory(history, ""), text: "" };
    state = stepHistory(history, state.cursor, -1, "typing");
    expect(state.text).toBe("second");
    state = stepHistory(history, state.cursor, -1, state.text);
    expect(state.text).toBe("first");
    state = stepHistory(history, state.cursor, -1, state.text);
    expect(state.text).toBe("first");
    state = stepHistory(history, state.cursor, 1, state.text);
    state = stepHistory(history, state.cursor, 1, state.text);
    expect(state.text).toBe("typing");
  });

  test("does nothing without history", () => {
    expect(stepHistory([], startHistory([], "x"), -1, "x").text).toBe("x");
  });
});

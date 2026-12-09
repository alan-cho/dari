import { describe, expect, test } from "bun:test";
import { describeOverrides, modelSummary, resetField, setNumber, setText, toggleTool, toolChoices, type Defaults } from "./settingsForm.ts";

const defaults: Defaults = {
  model: "llama3.2:3b", maxTokens: 4096, strategy: "single", thinking: "auto", tools: ["bash", "bars"], maxTurns: 20,
  bashTimeoutS: 120, toolOutputMax: 20000, maxBarRows: 10000, maxOrderNotional: 1000,
};

describe("settings form", () => {
  test("keeps an edit equal to the default as an override, like /set", () => {
    expect(setNumber({}, "maxTurns", "20", 100).form).toEqual({ maxTurns: 20 });
    expect(setText({}, "strategy", "single")).toEqual({ strategy: "single" });
  });

  test.each([
    ["rejects text", "abc"],
    ["rejects zero", "0"],
    ["rejects a value over the limit", "101"],
    ["rejects a decimal", "2.5"],
  ])("%s for a number field", (_name, raw) => {
    const result = setNumber({ maxTurns: 5 }, "maxTurns", raw, 100);
    expect(result.error).toBeDefined();
    expect(result.form).toEqual({ maxTurns: 5 });
  });

  test.each([
    ["leaves thinking out when it is left to the model", "auto", "llama3.2:3b · single"],
    ["names thinking when it is set", "off", "llama3.2:3b · single · thinking off"],
  ])("%s in the header summary", (_name, thinking, summary) => {
    expect(modelSummary({ ...defaults, thinking })).toBe(summary);
  });

  test("reset removes only that override, like /reset <key>", () => {
    expect(resetField({ maxTurns: 5, model: "x" }, "maxTurns")).toEqual({ model: "x" });
  });

  test("toggling a tool starts from the defaults and records the full list", () => {
    expect(toggleTool({}, defaults, "bash")).toEqual({ tools: ["bars"] });
    expect(toggleTool({ tools: [] }, defaults, "quote")).toEqual({ tools: ["quote"] });
  });

  test("keeps a saved tool the server cannot run, marked unavailable", () => {
    expect(toolChoices({ tools: ["bash", "place_order"] }, defaults, ["bash", "bars"])).toEqual([
      { name: "bash", checked: true, available: true },
      { name: "bars", checked: false, available: true },
      { name: "place_order", checked: true, available: false },
    ]);
  });

  test("describes what was applied", () => {
    expect(describeOverrides({ tools: [], maxTurns: 5 })).toBe("settings applied: maxTurns 5, tools none");
    expect(describeOverrides({})).toBe("settings reset to defaults");
  });
});

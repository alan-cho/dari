import type { Settings } from "../../shared/api.ts";

export type Overrides = Settings;

export type CommandResult = {
  overrides: Overrides;
  lines: string[];
  error?: string;
};

const noTools = "none";
export const commandHelp = "commands: /settings, /set <key> <value>, /reset [key]";

export function isCommand(line: string): boolean {
  return line.startsWith("/");
}

export function runCommand(line: string, current: Overrides, defaults: Required<Settings>): CommandResult {
  const [name = "", key, ...rest] = line.trim().split(/\s+/);
  if (name === "/settings" && key === undefined) {
    return { overrides: current, lines: formatSettings(defaults, current) };
  }
  if (name === "/set" && key !== undefined && rest.length > 0) {
    return set(current, defaults, key, rest.join(" "));
  }
  if (name === "/reset" && rest.length === 0) {
    return reset(current, defaults, key);
  }
  return { overrides: current, lines: [commandHelp] };
}

function set(current: Overrides, defaults: Required<Settings>, key: string, raw: string): CommandResult {
  if (!isSettingKey(defaults, key)) {
    return { overrides: current, lines: [], error: unknownSetting(defaults, key) };
  }
  const value = parseValue(defaults[key], raw);
  if (value === undefined) {
    return { overrides: current, lines: [], error: `${key}: "${raw}" is not a whole number` };
  }
  return { overrides: { ...current, [key]: value }, lines: [`${key}: ${formatValue(value)} (set)`] };
}

function reset(current: Overrides, defaults: Required<Settings>, key: string | undefined): CommandResult {
  if (key === undefined) {
    return { overrides: {}, lines: ["all settings reset to defaults"] };
  }
  if (!isSettingKey(defaults, key)) {
    return { overrides: current, lines: [], error: unknownSetting(defaults, key) };
  }
  const { [key]: _removed, ...rest } = current;
  return { overrides: rest, lines: [`${key} reset to default`] };
}

function parseValue(fallback: unknown, raw: string): string | number | string[] | undefined {
  if (typeof fallback === "number") {
    return /^-?\d+$/.test(raw) ? Number(raw) : undefined;
  }
  if (Array.isArray(fallback)) {
    return raw === noTools ? [] : raw.split(",").map((item) => item.trim()).filter((item) => item !== "");
  }
  return raw;
}

function isSettingKey(defaults: Required<Settings>, key: string): key is keyof Settings {
  return Object.hasOwn(defaults, key);
}

function unknownSetting(defaults: Required<Settings>, key: string): string {
  return `unknown setting "${key}"; settings: ${Object.keys(defaults).sort().join(", ")}`;
}

export function formatSettings(defaults: Required<Settings>, current: Overrides): string[] {
  return Object.keys(defaults)
    .sort()
    .map((key) => {
      const overridden = Object.hasOwn(current, key);
      const value = overridden ? current[key as keyof Settings] : defaults[key as keyof Settings];
      return `${key}: ${formatValue(value)}${overridden ? " (set)" : ""}`;
    });
}

function formatValue(value: unknown): string {
  return typeof value === "string" ? value : JSON.stringify(value);
}

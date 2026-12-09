import type { Settings } from "../../shared/api.ts";

export type SettingKey = keyof Settings;
export type SettingsForm = Settings;
export type Defaults = Required<Settings>;

export type ToolChoice = {
  name: string;
  checked: boolean;
  available: boolean;
};

export const numberKeys = ["maxTokens", "maxTurns", "bashTimeoutS", "toolOutputMax", "maxBarRows", "maxOrderNotional"] as const;

export type NumberKey = (typeof numberKeys)[number];

export function effective(form: SettingsForm, defaults: Defaults): Defaults {
  return { ...defaults, ...form };
}

export function setText(form: SettingsForm, key: "model" | "strategy" | "thinking", value: string): SettingsForm {
  return { ...form, [key]: value };
}

export function setNumber(form: SettingsForm, key: NumberKey, raw: string, limit: number | undefined): { form: SettingsForm; error?: string } {
  if (!/^\d+$/.test(raw.trim())) {
    return { form, error: `${key}: enter a whole number` };
  }
  const value = Number(raw.trim());
  if (value < 1 || (limit !== undefined && value > limit)) {
    return { form, error: `${key}: must be between 1 and ${limit ?? "its limit"}` };
  }
  return { form: { ...form, [key]: value } };
}

export function modelSummary(settings: Defaults): string {
  const parts = [settings.model, settings.strategy];
  return (settings.thinking === "auto" ? parts : [...parts, `thinking ${settings.thinking}`]).join(" · ");
}

export function resetField(form: SettingsForm, key: SettingKey): SettingsForm {
  const { [key]: _removed, ...rest } = form;
  return rest;
}

export function toolChoices(form: SettingsForm, defaults: Defaults, available: string[]): ToolChoice[] {
  const selected = effective(form, defaults).tools;
  const names = [...available, ...selected.filter((name) => !available.includes(name))];
  return names.map((name) => ({ name, checked: selected.includes(name), available: available.includes(name) }));
}

export function toggleTool(form: SettingsForm, defaults: Defaults, name: string): SettingsForm {
  const selected = effective(form, defaults).tools;
  const tools = selected.includes(name) ? selected.filter((tool) => tool !== name) : [...selected, name];
  return { ...form, tools };
}

export function describeOverrides(form: SettingsForm): string {
  const keys = Object.keys(form).sort() as SettingKey[];
  if (keys.length === 0) {
    return "settings reset to defaults";
  }
  return `settings applied: ${keys.map((key) => `${key} ${formatValue(form[key])}`).join(", ")}`;
}

function formatValue(value: unknown): string {
  if (Array.isArray(value)) {
    return value.length === 0 ? "none" : value.join(",");
  }
  return String(value);
}

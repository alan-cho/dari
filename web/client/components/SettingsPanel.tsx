import type { ComponentChildren } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { Settings, SettingsInfo } from "../../shared/api.ts";
import { getSettings } from "../api/send.ts";
import { messageOf } from "../format.ts";
import { describeOverrides, effective, numberKeys, resetField, setNumber, setText, toggleTool, toolChoices, type SettingKey, type SettingsForm } from "../state/settingsForm.ts";

type Props = {
  overrides: Settings;
  onApply: (overrides: Settings, summary: string) => Promise<void>;
  onClose: () => void;
};

export function SettingsPanel({ overrides, onApply, onClose }: Props) {
  const [info, setInfo] = useState<SettingsInfo | undefined>(undefined);
  const [form, setForm] = useState<SettingsForm>(overrides);
  const [error, setError] = useState<string | undefined>(undefined);
  const [fieldErrors, setFieldErrors] = useState<Partial<Record<SettingKey, string>>>({});
  const [applying, setApplying] = useState(false);
  useEffect(() => {
    getSettings().then(setInfo, (failure) => setError(messageOf(failure)));
  }, []);

  if (info === undefined) {
    return (
      <div id="settings" class="settings">
        <Bar onClose={onClose} />
        <p class={error === undefined ? "muted" : "error"}>{error ?? "loading settings…"}</p>
      </div>
    );
  }
  const defaults = info.defaults;
  const values = effective(form, defaults);
  const overridden = (key: SettingKey) => Object.hasOwn(form, key);
  const reset = (key: SettingKey) => {
    setForm(resetField(form, key));
    setFieldErrors({ ...fieldErrors, [key]: undefined });
  };
  const apply = async (event: Event) => {
    event.preventDefault();
    setApplying(true);
    setError(undefined);
    try {
      await onApply(form, describeOverrides(form));
      onClose();
    } catch (failure) {
      setError(messageOf(failure));
    } finally {
      setApplying(false);
    }
  };

  return (
    <form id="settings" class="settings" onSubmit={apply}>
      <Bar onClose={onClose} />
      {error === undefined ? null : <p class="error">{error}</p>}
      <Row label="model" overridden={overridden("model")} fallback={defaults.model} onReset={() => reset("model")}>
        <input value={values.model} onInput={(event) => setForm(setText(form, "model", event.currentTarget.value))} />
      </Row>
      <Row label="strategy" overridden={overridden("strategy")} fallback={defaults.strategy} onReset={() => reset("strategy")}>
        <select value={values.strategy} onChange={(event) => setForm(setText(form, "strategy", event.currentTarget.value))}>
          {info.options.strategy.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </select>
      </Row>
      <Row label="thinking" overridden={overridden("thinking")} fallback={defaults.thinking} onReset={() => reset("thinking")}>
        <select value={values.thinking} onChange={(event) => setForm(setText(form, "thinking", event.currentTarget.value))}>
          {info.options.thinking.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </select>
      </Row>
      <Row label="tools" overridden={overridden("tools")} fallback={defaults.tools.join(", ") || "none"} onReset={() => reset("tools")}>
        <span class="tool-choices">
          {toolChoices(form, defaults, info.options.tools).map((choice) => (
            <label key={choice.name} class={choice.available ? "" : "error"} title={choice.available ? "" : "not available on this server"}>
              <input type="checkbox" checked={choice.checked} onChange={() => setForm(toggleTool(form, defaults, choice.name))} /> {choice.name}
              {choice.available ? "" : " (not available on this server)"}
            </label>
          ))}
        </span>
      </Row>
      {numberKeys.map((key) => (
        <Row key={key} label={key} overridden={overridden(key)} fallback={String(defaults[key])} onReset={() => reset(key)} error={fieldErrors[key]}>
          <input
            type="number"
            min={1}
            max={info.limits[key]}
            value={values[key]}
            onChange={(event) => {
              const result = setNumber(form, key, event.currentTarget.value, info.limits[key]);
              setForm(result.form);
              setFieldErrors({ ...fieldErrors, [key]: result.error });
            }}
          />
        </Row>
      ))}
      <div class="settings-actions">
        <button type="submit" disabled={applying || Object.values(fieldErrors).some((message) => message !== undefined)}>
          {applying ? "applying…" : "apply"}
        </button>
        <button type="button" onClick={() => setForm({})}>
          reset all
        </button>
        <button type="button" onClick={onClose}>
          cancel
        </button>
      </div>
    </form>
  );
}

function Bar({ onClose }: { onClose: () => void }) {
  return (
    <div class="settings-bar">
      <span class="muted">settings for this chat</span>
      <button type="button" aria-label="close settings" onClick={onClose}>
        ×
      </button>
    </div>
  );
}

function Row({ label, overridden, fallback, onReset, error, children }: { label: string; overridden: boolean; fallback: string; onReset: () => void; error?: string | undefined; children: ComponentChildren }) {
  return (
    <div class="settings-row">
      <span class="label">{label}</span>
      <span class="control">
        {children}
        {error === undefined ? null : <span class="error">{error}</span>}
      </span>
      <span class="state">
        {overridden ? (
          <button type="button" title={`reset to ${fallback}`} onClick={onReset}>
            reset
          </button>
        ) : (
          <span class="muted">default</span>
        )}
      </span>
    </div>
  );
}

import { useState } from "preact/hooks";
import type { Settings } from "../../shared/api.ts";
import type { Line } from "../session/session.ts";
import { SettingsPanel } from "./SettingsPanel.tsx";
import { Terminal } from "./Terminal.tsx";

type Props = {
  log: Line[];
  busySince: number | undefined;
  history: string[];
  collapsed: boolean;
  unread: boolean;
  onToggle: () => void;
  onInput: (input: string) => void;
  overrides: Settings;
  onApplySettings: (overrides: Settings, summary: string) => Promise<void>;
};

export function ChatPanel({ log, busySince, history, collapsed, unread, onToggle, onInput, overrides, onApplySettings }: Props) {
  const [settingsOpen, setSettingsOpen] = useState(false);
  if (collapsed) {
    return (
      <section id="chat" class="panel collapsed">
        <button class="rail" title="show chat" aria-label="show chat" onClick={onToggle}>
          ‹{unread ? <span class="dot unread" aria-label="unread reply" /> : null}
        </button>
      </section>
    );
  }
  return (
    <section id="chat" class="panel">
      <div class="panel-bar">
        <span class="muted">chat</span>
        <span class="panel-actions">
          <button title="settings" aria-label="settings" aria-expanded={settingsOpen} onClick={() => setSettingsOpen(!settingsOpen)}>
            ⚙
          </button>
          <button title="hide chat" aria-label="hide chat" onClick={onToggle}>
            ›
          </button>
        </span>
      </div>
      {settingsOpen ? <SettingsPanel overrides={overrides} onApply={onApplySettings} onClose={() => setSettingsOpen(false)} /> : null}
      <Terminal log={log} busySince={busySince} history={history} onInput={onInput} />
    </section>
  );
}

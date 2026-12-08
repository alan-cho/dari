import type { Line } from "../session/session.ts";
import { Terminal } from "./Terminal.tsx";

type Props = {
  log: Line[];
  busySince: number | undefined;
  history: string[];
  collapsed: boolean;
  unread: boolean;
  onToggle: () => void;
  onInput: (input: string) => void;
};

export function ChatPanel({ log, busySince, history, collapsed, unread, onToggle, onInput }: Props) {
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
        <button title="hide chat" aria-label="hide chat" onClick={onToggle}>
          ›
        </button>
      </div>
      <Terminal log={log} busySince={busySince} history={history} onInput={onInput} />
    </section>
  );
}

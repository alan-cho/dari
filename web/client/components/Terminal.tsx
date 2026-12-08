import { useEffect, useRef, useState } from "preact/hooks";
import { startHistory, stepHistory, type HistoryCursor } from "../session/history.ts";
import { renderMarkdown } from "../session/markdown.ts";
import type { Line } from "../session/session.ts";
import type { ToolCard } from "../session/tools.ts";

const maxInputLines = 8;

type Props = {
  log: Line[];
  busySince: number | undefined;
  history: string[];
  onInput: (input: string) => void;
};

export function Terminal({ log, busySince, history, onInput }: Props) {
  const [draft, setDraft] = useState("");
  const [cursor, setCursor] = useState<HistoryCursor>(() => startHistory(history, ""));
  const end = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLTextAreaElement>(null);
  const busy = busySince !== undefined;
  useEffect(() => end.current?.scrollIntoView({ block: "end" }), [log.length, busy]);
  useEffect(() => setCursor(startHistory(history, "")), [history.length]);
  useEffect(() => field.current?.focus(), []);

  const send = () => {
    const input = draft.trim();
    if (input === "" || busy) {
      return;
    }
    setDraft("");
    onInput(input);
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const target = event.currentTarget as HTMLTextAreaElement;
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      send();
      return;
    }
    const onFirstLine = !target.value.slice(0, target.selectionStart).includes("\n");
    const onLastLine = !target.value.slice(target.selectionEnd).includes("\n");
    const step = event.key === "ArrowUp" && onFirstLine ? -1 : event.key === "ArrowDown" && onLastLine ? 1 : 0;
    if (step !== 0 && history.length > 0) {
      event.preventDefault();
      const next = stepHistory(history, cursor, step, target.value);
      setCursor(next.cursor);
      setDraft(next.text);
    }
  };

  return (
    <div id="terminal">
      <pre class="banner">$ dari</pre>
      <section id="log">
        {log.map((line, index) => (
          <Entry key={index} line={line} />
        ))}
        {busy ? <Working since={busySince} /> : null}
        <div ref={end} />
      </section>
      <form
        id="prompt"
        onSubmit={(event) => {
          event.preventDefault();
          send();
        }}
      >
        <label for="input">&gt;</label>
        <textarea
          id="input"
          ref={field}
          rows={Math.min(Math.max(draft.split("\n").length, 1), maxInputLines)}
          autocomplete="off"
          spellcheck={false}
          placeholder={busy ? "working… you can type, Enter sends when done" : "message, or /settings · Shift+Enter for a new line"}
          value={draft}
          onInput={(event) => setDraft(event.currentTarget.value)}
          onKeyDown={onKeyDown}
        />
        <button type="submit" disabled={busy || draft.trim() === ""}>
          send
        </button>
      </form>
    </div>
  );
}

function Entry({ line }: { line: Line }) {
  if (line.kind === "tool") {
    return <Card card={line.card} />;
  }
  if (line.kind === "reply") {
    const html = renderMarkdown(line.text);
    return html === undefined ? <pre class="reply">{line.text}</pre> : <div class="reply markdown" dangerouslySetInnerHTML={{ __html: html }} />;
  }
  return <pre class={line.kind}>{line.text}</pre>;
}

function Card({ card }: { card: ToolCard }) {
  return (
    <details class={card.isError ? "tool-card failed" : "tool-card"}>
      <summary>
        <span class="tool-name">{card.name}</span> {card.summary}
      </summary>
      {card.warning === undefined ? null : <p class="error">{card.warning}</p>}
      <div class="tool-detail">
        <span class="muted">input</span>
        <pre>{JSON.stringify(card.input, null, 2)}</pre>
        <span class="muted">output</span>
        <pre>{card.output === "" ? "(no output)" : card.output}</pre>
      </div>
    </details>
  );
}

function Working({ since }: { since: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  return <pre class="notice">working… {Math.max(0, Math.round((now - since) / 1000))}s</pre>;
}

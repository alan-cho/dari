import { useEffect, useRef, useState } from "preact/hooks";
import type { Line } from "../session/session.ts";

type Props = {
  log: Line[];
  busy: boolean;
  onInput: (input: string) => void;
};

export function Terminal({ log, busy, onInput }: Props) {
  const [draft, setDraft] = useState("");
  const end = useRef<HTMLDivElement>(null);
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => end.current?.scrollIntoView({ block: "end" }), [log.length]);
  useEffect(() => {
    if (!busy) {
      field.current?.focus();
    }
  }, [busy]);
  const submit = (event: Event) => {
    event.preventDefault();
    const input = draft.trim();
    if (input === "" || busy) {
      return;
    }
    setDraft("");
    onInput(input);
  };
  return (
    <main id="terminal" class="panel">
      <pre class="banner">$ dari</pre>
      <section id="log">
        {log.map((line, index) => (
          <pre key={index} class={line.kind}>
            {line.text}
          </pre>
        ))}
        <div ref={end} />
      </section>
      <form id="prompt" onSubmit={submit}>
        <label for="input">&gt;</label>
        <input
          id="input"
          ref={field}
          autocomplete="off"
          spellcheck={false}
          disabled={busy}
          value={draft}
          onInput={(event) => setDraft(event.currentTarget.value)}
        />
      </form>
    </main>
  );
}

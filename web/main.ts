import { send, type Message } from "./api.ts";
import { formatUsage, messageInput, total } from "./usage.ts";

type LineKind = "input" | "reply" | "usage" | "error";

const prompt = "> ";

const log = document.querySelector<HTMLElement>("#log")!;
const form = document.querySelector<HTMLFormElement>("#prompt")!;
const field = document.querySelector<HTMLInputElement>("#input")!;

let transcript: Message[] = [];
let previousTotal = 0;

function appendLine(kind: LineKind, text: string): void {
  const line = document.createElement("pre");
  line.className = kind;
  line.textContent = text;
  log.append(line);
  line.scrollIntoView({ block: "end" });
}

function setBusy(busy: boolean): void {
  field.disabled = busy;
  if (!busy) {
    field.focus();
  }
}

async function submit(input: string): Promise<void> {
  appendLine("input", prompt + input);
  setBusy(true);
  try {
    const response = await send({ messages: transcript, input });
    transcript = response.messages;
    appendLine("reply", response.reply);
    appendLine("usage", formatUsage(messageInput(response.usage, previousTotal), response.usage.output, total(response.usage)));
    previousTotal = total(response.usage);
  } catch (error) {
    appendLine("error", String(error instanceof Error ? error.message : error));
  } finally {
    setBusy(false);
  }
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  const input = field.value.trim();
  field.value = "";
  if (input !== "") {
    void submit(input);
  }
});

field.focus();

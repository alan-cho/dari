import type { Line } from "../session/session.ts";

export function appendLines(log: HTMLElement, lines: Line[]): void {
  for (const line of lines) {
    const element = document.createElement("pre");
    element.className = line.kind;
    element.textContent = line.text;
    log.append(element);
    element.scrollIntoView({ block: "end" });
  }
}

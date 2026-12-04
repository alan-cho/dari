import type { Message, SendRequest, SendResponse } from "../../shared/api.ts";
import { toolLines } from "./tools.ts";
import { formatUsage, messageInput, total } from "./usage.ts";

export type LineKind = "input" | "tool" | "reply" | "usage" | "error";

export type Line = {
  kind: LineKind;
  text: string;
};

export type Session = {
  transcript: Message[];
  previousTotal: number;
};

export type Transition = {
  session: Session;
  lines: Line[];
};

export type Submission = {
  request: SendRequest;
  lines: Line[];
};

export const prompt = "> ";

export const initialSession: Session = { transcript: [], previousTotal: 0 };

export function submitted(session: Session, input: string): Submission {
  return {
    request: { messages: session.transcript, input },
    lines: [{ kind: "input", text: prompt + input }],
  };
}

export function replied(session: Session, response: SendResponse): Transition {
  const usage = formatUsage(messageInput(response.usage, session.previousTotal), response.usage.output, total(response.usage));
  return {
    session: { transcript: response.messages, previousTotal: total(response.usage) },
    lines: [
      ...toolLines(response.messages.slice(session.transcript.length)).map((text): Line => ({ kind: "tool", text })),
      { kind: "reply", text: response.reply },
      { kind: "usage", text: usage },
    ],
  };
}

export function failed(session: Session, error: unknown): Transition {
  return {
    session,
    lines: [{ kind: "error", text: error instanceof Error ? error.message : String(error) }],
  };
}

import type { Message, SendRequest, SendResponse } from "../../shared/api.ts";
import type { Overrides } from "./commands.ts";
import { toolCards, type ToolCard } from "./tools.ts";
import { formatUsage, messageInput, total } from "./usage.ts";

export type LineKind = "input" | "reply" | "usage" | "error" | "notice";

export type Line = { kind: LineKind; text: string } | { kind: "tool"; card: ToolCard };

export type Session = {
  transcript: Message[];
  previousTotal: number;
  overrides: Overrides;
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

export const initialSession: Session = { transcript: [], previousTotal: 0, overrides: {} };

export function submitted(session: Session, input: string): Submission {
  return {
    request: { messages: session.transcript, input, settings: session.overrides },
    lines: [{ kind: "input", text: prompt + input }],
  };
}

export function replied(session: Session, response: SendResponse): Transition {
  const usage = formatUsage(messageInput(response.usage, session.previousTotal), response.usage.output, total(response.usage));
  return {
    session: { ...session, transcript: response.messages, previousTotal: total(response.usage) },
    lines: [
      ...toolCards(response.messages.slice(session.transcript.length)).map((card): Line => ({ kind: "tool", card })),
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

export function configured(session: Session, input: string, overrides: Overrides, lines: string[]): Transition {
  return {
    session: { ...session, overrides },
    lines: [{ kind: "input", text: prompt + input }, ...lines.map((text): Line => ({ kind: "reply", text }))],
  };
}

export function rejected(session: Session, input: string, error: unknown): Transition {
  return {
    session,
    lines: [{ kind: "input", text: prompt + input }, { kind: "error", text: error instanceof Error ? error.message : String(error) }],
  };
}

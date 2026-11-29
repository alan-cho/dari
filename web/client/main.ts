import type { SendRequest } from "../shared/api.ts";
import { send } from "./api/send.ts";
import { failed, initialSession, replied, submitted, type Session, type Transition } from "./session/session.ts";
import { appendLines } from "./terminal/log.ts";
import { onInput, setBusy } from "./terminal/prompt.ts";

const log = document.querySelector<HTMLElement>("#log")!;
const form = document.querySelector<HTMLFormElement>("#prompt")!;
const field = document.querySelector<HTMLInputElement>("#input")!;

let session: Session = initialSession;

async function respond(current: Session, request: SendRequest): Promise<Transition> {
  try {
    return replied(current, await send(request));
  } catch (error) {
    return failed(current, error);
  }
}

async function submit(input: string): Promise<void> {
  const submission = submitted(session, input);
  appendLines(log, submission.lines);
  setBusy(field, true);
  const transition = await respond(session, submission.request);
  session = transition.session;
  appendLines(log, transition.lines);
  setBusy(field, false);
}

onInput(form, field, (input) => void submit(input));

field.focus();

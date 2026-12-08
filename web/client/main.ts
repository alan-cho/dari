import type { SendRequest } from "../shared/api.ts";
import { getSettings, send, validateSettings } from "./api/send.ts";
import { latestChartSymbol } from "./market/symbol.ts";
import { createDashboard } from "./panels/dashboard.ts";
import { isCommand, runCommand } from "./session/commands.ts";
import { configured, failed, initialSession, rejected, replied, submitted, type Session, type Transition } from "./session/session.ts";
import { appendLines } from "./terminal/log.ts";
import { onInput, setBusy } from "./terminal/prompt.ts";

const log = document.querySelector<HTMLElement>("#log")!;
const form = document.querySelector<HTMLFormElement>("#prompt")!;
const field = document.querySelector<HTMLInputElement>("#input")!;

const dashboard = createDashboard({
  form: document.querySelector<HTMLFormElement>("#chart-form")!,
  symbol: document.querySelector<HTMLInputElement>("#chart-symbol")!,
  timeframe: document.querySelector<HTMLSelectElement>("#chart-timeframe")!,
  chart: document.querySelector<HTMLElement>("#chart")!,
  readout: document.querySelector<HTMLElement>("#chart-readout")!,
  status: document.querySelector<HTMLElement>("#chart-status")!,
  account: document.querySelector<HTMLElement>("#account")!,
  orders: document.querySelector<HTMLElement>("#orders")!,
});

let session: Session = initialSession;

async function respond(current: Session, request: SendRequest): Promise<Transition> {
  try {
    return replied(current, await send(request));
  } catch (error) {
    return failed(current, error);
  }
}

async function configure(current: Session, input: string): Promise<Transition> {
  try {
    const info = await getSettings();
    const result = runCommand(input, current.overrides, info.defaults);
    if (result.error !== undefined) {
      return rejected(current, input, result.error);
    }
    await validateSettings(result.overrides);
    return configured(current, input, result.overrides, result.lines);
  } catch (error) {
    return rejected(current, input, error);
  }
}

async function command(input: string): Promise<void> {
  setBusy(field, true);
  const transition = await configure(session, input);
  session = transition.session;
  appendLines(log, transition.lines);
  setBusy(field, false);
}

async function submit(input: string): Promise<void> {
  const submission = submitted(session, input);
  appendLines(log, submission.lines);
  setBusy(field, true);
  const previous = session.transcript.length;
  const transition = await respond(session, submission.request);
  session = transition.session;
  appendLines(log, transition.lines);
  setBusy(field, false);
  dashboard.follow(latestChartSymbol(session.transcript.slice(previous)));
  await dashboard.refresh();
}

onInput(form, field, (input) => void (isCommand(input) ? command(input) : submit(input)));

field.focus();
void dashboard.refresh();

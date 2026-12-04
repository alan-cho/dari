import { messagesPath, settingsPath, type ErrorResponse, type SendRequest, type SendResponse, type Settings, type SettingsInfo } from "../../shared/api.ts";
import { serverRequest, serverResponse } from "../../shared/errors.ts";

export class SendError extends Error {
  constructor(readonly response: ErrorResponse) {
    super(`${response.code}: ${response.detail ?? response.description}`);
  }
}

export function send(request: SendRequest): Promise<SendResponse> {
  return call<SendResponse>(messagesPath, "POST", request);
}

export function getSettings(): Promise<SettingsInfo> {
  return call<SettingsInfo>(settingsPath, "GET");
}

export function validateSettings(settings: Settings): Promise<Required<Settings>> {
  return call<Required<Settings>>(settingsPath, "POST", settings);
}

async function call<T>(path: string, method: "GET" | "POST", body?: unknown): Promise<T> {
  const response = await request(path, method, body);
  if (!response.ok) {
    throw new SendError(await errorBody(response));
  }
  try {
    return (await response.json()) as T;
  } catch (error) {
    throw new SendError({ code: serverResponse, description: String(error) });
  }
}

async function request(path: string, method: "GET" | "POST", body?: unknown): Promise<Response> {
  try {
    return await fetch(path, {
      method,
      headers: { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (error) {
    throw new SendError({ code: serverRequest, description: String(error) });
  }
}

async function errorBody(response: Response): Promise<ErrorResponse> {
  const fallback = { code: serverResponse, description: `server responded ${response.status} ${response.statusText}` };
  try {
    const body = (await response.json()) as ErrorResponse;
    return body.code ? body : fallback;
  } catch {
    return fallback;
  }
}

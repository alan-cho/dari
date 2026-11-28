export const messagesPath = "/messages";

export type Role = "user" | "assistant";

export type Message = {
  role: Role;
  text: string;
};

export type SendRequest = {
  messages: Message[];
  input: string;
};

export type Usage = {
  prompt: number;
  output: number;
};

export type SendResponse = {
  messages: Message[];
  reply: string;
  usage: Usage;
};

export type ErrorResponse = {
  code: string;
  description: string;
};

export class SendError extends Error {
  constructor(readonly response: ErrorResponse) {
    super(`${response.code}: ${response.description}`);
  }
}

const serverRequest = "SERVER_REQUEST";
const serverResponse = "SERVER_RESPONSE";

export async function send(request: SendRequest): Promise<SendResponse> {
  const response = await post(request);
  if (!response.ok) {
    throw new SendError(await errorBody(response));
  }
  try {
    return (await response.json()) as SendResponse;
  } catch (error) {
    throw new SendError({ code: serverResponse, description: String(error) });
  }
}

async function post(request: SendRequest): Promise<Response> {
  try {
    return await fetch(messagesPath, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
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

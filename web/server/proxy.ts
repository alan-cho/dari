import { messagesPath, type ErrorResponse } from "../shared/api.ts";
import { serverRequest } from "../shared/errors.ts";

export function forwardMessages(serverURL: URL): (request: Request) => Promise<Response> {
  return async (request) => {
    try {
      return await fetch(new URL(messagesPath, serverURL), {
        method: request.method,
        headers: { "Content-Type": "application/json" },
        body: request.body,
      });
    } catch (error) {
      const body: ErrorResponse = { code: serverRequest, description: String(error) };
      return Response.json(body, { status: 502 });
    }
  };
}

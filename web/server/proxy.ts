import type { ErrorResponse } from "../shared/api.ts";
import { serverRequest } from "../shared/errors.ts";

export function forward(serverURL: URL): (request: Request) => Promise<Response> {
  return async (request) => {
    const incoming = new URL(request.url);
    try {
      return await fetch(new URL(incoming.pathname + incoming.search, serverURL), {
        method: request.method,
        headers: { "Content-Type": "application/json" },
        body: request.method === "GET" ? undefined : request.body,
      });
    } catch (error) {
      const body: ErrorResponse = { code: serverRequest, description: String(error) };
      return Response.json(body, { status: 502 });
    }
  };
}

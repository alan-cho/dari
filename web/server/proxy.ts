import type { ErrorResponse } from "../shared/api.ts";
import { serverRequest } from "../shared/errors.ts";

export function forward(serverURL: URL, path: string): (request: Request) => Promise<Response> {
  return async (request) => {
    try {
      return await fetch(new URL(path, serverURL), {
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

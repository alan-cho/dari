import type { Server } from "bun";
import type { ErrorResponse, StreamStatus } from "../shared/api.ts";
import { serverRequest } from "../shared/errors.ts";

const serverDownRetryMs = 5000;
const eventStreamHeaders = { "Content-Type": "text/event-stream", "Cache-Control": "no-cache" };

function upstreamURL(request: Request, serverURL: URL): URL {
  const incoming = new URL(request.url);
  return new URL(incoming.pathname + incoming.search, serverURL);
}

export function forward(serverURL: URL): (request: Request) => Promise<Response> {
  return async (request) => {
    try {
      return await fetch(upstreamURL(request, serverURL), {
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

export function streamStatusEvent(status: StreamStatus, retryMs: number): string {
  return `event: status\nretry: ${retryMs}\ndata: ${JSON.stringify(status)}\n\n`;
}

export function forwardStream(serverURL: URL): (request: Request, server: Server<undefined>) => Promise<Response> {
  return async (request, server) => {
    server.timeout(request, 0);
    try {
      const upstream = await fetch(upstreamURL(request, serverURL), { signal: request.signal });
      return new Response(upstream.body, { headers: eventStreamHeaders });
    } catch (error) {
      const event = streamStatusEvent({ state: "server_down", message: String(error) }, serverDownRetryMs);
      return new Response(event, { headers: eventStreamHeaders });
    }
  };
}

import { expect, test } from "bun:test";
import type { Server } from "bun";
import { forwardStream } from "./proxy.ts";

test("answers an unreachable server with a server_down event, not an error status", async () => {
  const unreachable = new URL("http://127.0.0.1:9");
  const server = { timeout: () => {} } as unknown as Server<undefined>;
  const response = await forwardStream(unreachable)(new Request("http://web/market/stream?symbols=AAPL"), server);
  expect(response.status).toBe(200);
  expect(response.headers.get("Content-Type")).toBe("text/event-stream");
  expect(await response.text()).toMatch(/^event: status\nretry: 5000\ndata: \{"state":"server_down"/);
});

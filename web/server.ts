import index from "./index.html";
import { messagesPath, type ErrorResponse } from "./api.ts";

function requireURL(name: string): URL {
  const value = Bun.env[name];
  if (!value) {
    console.error(`missing environment variable ${name}`);
    process.exit(1);
  }
  try {
    return new URL(value);
  } catch {
    console.error(`${name}="${value}" is not an absolute URL`);
    process.exit(1);
  }
}

const serverURL = requireURL("SERVER_URL");
const webURL = requireURL("WEB_URL");

async function forward(request: Request): Promise<Response> {
  try {
    return await fetch(new URL(messagesPath, serverURL), {
      method: request.method,
      headers: { "Content-Type": "application/json" },
      body: request.body,
    });
  } catch (error) {
    const body: ErrorResponse = { code: "SERVER_REQUEST", description: String(error) };
    return Response.json(body, { status: 502 });
  }
}

const server = Bun.serve({
  hostname: webURL.hostname,
  port: Number(webURL.port),
  development: true,
  routes: {
    "/": index,
    [messagesPath]: { POST: forward },
  },
});

console.log(`dari web listening on ${server.url}`);

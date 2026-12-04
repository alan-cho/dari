import index from "../client/index.html";
import { messagesPath, settingsPath } from "../shared/api.ts";
import { requireURL } from "./config.ts";
import { forward } from "./proxy.ts";

const serverURL = requireURL("SERVER_URL");
const webURL = requireURL("WEB_URL");

const server = Bun.serve({
  hostname: webURL.hostname,
  port: Number(webURL.port),
  development: true,
  routes: {
    "/": index,
    [messagesPath]: { POST: forward(serverURL, messagesPath) },
    [settingsPath]: { GET: forward(serverURL, settingsPath), POST: forward(serverURL, settingsPath) },
  },
});

console.log(`dari web listening on ${server.url}`);

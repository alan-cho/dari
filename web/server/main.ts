import index from "../client/index.html";
import { messagesPath } from "../shared/api.ts";
import { requireURL } from "./config.ts";
import { forwardMessages } from "./proxy.ts";

const serverURL = requireURL("SERVER_URL");
const webURL = requireURL("WEB_URL");

const server = Bun.serve({
  hostname: webURL.hostname,
  port: Number(webURL.port),
  development: true,
  routes: {
    "/": index,
    [messagesPath]: { POST: forwardMessages(serverURL) },
  },
});

console.log(`dari web listening on ${server.url}`);

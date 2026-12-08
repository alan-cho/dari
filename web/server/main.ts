import index from "../client/index.html";
import { accountPath, marketAssetsPath, marketBarsPath, messagesPath, ordersPath, settingsPath } from "../shared/api.ts";
import { requireURL } from "./config.ts";
import { forward } from "./proxy.ts";

const serverURL = requireURL("SERVER_URL");
const webURL = requireURL("WEB_URL");
const toServer = forward(serverURL);

const server = Bun.serve({
  hostname: webURL.hostname,
  port: Number(webURL.port),
  development: true,
  routes: {
    "/": index,
    [messagesPath]: { POST: toServer },
    [settingsPath]: { GET: toServer, POST: toServer },
    [marketBarsPath]: { GET: toServer },
    [marketAssetsPath]: { GET: toServer },
    [accountPath]: { GET: toServer },
    [ordersPath]: { GET: toServer },
  },
});

console.log(`dari web listening on ${server.url}`);

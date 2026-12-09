import { marketStreamPath, type StreamBar, type StreamStatus, type StreamTrade } from "../../shared/api.ts";
import { withQuery } from "./send.ts";

export type StreamHandlers = {
  trade: (trade: StreamTrade) => void;
  bar: (bar: StreamBar) => void;
  status: (status: StreamStatus) => void;
};

export function openStream(symbols: string[], handlers: StreamHandlers): () => void {
  const source = new EventSource(withQuery(marketStreamPath, { symbols: symbols.join(",") }));
  source.addEventListener("trade", (event) => handlers.trade(JSON.parse(event.data) as StreamTrade));
  source.addEventListener("bar", (event) => handlers.bar(JSON.parse(event.data) as StreamBar));
  source.addEventListener("status", (event) => handlers.status(JSON.parse(event.data) as StreamStatus));
  source.addEventListener("error", () => handlers.status({ state: "reconnecting" }));
  return () => source.close();
}

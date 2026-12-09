export const messagesPath = "/messages";
export const settingsPath = "/settings";
export const marketBarsPath = "/market/bars";
export const marketAssetsPath = "/market/assets";
export const accountPath = "/market/account";
export const ordersPath = "/orders";
export const marketStreamPath = "/market/stream";

export type Role = "user" | "assistant";

export type TextBlock = {
  type: "text";
  text: string;
};

export type ToolUseBlock = {
  type: "tool_use";
  id: string;
  name: string;
  input: unknown;
};

export type ToolResultBlock = {
  type: "tool_result";
  tool_use_id: string;
  content?: string;
  is_error?: boolean;
};

export type Block = TextBlock | ToolUseBlock | ToolResultBlock;

export type Message = {
  role: Role;
  blocks: Block[];
};

export type Settings = {
  model?: string;
  maxTokens?: number;
  strategy?: string;
  thinking?: string;
  tools?: string[];
  maxTurns?: number;
  bashTimeoutS?: number;
  toolOutputMax?: number;
  maxBarRows?: number;
  maxOrderNotional?: number;
};

export type SettingsInfo = {
  defaults: Required<Settings>;
  limits: Record<string, number>;
  options: { strategy: string[]; thinking: string[]; tools: string[] };
  broker: string;
};

export type SendRequest = {
  messages: Message[];
  input: string;
  settings: Settings;
};

export type Usage = {
  prompt: number;
  output: number;
};

export type SendResponse = {
  messages: Message[];
  reply: string;
  usage: Usage;
  settings: Required<Settings>;
};

export type ErrorResponse = {
  code: string;
  description: string;
  detail?: string;
};

export type Timeframe = "1Min" | "5Min" | "15Min" | "1Hour" | "1Day";

export const timeframes: Timeframe[] = ["1Min", "5Min", "15Min", "1Hour", "1Day"];

export type Bar = {
  time: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
};

export type BarsResponse = {
  symbol: string;
  timeframe: Timeframe;
  start: string;
  end: string;
  bars: Bar[];
  truncated: boolean;
  iex_from?: string;
};

export type StreamTrade = {
  symbol: string;
  time: string;
  price: number;
  size: number;
};

export type StreamBar = Bar & { symbol: string };

export type StreamState =
  | "connecting"
  | "live"
  | "reconnecting"
  | "limited"
  | "symbol_limit"
  | "unsubscribed"
  | "slow"
  | "no_broker"
  | "bad_symbols"
  | "server_down";

export type StreamStatus = {
  state: StreamState;
  message?: string;
};

export type Side = "buy" | "sell";

export type Order = {
  id: string;
  client_order_id: string;
  symbol: string;
  side: Side;
  qty: number;
  type: string;
  limit_price?: number;
  time_in_force: string;
  status: string;
  filled_qty: number;
  filled_avg_price?: number;
};

export type OrderTags = {
  model: string;
  strategy: string;
  harness: { commit: string; dirty: boolean };
};

export type PlacedOrder = Order & {
  submitted_at: string;
  filled_at?: string;
  placed_by?: OrderTags;
};

export type OrderLogEntry = OrderTags & {
  broker?: string;
  time: string;
  tool_use_id: string;
  tool: string;
  input: unknown;
  outcome: string;
  error?: string;
};

export type OrderView = {
  orders: PlacedOrder[];
  rejected: OrderLogEntry[];
  truncated: boolean;
  skipped: number;
};

export type Position = {
  symbol: string;
  qty: number;
  avg_entry_price: number;
  market_value: number;
};

export type Asset = {
  symbol: string;
  name: string;
  exchange: string;
};

export type AssetsResponse = {
  assets: Asset[];
  fetched_at: string;
  stale: boolean;
};

export type Clock = {
  now: string;
  is_open: boolean;
  next_open: string;
  next_close: string;
};

export type Account = {
  cash: number;
  equity: number;
  buying_power: number;
  positions: Position[];
  open_orders: Order[];
  clock: Clock;
};

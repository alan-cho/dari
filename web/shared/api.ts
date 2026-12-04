export const messagesPath = "/messages";
export const settingsPath = "/settings";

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
  options: { strategy: string[]; tools: string[] };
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

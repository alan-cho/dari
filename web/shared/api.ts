export const messagesPath = "/messages";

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

export type SendRequest = {
  messages: Message[];
  input: string;
};

export type Usage = {
  prompt: number;
  output: number;
};

export type SendResponse = {
  messages: Message[];
  reply: string;
  usage: Usage;
};

export type ErrorResponse = {
  code: string;
  description: string;
};

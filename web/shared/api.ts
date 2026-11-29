export const messagesPath = "/messages";

export type Role = "user" | "assistant";

export type Message = {
  role: Role;
  text: string;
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

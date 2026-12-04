import type { Block, Message, ToolResultBlock, ToolUseBlock } from "../../shared/api.ts";

const emptyResult = "(no output)";

export function toolLines(messages: Message[]): string[] {
  return messages.flatMap((message) => message.blocks.flatMap(toolLine));
}

function toolLine(block: Block): string[] {
  switch (block.type) {
    case "tool_use":
      return [toolUseLine(block)];
    case "tool_result":
      return [toolResultLine(block)];
    default:
      return [];
  }
}

function toolUseLine(block: ToolUseBlock): string {
  const input = block.input as { command?: unknown } | null;
  if (typeof input?.command === "string" && input.command !== "") {
    return `$ ${input.command}`;
  }
  return `${block.name} ${JSON.stringify(block.input)}`;
}

function toolResultLine(block: ToolResultBlock): string {
  const [first = ""] = (block.content ?? "").split("\n");
  return first === "" ? emptyResult : first;
}

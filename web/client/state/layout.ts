export type Layout = {
  chatWidth: number;
  chatCollapsed: boolean;
};

export const layoutKey = "dari.layout";
export const minChatWidth = 280;
export const maxChatShare = 0.6;
export const defaultLayout: Layout = { chatWidth: 440, chatCollapsed: false };

export function clampWidth(width: number, viewport: number): number {
  const max = Math.max(minChatWidth, Math.floor(viewport * maxChatShare));
  if (!Number.isFinite(width)) {
    return Math.min(defaultLayout.chatWidth, max);
  }
  return Math.min(Math.max(Math.round(width), minChatWidth), max);
}

export function parseLayout(raw: string | null): Layout {
  if (raw === null) {
    return defaultLayout;
  }
  try {
    const parsed = JSON.parse(raw) as Partial<Layout> | null;
    return {
      chatWidth: typeof parsed?.chatWidth === "number" && Number.isFinite(parsed.chatWidth) ? parsed.chatWidth : defaultLayout.chatWidth,
      chatCollapsed: typeof parsed?.chatCollapsed === "boolean" ? parsed.chatCollapsed : defaultLayout.chatCollapsed,
    };
  } catch {
    return defaultLayout;
  }
}

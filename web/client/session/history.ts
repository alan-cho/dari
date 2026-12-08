export type HistoryCursor = {
  index: number;
  draft: string;
};

export function startHistory(history: string[], draft: string): HistoryCursor {
  return { index: history.length, draft };
}

export function stepHistory(history: string[], cursor: HistoryCursor, step: -1 | 1, current: string): { cursor: HistoryCursor; text: string } {
  const draft = cursor.index === history.length ? current : cursor.draft;
  const index = Math.min(Math.max(cursor.index + step, 0), history.length);
  return { cursor: { index, draft }, text: index === history.length ? draft : history[index]! };
}

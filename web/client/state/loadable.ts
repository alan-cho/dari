export type Loadable<T> =
  | { status: "idle" }
  | { status: "ok"; value: T }
  | { status: "error"; message: string; code: string | undefined };

export const idle = { status: "idle" } as const;

export function loaded<T>(value: T): Loadable<T> {
  return { status: "ok", value };
}

export function loadFailed<T>(error: unknown): Loadable<T> {
  const code = (error as { response?: { code?: string } } | null)?.response?.code;
  return { status: "error", message: error instanceof Error ? error.message : String(error), code };
}

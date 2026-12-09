export function money(value: number): string {
  return value.toLocaleString("en-US", { style: "currency", currency: "USD" });
}

export function signedMoney(value: number): string {
  return `${value < 0 ? "−" : "+"}${money(Math.abs(value))}`;
}

export function shortTime(iso: string): string {
  return new Date(iso).toISOString().replace("T", " ").slice(0, 16);
}

export function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

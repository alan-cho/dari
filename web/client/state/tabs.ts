export const tabs = ["trade", "account"] as const;

export type Tab = (typeof tabs)[number];

export function tabFromHash(hash: string): Tab {
  const name = hash.replace(/^#/, "");
  return (tabs as readonly string[]).includes(name) ? (name as Tab) : "trade";
}

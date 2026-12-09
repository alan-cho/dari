import { useEffect, useState } from "preact/hooks";
import type { Account, Settings, SettingsInfo } from "../../shared/api.ts";
import { money, shortTime } from "../format.ts";
import { liveEquity } from "../market/live.ts";
import { useStore, type LiveFeed } from "../state/liveFeed.ts";
import type { Loadable } from "../state/loadable.ts";
import { marketState } from "../state/market.ts";
import { modelSummary } from "../state/settingsForm.ts";
import { tabs, type Tab } from "../state/tabs.ts";

const noBroker = "TOOL_UNAVAILABLE";

type Props = {
  tab: Tab;
  onTab: (tab: Tab) => void;
  settings: Loadable<SettingsInfo>;
  overrides: Settings;
  account: Loadable<Account>;
  accountLoadedAt: number | undefined;
  feed: LiveFeed;
};

export function Header({ tab, onTab, settings, overrides, account, accountLoadedAt, feed }: Props) {
  const now = useNow(30_000);
  const prices = useStore(feed.prices);
  const merged = settings.status === "ok" ? { ...settings.value.defaults, ...overrides } : undefined;
  return (
    <header id="header">
      <span class="brand">dari</span>
      <TabList tab={tab} onTab={onTab} />
      <span class="spacer" />
      <Field label="broker" source={settings} render={(info) => info.broker} />
      <Field
        label="market"
        source={account}
        render={(value) => {
          const state = marketState(value.clock, accountLoadedAt === undefined ? 0 : now - accountLoadedAt);
          const next = state.next === undefined ? "" : `, ${state.open ? "closes" : "opens"} ${shortTime(state.next)}`;
          return `${state.open ? "open" : "closed"}${next}`;
        }}
      />
      <Field label="model" source={settings} render={() => (merged === undefined ? "" : modelSummary(merged))} />
      <Field label="equity" source={account} render={(value) => money(liveEquity(value, prices))} />
    </header>
  );
}

function TabList({ tab, onTab }: { tab: Tab; onTab: (tab: Tab) => void }) {
  const step = (offset: number) => onTab(tabs[(tabs.indexOf(tab) + offset + tabs.length) % tabs.length]!);
  return (
    <nav role="tablist" aria-label="views" onKeyDown={(event) => (event.key === "ArrowRight" ? step(1) : event.key === "ArrowLeft" ? step(-1) : undefined)}>
      {tabs.map((name) => (
        <button key={name} role="tab" aria-selected={name === tab} tabIndex={name === tab ? 0 : -1} class={name === tab ? "tab active" : "tab"} onClick={() => onTab(name)}>
          {name}
        </button>
      ))}
    </nav>
  );
}

function Field<T>({ label, source, render }: { label: string; source: Loadable<T>; render: (value: T) => string }) {
  if (source.status === "idle") {
    return <HeaderField label={label} value="-" />;
  }
  if (source.status === "error") {
    return source.code === noBroker ? <HeaderField label={label} value="no broker" kind="muted" /> : <HeaderField label={label} value="unavailable" kind="failed" title={source.message} />;
  }
  return <HeaderField label={label} value={render(source.value)} />;
}

function HeaderField({ label, value, kind, title }: { label: string; value: string; kind?: "muted" | "failed"; title?: string }) {
  return (
    <span class={`field ${kind ?? ""}`} title={title}>
      <span class="label">{label}</span> {kind === "failed" ? <span class="dot" aria-label="failed" /> : null}
      {value}
    </span>
  );
}

function useNow(intervalMs: number): number {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), intervalMs);
    return () => clearInterval(timer);
  }, [intervalMs]);
  return now;
}

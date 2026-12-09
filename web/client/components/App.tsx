import { useCallback, useEffect, useMemo, useReducer, useRef, useState } from "preact/hooks";
import { getSettings, send, validateSettings } from "../api/send.ts";
import { latestChartSymbol } from "../market/symbol.ts";
import { isCommand, runCommand } from "../session/commands.ts";
import { initialState, reduce, requestFor, type AppState } from "../state/app.ts";
import { initialSymbol } from "../market/assets.ts";
import { favoritesKey, parseFavorites, toggleFavorite } from "../market/favorites.ts";
import { chartViewKey, chooseView, needsReload, parseChartView, type ChartView } from "../state/chartView.ts";
import { openStream } from "../api/stream.ts";
import { reloadsAfter, streamSymbols } from "../market/live.ts";
import { loadAccount, loadAssets, loadChart, loadSettingsInfo } from "../state/dashboard.ts";
import { createLiveFeed, type LiveFeed } from "../state/liveFeed.ts";
import type { StreamState } from "../../shared/api.ts";
import { clampWidth, layoutKey, parseLayout, type Layout } from "../state/layout.ts";
import { browserStorage, noticeOnce } from "../state/storage.ts";
import { tabFromHash, type Tab } from "../state/tabs.ts";
import { AccountPanel } from "./AccountPanel.tsx";
import { ChartPanel } from "./ChartPanel.tsx";
import { ChatPanel } from "./ChatPanel.tsx";
import { Header } from "./Header.tsx";
import { TradeView } from "./TradeView.tsx";

const storageNotice = "this browser is not saving data: layout, chart, and favorites last until the page reloads";

export function App() {
  const [state, dispatch] = useReducer(reduce, undefined, () => ({ ...initialState, chart: parseChartView(browserStorage.read(chartViewKey)) }));
  const current = useRef<AppState>(state);
  current.current = state;
  const tab = useHashTab();
  const save = useMemo(() => noticeOnce(browserStorage, () => dispatch({ type: "noticed", text: storageNotice })), []);
  const [layout, setLayout] = useLayout(save);
  const [favorites, setFavorites] = useState(() => parseFavorites(browserStorage.read(favoritesKey)));
  const seen = useSeenLog(state.log.length, layout.chatCollapsed);
  const feed = useMemo(createLiveFeed, []);

  const refresh = useCallback(async (chart: ChartView) => {
    const [account, chartData] = await Promise.all([loadAccount(), loadChart(chart)]);
    dispatch({ type: "dashboardLoaded", data: account });
    dispatch({ type: "chartLoaded", view: chart, data: chartData });
  }, []);

  const choose = useCallback(
    (change: Partial<ChartView>) => {
      const before = current.current.chart;
      const after = chooseView(before, change);
      dispatch({ type: "chartChosen", change });
      if (needsReload(before, after)) {
        void refresh(after);
      }
    },
    [refresh],
  );

  const submit = useCallback(
    async (input: string) => {
      const before = current.current;
      dispatch({ type: "submitted", input, at: Date.now() });
      try {
        const response = await send(requestFor(before, input));
        dispatch({ type: "replied", response });
        const symbol = latestChartSymbol(response.messages.slice(before.session.transcript.length));
        if (symbol !== undefined) {
          dispatch({ type: "chartChosen", change: { symbol } });
        }
        await refresh(chooseView(current.current.chart, symbol === undefined ? {} : { symbol }));
      } catch (error) {
        dispatch({ type: "failed", error });
        await refresh(current.current.chart);
      }
    },
    [refresh],
  );

  const command = useCallback(async (input: string) => {
    const overrides = current.current.session.overrides;
    try {
      const info = await getSettings();
      const result = runCommand(input, overrides, info.defaults);
      if (result.error !== undefined) {
        dispatch({ type: "rejected", input, error: result.error });
        return;
      }
      await validateSettings(result.overrides);
      dispatch({ type: "configured", input, overrides: result.overrides, lines: result.lines });
    } catch (error) {
      dispatch({ type: "rejected", input, error });
    }
  }, []);

  useEffect(() => save(chartViewKey, JSON.stringify(state.chart)), [state.chart, save]);

  useEffect(() => {
    if (current.current.chart.symbol !== "") {
      return;
    }
    const symbol = initialSymbol("", favorites, state.data.assets);
    if (symbol !== undefined) {
      choose({ symbol });
    }
  }, [state.data.assets]);

  const toggle = useCallback(
    (symbol: string) => {
      setFavorites((before) => {
        const after = toggleFavorite(before, symbol);
        save(favoritesKey, JSON.stringify(after));
        return after;
      });
    },
    [save],
  );

  useEffect(() => {
    void refresh(current.current.chart);
    void loadAssets().then((data) => dispatch({ type: "dashboardLoaded", data }));
    void loadSettingsInfo().then((data) => dispatch({ type: "dashboardLoaded", data }));
  }, [refresh]);

  const symbols = streamSymbols(state.chart.symbol, state.data.account.status === "ok" ? state.data.account.value : undefined);
  useLiveStream(feed, symbols, () => void refresh(current.current.chart));

  return (
    <div id="app">
      <Header
        tab={tab}
        onTab={(next) => (location.hash = next)}
        settings={state.data.settings}
        overrides={state.session.overrides}
        account={state.data.account}
        accountLoadedAt={state.data.accountLoadedAt}
        feed={feed}
      />
      <TradeView
        visible={tab === "trade"}
        layout={layout}
        onResize={(chatWidth, done) => setLayout({ ...layout, chatWidth }, done)}
        chart={<ChartPanel chart={state.chart} bars={state.data.bars} orders={state.data.orders} account={state.data.account} assets={state.data.assets} favorites={favorites} onToggleFavorite={toggle} onRefresh={() => void refresh(current.current.chart)} visible={tab === "trade"} feed={feed} onChoose={choose} />}
        chat={
          <ChatPanel
            log={state.log}
            busySince={state.busySince}
            history={state.history}
            collapsed={layout.chatCollapsed}
            unread={layout.chatCollapsed && state.log.length > seen}
            onToggle={() => setLayout({ ...layout, chatCollapsed: !layout.chatCollapsed }, true)}
            onInput={(input) => void (isCommand(input) ? command(input) : submit(input))}
            overrides={state.session.overrides}
            onApplySettings={async (overrides, summary) => {
              await validateSettings(overrides);
              dispatch({ type: "settingsApplied", overrides, text: summary });
            }}
          />
        }
      />
      <div id="account-view" class={tab === "account" ? "view" : "view hidden"}>
        <AccountPanel account={state.data.account} orders={state.data.orders} feed={feed} />
      </div>
    </div>
  );
}

function useLiveStream(feed: LiveFeed, symbols: string[], reload: () => void): void {
  const key = symbols.join(",");
  const reloadRef = useRef(reload);
  reloadRef.current = reload;
  useEffect(
    () =>
      feed.onStatus((() => {
        let previous: StreamState | undefined;
        let wasLive = false;
        return (status) => {
          if (reloadsAfter(previous, status.state, wasLive)) {
            reloadRef.current();
          }
          wasLive ||= status.state === "live";
          previous = status.state;
        };
      })()),
    [feed],
  );
  useEffect(() => {
    if (key === "") {
      return;
    }
    let close: (() => void) | undefined;
    const follow = () => {
      close?.();
      close = undefined;
      if (document.visibilityState === "visible") {
        close = openStream(key.split(","), feed.handlers);
        return;
      }
      feed.handlers.status({ state: "connecting" });
    };
    follow();
    document.addEventListener("visibilitychange", follow);
    return () => {
      document.removeEventListener("visibilitychange", follow);
      close?.();
      feed.closed();
    };
  }, [feed, key]);
}

function useHashTab(): Tab {
  const [tab, setTab] = useState(() => tabFromHash(location.hash));
  useEffect(() => {
    const follow = () => setTab(tabFromHash(location.hash));
    window.addEventListener("hashchange", follow);
    return () => window.removeEventListener("hashchange", follow);
  }, []);
  return tab;
}

function useLayout(save: (key: string, value: string) => void): [Layout, (layout: Layout, persist: boolean) => void] {
  const [layout, setLayout] = useState(() => {
    const saved = parseLayout(browserStorage.read(layoutKey));
    return { ...saved, chatWidth: clampWidth(saved.chatWidth, window.innerWidth) };
  });
  useEffect(() => {
    const fit = () => setLayout((current) => ({ ...current, chatWidth: clampWidth(current.chatWidth, window.innerWidth) }));
    window.addEventListener("resize", fit);
    return () => window.removeEventListener("resize", fit);
  }, []);
  const update = useCallback(
    (next: Layout, persist: boolean) => {
      setLayout(next);
      if (persist) {
        save(layoutKey, JSON.stringify(next));
      }
    },
    [save],
  );
  return [layout, update];
}

function useSeenLog(length: number, collapsed: boolean): number {
  const [seen, setSeen] = useState(length);
  useEffect(() => {
    if (!collapsed) {
      setSeen(length);
    }
  }, [length, collapsed]);
  return seen;
}

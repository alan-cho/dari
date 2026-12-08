import { useCallback, useEffect, useReducer, useRef, useState } from "preact/hooks";
import { getSettings, send, validateSettings } from "../api/send.ts";
import { latestChartSymbol } from "../market/symbol.ts";
import { isCommand, runCommand } from "../session/commands.ts";
import { initialState, reduce, requestFor, type AppState, type ChartChoice } from "../state/app.ts";
import { loadAccount, loadChart, loadSettingsInfo } from "../state/dashboard.ts";
import { clampWidth, layoutKey, parseLayout, type Layout } from "../state/layout.ts";
import { browserStorage } from "../state/storage.ts";
import { tabFromHash, type Tab } from "../state/tabs.ts";
import { AccountPanel } from "./AccountPanel.tsx";
import { ChartPanel } from "./ChartPanel.tsx";
import { ChatPanel } from "./ChatPanel.tsx";
import { Header } from "./Header.tsx";
import { TradeView } from "./TradeView.tsx";

const storageNotice = "this browser is not saving data: layout changes last until the page reloads";

export function App() {
  const [state, dispatch] = useReducer(reduce, initialState);
  const current = useRef<AppState>(state);
  current.current = state;
  const tab = useHashTab();
  const [layout, setLayout] = useLayout(() => dispatch({ type: "noticed", text: storageNotice }));
  const seen = useSeenLog(state.log.length, layout.chatCollapsed);

  const refresh = useCallback(async (chart: ChartChoice) => {
    const [account, chartData] = await Promise.all([loadAccount(), loadChart(chart)]);
    dispatch({ type: "dashboardLoaded", data: { ...account, ...chartData } });
  }, []);

  const choose = useCallback(
    (choice: Partial<ChartChoice>) => {
      dispatch({ type: "chartChosen", chart: choice });
      void refresh({ ...current.current.chart, ...choice });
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
          dispatch({ type: "chartChosen", chart: { symbol } });
        }
        await refresh({ ...current.current.chart, ...(symbol === undefined ? {} : { symbol }) });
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

  useEffect(() => {
    void refresh(initialState.chart);
    void loadSettingsInfo().then((data) => dispatch({ type: "dashboardLoaded", data }));
  }, [refresh]);

  return (
    <div id="app">
      <Header
        tab={tab}
        onTab={(next) => (location.hash = next)}
        settings={state.data.settings}
        overrides={state.session.overrides}
        account={state.data.account}
        accountLoadedAt={state.data.accountLoadedAt}
      />
      <TradeView
        visible={tab === "trade"}
        layout={layout}
        onResize={(chatWidth, done) => setLayout({ ...layout, chatWidth }, done)}
        chart={<ChartPanel chart={state.chart} bars={state.data.bars} orders={state.data.orders} visible={tab === "trade"} onChoose={choose} />}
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
        <AccountPanel account={state.data.account} orders={state.data.orders} />
      </div>
    </div>
  );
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

function useLayout(onUnsaved: () => void): [Layout, (layout: Layout, persist: boolean) => void] {
  const [layout, setLayout] = useState(() => {
    const saved = parseLayout(browserStorage.read(layoutKey));
    return { ...saved, chatWidth: clampWidth(saved.chatWidth, window.innerWidth) };
  });
  const warned = useRef(false);
  useEffect(() => {
    const fit = () => setLayout((current) => ({ ...current, chatWidth: clampWidth(current.chatWidth, window.innerWidth) }));
    window.addEventListener("resize", fit);
    return () => window.removeEventListener("resize", fit);
  }, []);
  const update = useCallback(
    (next: Layout, persist: boolean) => {
      setLayout(next);
      if (persist && !browserStorage.write(layoutKey, JSON.stringify(next)) && !warned.current) {
        warned.current = true;
        onUnsaved();
      }
    },
    [onUnsaved],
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

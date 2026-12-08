import { useCallback, useEffect, useReducer, useRef } from "preact/hooks";
import { getSettings, send, validateSettings } from "../api/send.ts";
import { latestChartSymbol } from "../market/symbol.ts";
import { isCommand, runCommand } from "../session/commands.ts";
import { initialState, reduce, requestFor, type AppState, type ChartChoice } from "../state/app.ts";
import { loadAccount, loadChart } from "../state/dashboard.ts";
import { AccountPanel } from "./AccountPanel.tsx";
import { ChartPanel } from "./ChartPanel.tsx";
import { Terminal } from "./Terminal.tsx";

export function App() {
  const [state, dispatch] = useReducer(reduce, initialState);
  const current = useRef<AppState>(state);
  current.current = state;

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

  useEffect(() => void refresh(initialState.chart), [refresh]);

  return (
    <div id="dashboard">
      <ChartPanel chart={state.chart} bars={state.data.bars} orders={state.data.orders} onChoose={choose} />
      <Terminal log={state.log} busy={state.busySince !== undefined} onInput={(input) => void (isCommand(input) ? command(input) : submit(input))} />
      <AccountPanel account={state.data.account} orders={state.data.orders} />
    </div>
  );
}

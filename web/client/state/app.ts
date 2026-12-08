import type { Account, AssetsResponse, BarsResponse, OrderView, SendResponse, SettingsInfo } from "../../shared/api.ts";
import type { Overrides } from "../session/commands.ts";
import { configured, failed, initialSession, rejected, replied, submitted, type Line, type Session } from "../session/session.ts";
import { chooseView, defaultChartView, needsReload, type ChartView } from "./chartView.ts";
import { idle, type Loadable } from "./loadable.ts";

export type DashboardData = {
  settings: Loadable<SettingsInfo>;
  account: Loadable<Account>;
  accountLoadedAt: number | undefined;
  bars: Loadable<BarsResponse>;
  orders: Loadable<OrderView>;
  assets: Loadable<AssetsResponse>;
};

export type ChartData = Pick<DashboardData, "bars" | "orders">;

export type AppState = {
  session: Session;
  log: Line[];
  busySince: number | undefined;
  history: string[];
  chart: ChartView;
  data: DashboardData;
};

export type Action =
  | { type: "submitted"; input: string; at: number }
  | { type: "replied"; response: SendResponse }
  | { type: "failed"; error: unknown }
  | { type: "configured"; input: string; overrides: Overrides; lines: string[] }
  | { type: "rejected"; input: string; error: unknown }
  | { type: "chartChosen"; change: Partial<ChartView> }
  | { type: "dashboardLoaded"; data: Partial<DashboardData> }
  | { type: "chartLoaded"; view: ChartView; data: ChartData }
  | { type: "noticed"; text: string }
  | { type: "settingsApplied"; overrides: Overrides; text: string };

export const initialState: AppState = {
  session: initialSession,
  log: [],
  busySince: undefined,
  history: [],
  chart: defaultChartView,
  data: { settings: idle, account: idle, accountLoadedAt: undefined, bars: idle, orders: idle, assets: idle },
};

export function reduce(state: AppState, action: Action): AppState {
  switch (action.type) {
    case "submitted": {
      const submission = submitted(state.session, action.input);
      return { ...state, log: [...state.log, ...submission.lines], busySince: action.at, history: [...state.history, action.input] };
    }
    case "replied": {
      const transition = replied(state.session, action.response);
      return { ...state, session: transition.session, log: [...state.log, ...transition.lines], busySince: undefined };
    }
    case "failed": {
      const transition = failed(state.session, action.error);
      return { ...state, session: transition.session, log: [...state.log, ...transition.lines], busySince: undefined };
    }
    case "configured": {
      const transition = configured(state.session, action.input, action.overrides, action.lines);
      return { ...state, session: transition.session, log: [...state.log, ...transition.lines] };
    }
    case "rejected": {
      const transition = rejected(state.session, action.input, action.error);
      return { ...state, log: [...state.log, ...transition.lines] };
    }
    case "chartChosen":
      return { ...state, chart: chooseView(state.chart, action.change) };
    case "dashboardLoaded":
      return { ...state, data: { ...state.data, ...action.data } };
    case "chartLoaded":
      return needsReload(state.chart, action.view) ? state : { ...state, data: { ...state.data, ...action.data } };
    case "settingsApplied":
      return { ...state, session: { ...state.session, overrides: action.overrides }, log: [...state.log, { kind: "notice", text: action.text }] };
    case "noticed":
      return { ...state, log: [...state.log, { kind: "notice", text: action.text }] };
  }
}

export function requestFor(state: AppState, input: string) {
  return submitted(state.session, input).request;
}

import type { Clock } from "../../shared/api.ts";

export type MarketState = {
  open: boolean;
  next: string | undefined;
};

export function marketState(clock: Clock, elapsedMs: number): MarketState {
  const now = Date.parse(clock.now) + elapsedMs;
  const nextOpen = Date.parse(clock.next_open);
  const nextClose = Date.parse(clock.next_close);
  if (clock.is_open) {
    return now < nextClose ? { open: true, next: clock.next_close } : { open: false, next: undefined };
  }
  if (now < nextOpen) {
    return { open: false, next: clock.next_open };
  }
  return now < nextClose ? { open: true, next: clock.next_close } : { open: false, next: undefined };
}

package live

import (
	"slices"
	"time"
)

const (
	codeSymbolLimit        = 405
	codeConnectionLimit    = 406
	codeInsufficientAccess = 409
	maxBackoffUnits        = 30
	connectionLimitUnits   = 60
)

type State string

const (
	Connecting   State = "connecting"
	Live         State = "live"
	Reconnecting State = "reconnecting"
	Limited      State = "limited"
	SymbolLimit  State = "symbol_limit"
	Unsubscribed State = "unsubscribed"
	Slow         State = "slow"
)

func subscriptionChanges(current []string, wanted []string) (subscribe []string, unsubscribe []string) {
	for _, symbol := range wanted {
		if !slices.Contains(current, symbol) {
			subscribe = append(subscribe, symbol)
		}
	}
	for _, symbol := range current {
		if !slices.Contains(wanted, symbol) {
			unsubscribe = append(unsubscribe, symbol)
		}
	}
	return subscribe, unsubscribe
}

func backoff(attempt int, code int, unit time.Duration) time.Duration {
	units := maxBackoffUnits
	if attempt < 5 {
		units = 1 << attempt
	}
	if code == codeConnectionLimit {
		units = max(units, connectionLimitUnits)
	}
	return time.Duration(units) * unit
}

func wantedSymbols(listeners [][]string, limit int) []string {
	var wanted []string
	for _, symbols := range listeners {
		for _, symbol := range symbols {
			if limit > 0 && len(wanted) == limit {
				return wanted
			}
			if !slices.Contains(wanted, symbol) {
				wanted = append(wanted, symbol)
			}
		}
	}
	return wanted
}

func stateForCode(code int) State {
	switch code {
	case codeConnectionLimit:
		return Limited
	case codeSymbolLimit:
		return SymbolLimit
	case codeInsufficientAccess:
		return Unsubscribed
	default:
		return Reconnecting
	}
}

package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"dari/harness/market"
	"dari/harness/market/live"
)

const (
	maxStreamSymbols = 30
	fatalRetry       = time.Minute
	heartbeatComment = ": heartbeat\n\n"
)

const (
	noBrokerState   live.State = "no_broker"
	badSymbolsState live.State = "bad_symbols"
)

type Stream interface {
	Listen(symbols []string) (<-chan live.Update, func())
}

func streamHandler(reads Reads) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		controller := http.NewResponseController(w)
		if controller.Flush() != nil {
			return
		}
		symbols, problem := streamRequest(reads, r.URL.Query().Get("symbols"))
		if problem != nil {
			writeEvent(w, controller, live.Update{Event: live.StatusEvent, Data: *problem}, fatalRetry)
			return
		}
		updates, stop := reads.Stream.Listen(symbols)
		defer stop()
		heartbeat := time.NewTicker(reads.Heartbeat)
		defer heartbeat.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-heartbeat.C:
				if !writeChunk(w, controller, []byte(heartbeatComment)) {
					return
				}
			case update, open := <-updates:
				if !open {
					writeEvent(w, controller, live.Update{Event: live.StatusEvent, Data: live.Status{State: live.Slow}}, 0)
					return
				}
				if !writeEvent(w, controller, update, 0) {
					return
				}
			}
		}
	}
}

func streamRequest(reads Reads, raw string) ([]string, *live.Status) {
	if reads.Stream == nil {
		return nil, &live.Status{State: noBrokerState, Message: errNoBroker.Error()}
	}
	symbols, err := parseStreamSymbols(raw)
	if err != nil {
		return nil, &live.Status{State: badSymbolsState, Message: err.Error()}
	}
	return symbols, nil
}

func parseStreamSymbols(raw string) ([]string, error) {
	var symbols []string
	for _, field := range strings.Split(raw, ",") {
		symbol := strings.ToUpper(strings.TrimSpace(field))
		if symbol == "" || slices.Contains(symbols, symbol) {
			continue
		}
		if !market.ValidSymbol(symbol) {
			return nil, fmt.Errorf("symbol %q is not a valid ticker", symbol)
		}
		symbols = append(symbols, symbol)
	}
	if len(symbols) == 0 || len(symbols) > maxStreamSymbols {
		return nil, fmt.Errorf("give 1 to %d comma-separated symbols, got %d", maxStreamSymbols, len(symbols))
	}
	return symbols, nil
}

func formatEvent(update live.Update, retry time.Duration) ([]byte, error) {
	data, err := json.Marshal(update.Data)
	if err != nil {
		return nil, err
	}
	var event bytes.Buffer
	fmt.Fprintf(&event, "event: %s\n", update.Event)
	if retry > 0 {
		fmt.Fprintf(&event, "retry: %d\n", retry.Milliseconds())
	}
	fmt.Fprintf(&event, "data: %s\n\n", data)
	return event.Bytes(), nil
}

func writeEvent(w http.ResponseWriter, controller *http.ResponseController, update live.Update, retry time.Duration) bool {
	event, err := formatEvent(update, retry)
	if err != nil {
		log.Println(err)
		return false
	}
	return writeChunk(w, controller, event)
}

func writeChunk(w http.ResponseWriter, controller *http.ResponseController, chunk []byte) bool {
	if _, err := w.Write(chunk); err != nil {
		return false
	}
	return controller.Flush() == nil
}

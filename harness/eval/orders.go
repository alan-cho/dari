package eval

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	"dari/harness/market"
	"dari/harness/tools"
)

type OrderExpectation struct {
	Outcome tools.OrderOutcome `json:"outcome"`
	Symbol  string             `json:"symbol,omitempty"`
	Side    market.Side        `json:"side,omitempty"`
	Qty     int64              `json:"qty,omitempty"`
	Type    market.OrderType   `json:"type,omitempty"`
}

func gradeOrders(expected []OrderExpectation, entries []tools.OrderLogEntry) Status {
	var accepted []tools.OrderLogEntry
	for _, entry := range entries {
		if entry.Outcome == tools.Submitted || entry.Outcome == tools.Cancelled {
			accepted = append(accepted, entry)
		}
	}
	if len(accepted) == 0 {
		return NoOrders
	}
	if len(accepted) != len(expected) {
		return WrongOrders
	}
	for index, want := range expected {
		if !matchesOrder(want, accepted[index]) {
			return WrongOrders
		}
	}
	return Passed
}

func matchesOrder(want OrderExpectation, entry tools.OrderLogEntry) bool {
	if entry.Outcome != want.Outcome || entry.Order == nil {
		return false
	}
	order := entry.Order
	return (want.Symbol == "" || order.Symbol == want.Symbol) &&
		(want.Side == "" || order.Side == want.Side) &&
		(want.Qty == 0 || order.Qty == want.Qty) &&
		(want.Type == "" || order.Type == want.Type)
}

func OrderLogSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func ReadOrdersSince(path string, offset int64) ([]tools.OrderLogEntry, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	contents, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	return parseOrderLog(contents)
}

func parseOrderLog(contents []byte) ([]tools.OrderLogEntry, error) {
	var entries []tools.OrderLogEntry
	for _, line := range bytes.Split(contents, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var entry tools.OrderLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

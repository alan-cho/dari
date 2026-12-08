package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"dari/harness/market"
)

type PlacedOrder struct {
	market.OrderRecord
	PlacedBy *OrderTags `json:"placed_by,omitempty"`
}

type OrderView struct {
	Orders    []PlacedOrder   `json:"orders"`
	Rejected  []OrderLogEntry `json:"rejected"`
	Truncated bool            `json:"truncated"`
	Skipped   int             `json:"skipped"`
}

type OrderFilter struct {
	Broker string
	Symbol string
	Since  time.Time
}

func ParseOrderLog(contents []byte) ([]OrderLogEntry, error) {
	var entries []OrderLogEntry
	for _, line := range nonEmptyLines(contents) {
		var entry OrderLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func ParseOrderLogLenient(contents []byte) ([]OrderLogEntry, int) {
	var entries []OrderLogEntry
	skipped := 0
	for _, line := range nonEmptyLines(contents) {
		var entry OrderLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			skipped++
			continue
		}
		entries = append(entries, entry)
	}
	return entries, skipped
}

func ReadOrderLog(path string) ([]OrderLogEntry, int, error) {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	entries, skipped := ParseOrderLogLenient(contents)
	return entries, skipped, nil
}

func nonEmptyLines(contents []byte) [][]byte {
	return slices.DeleteFunc(bytes.Split(contents, []byte("\n")), func(line []byte) bool { return len(bytes.TrimSpace(line)) == 0 })
}

func JoinOrders(history market.OrderHistory, entries []OrderLogEntry, filter OrderFilter) OrderView {
	submitted := map[string]OrderTags{}
	var rejected []OrderLogEntry
	for _, entry := range entries {
		if entryBroker(entry) != filter.Broker {
			continue
		}
		switch entry.Outcome {
		case Submitted:
			submitted[entry.ToolUseID] = entry.OrderTags
		case RejectedByHarness, RejectedByBroker:
			if matchesFilter(entry, filter) {
				rejected = append(rejected, entry)
			}
		}
	}
	slices.Reverse(rejected)
	orders := make([]PlacedOrder, 0, len(history.Records))
	for _, record := range history.Records {
		placed := PlacedOrder{OrderRecord: record}
		if tags, ok := submitted[record.ClientOrderID]; ok {
			placed.PlacedBy = &tags
		}
		orders = append(orders, placed)
	}
	return OrderView{Orders: orders, Rejected: nonNil(rejected), Truncated: history.Truncated}
}

func entryBroker(entry OrderLogEntry) string {
	if entry.Broker == "" {
		return market.AlpacaBroker
	}
	return entry.Broker
}

func matchesFilter(entry OrderLogEntry, filter OrderFilter) bool {
	return (filter.Symbol == "" || entrySymbol(entry) == filter.Symbol) && !entry.Time.Before(filter.Since)
}

func entrySymbol(entry OrderLogEntry) string {
	if entry.Order != nil {
		return entry.Order.Symbol
	}
	var input symbolInput
	if json.Unmarshal(entry.Input, &input) != nil {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(input.Symbol))
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

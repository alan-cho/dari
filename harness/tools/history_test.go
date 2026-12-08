package tools

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"dari/harness/market"
)

func TestParseOrderLog(t *testing.T) {
	contents := []byte(`{"tool":"place_order","outcome":"submitted"}` + "\n\n" + `{"tool":"cancel_order","outcome":"cancelled"}` + "\n" + `{"tool":"place_or`)
	if _, err := ParseOrderLog(contents); err == nil {
		t.Fatal("the strict parser must fail on a partial line")
	}
	entries, skipped := ParseOrderLogLenient(contents)
	if len(entries) != 2 || skipped != 1 || entries[1].Tool != "cancel_order" {
		t.Fatalf("entries = %+v, skipped = %d", entries, skipped)
	}
}

func TestReadOrderLogTreatsAMissingFileAsEmpty(t *testing.T) {
	entries, skipped, err := ReadOrderLog(t.TempDir() + "/missing.jsonl")
	if err != nil || len(entries) != 0 || skipped != 0 {
		t.Fatalf("entries = %v, skipped = %d, err = %v", entries, skipped, err)
	}
}

func logEntry(broker string, id string, outcome OrderOutcome, input string, order *market.Order, at time.Time) OrderLogEntry {
	return OrderLogEntry{OrderTags: OrderTags{Model: "model-" + id}, Broker: broker, ToolUseID: id, Outcome: outcome, Input: json.RawMessage(input), Order: order, Time: at}
}

func TestJoinOrders(t *testing.T) {
	since := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	after, before := since.Add(time.Hour), since.Add(-time.Hour)
	history := market.OrderHistory{Records: []market.OrderRecord{
		{Order: market.Order{ClientOrderID: "agent", Symbol: "AAPL"}},
		{Order: market.Order{ClientOrderID: "by-hand", Symbol: "AAPL"}},
		{Order: market.Order{ClientOrderID: "fixture-run", Symbol: "AAPL"}},
	}, Truncated: true}
	entries := []OrderLogEntry{
		logEntry("alpaca", "agent", Submitted, `{}`, &market.Order{Symbol: "AAPL"}, after),
		logEntry("fixture", "fixture-run", Submitted, `{}`, &market.Order{Symbol: "AAPL"}, after),
		logEntry("", "old-reject", RejectedByHarness, `{"symbol":" aapl "}`, nil, after),
		logEntry("alpaca", "broker-reject", RejectedByBroker, `{"symbol":"AAPL"}`, nil, after.Add(time.Minute)),
		logEntry("alpaca", "other-symbol", RejectedByHarness, `{"symbol":"MSFT"}`, nil, after),
		logEntry("alpaca", "too-early", RejectedByHarness, `{"symbol":"AAPL"}`, nil, before),
		logEntry("fixture", "fixture-reject", RejectedByHarness, `{"symbol":"AAPL"}`, nil, after),
		logEntry("alpaca", "cancel", Cancelled, `{}`, &market.Order{Symbol: "AAPL"}, after),
	}
	view := JoinOrders(history, entries, OrderFilter{Broker: market.AlpacaBroker, Symbol: "AAPL", Since: since})
	placedBy := []string{}
	for _, order := range view.Orders {
		if order.PlacedBy == nil {
			placedBy = append(placedBy, "outside")
		} else {
			placedBy = append(placedBy, order.PlacedBy.Model)
		}
	}
	if got := strings.Join(placedBy, ","); got != "model-agent,outside,outside" {
		t.Fatalf("placed by = %s", got)
	}
	var rejected []string
	for _, entry := range view.Rejected {
		rejected = append(rejected, entry.ToolUseID)
	}
	if got := strings.Join(rejected, ","); got != "broker-reject,old-reject" {
		t.Fatalf("rejected = %s", got)
	}
	if !view.Truncated {
		t.Fatal("truncation from the broker must carry through")
	}
}

func TestJoinOrdersWithoutASymbolKeepsEveryRejection(t *testing.T) {
	entries := []OrderLogEntry{
		logEntry("fixture", "a", RejectedByHarness, `{"symbol":"AAPL"}`, nil, time.Now()),
		logEntry("fixture", "b", RejectedByHarness, `not json`, nil, time.Now()),
	}
	view := JoinOrders(market.OrderHistory{}, entries, OrderFilter{Broker: market.FixtureBroker})
	if len(view.Rejected) != 2 || view.Orders == nil {
		t.Fatalf("view = %+v", view)
	}
}

func TestParseChartRequest(t *testing.T) {
	now := time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		query     ChartQuery
		wantStart time.Time
		wantErr   bool
	}{
		{"defaults to a year of daily bars", ChartQuery{Symbol: "aapl"}, now.AddDate(-1, 0, 0), false},
		{"looks back 2 days for minute bars", ChartQuery{Symbol: "AAPL", Timeframe: "1min"}, now.AddDate(0, 0, -2), false},
		{"looks back 60 days for hourly bars", ChartQuery{Symbol: "AAPL", Timeframe: "1Hour"}, now.AddDate(0, 0, -60), false},
		{"keeps an explicit start", ChartQuery{Symbol: "AAPL", Timeframe: "1Min", Start: "2026-05-01"}, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), false},
		{"rejects a bad symbol", ChartQuery{Symbol: "../x"}, time.Time{}, true},
		{"rejects an unknown timeframe", ChartQuery{Symbol: "AAPL", Timeframe: "2Day"}, time.Time{}, true},
		{"counts days back from the broker clock", ChartQuery{Symbol: "AAPL", Timeframe: "5Min", Days: "5"}, now.AddDate(0, 0, -5), false},
		{"accepts the longest range", ChartQuery{Symbol: "AAPL", Days: "3660"}, now.AddDate(0, 0, -3660), false},
		{"rejects days with a start", ChartQuery{Symbol: "AAPL", Days: "5", Start: "2026-05-01"}, time.Time{}, true},
		{"rejects zero days", ChartQuery{Symbol: "AAPL", Days: "0"}, time.Time{}, true},
		{"rejects days past the limit", ChartQuery{Symbol: "AAPL", Days: "3661"}, time.Time{}, true},
		{"rejects days that are not a number", ChartQuery{Symbol: "AAPL", Days: "5d"}, time.Time{}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request, err := ParseChartRequest(c.query, now, 100)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v", err)
			}
			if !c.wantErr && (!request.Start.Equal(c.wantStart) || !request.End.Equal(now) || request.MaxRows != 100) {
				t.Fatalf("request = %+v", request)
			}
		})
	}
}

package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	herrors "dari/harness/errors"
	"dari/harness/market"
	"dari/harness/market/markettest"
	"dari/harness/version"
)

func TestParsePlaceOrder(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  market.OrderRequest
		valid bool
	}{
		{"defaults to a day market order", `{"symbol":"aapl","side":"BUY","qty":"2"}`, market.OrderRequest{ClientOrderID: "call", Symbol: "AAPL", Side: market.Buy, Qty: 2, Type: market.Market, TimeInForce: market.DayOrder}, true},
		{"reads a limit order", `{"symbol":"AAPL","side":"sell","qty":1,"type":"limit","limit_price":"101.5","time_in_force":"gtc"}`, market.OrderRequest{ClientOrderID: "call", Symbol: "AAPL", Side: market.Sell, Qty: 1, Type: market.Limit, LimitPrice: 101.5, TimeInForce: market.GoodTilCancelled}, true},
		{"accepts a whole quantity written as a decimal", `{"symbol":"AAPL","side":"buy","qty":"3.0"}`, market.OrderRequest{ClientOrderID: "call", Symbol: "AAPL", Side: market.Buy, Qty: 3, Type: market.Market, TimeInForce: market.DayOrder}, true},
		{"rejects a missing side", `{"symbol":"AAPL","qty":1}`, market.OrderRequest{}, false},
		{"rejects a fractional quantity", `{"symbol":"AAPL","side":"buy","qty":1.5}`, market.OrderRequest{}, false},
		{"rejects a zero quantity", `{"symbol":"AAPL","side":"buy","qty":0}`, market.OrderRequest{}, false},
		{"rejects a missing quantity", `{"symbol":"AAPL","side":"buy"}`, market.OrderRequest{}, false},
		{"rejects a limit order without a price", `{"symbol":"AAPL","side":"buy","qty":1,"type":"limit"}`, market.OrderRequest{}, false},
		{"rejects a limit price on a market order", `{"symbol":"AAPL","side":"buy","qty":1,"limit_price":100}`, market.OrderRequest{}, false},
		{"rejects an unknown time in force", `{"symbol":"AAPL","side":"buy","qty":1,"time_in_force":"ioc"}`, market.OrderRequest{}, false},
		{"rejects an invalid symbol", `{"symbol":"../x","side":"buy","qty":1}`, market.OrderRequest{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parsePlaceOrder(Call{ID: "call", Input: json.RawMessage(c.input)})
			if c.valid != (err == nil) || got != c.want {
				t.Fatalf("got %+v, err = %v", got, err)
			}
		})
	}
}

func TestCheckNotional(t *testing.T) {
	cases := []struct {
		name      string
		qty       int64
		reference float64
		valid     bool
	}{
		{"allows an order at the limit", 10, 100, true},
		{"refuses an order above the limit", 11, 100, false},
		{"refuses an order without a price", 1, 0, false},
		{"refuses an order with a negative price", 1, -5, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := checkNotional(c.qty, c.reference, 1000); c.valid != (err == nil) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func orderSettings(t *testing.T, maxNotional float64) Settings {
	settings := testSettings(t, 10)
	settings.Market.MaxOrderNotional = maxNotional
	settings.Market.OrderLog = filepath.Join(t.TempDir(), "orders.jsonl")
	return settings
}

func readOrderLog(t *testing.T, path string) []OrderLogEntry {
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var entries []OrderLogEntry
	for _, line := range strings.Split(strings.TrimSpace(string(contents)), "\n") {
		var entry OrderLogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func TestRunPlaceOrder(t *testing.T) {
	cases := []struct {
		name        string
		input       string
		maxNotional float64
		isError     bool
		outcome     OrderOutcome
	}{
		{"submits an order within the limit", `{"symbol":"AAPL","side":"buy","qty":2}`, 500, false, Submitted},
		{"refuses a market order above the limit at the quote", `{"symbol":"AAPL","side":"buy","qty":5}`, 500, true, RejectedByHarness},
		{"refuses a limit order above the limit at its price", `{"symbol":"AAPL","side":"buy","qty":2,"type":"limit","limit_price":300}`, 500, true, RejectedByHarness},
		{"refuses invalid input", `{"symbol":"AAPL","side":"short","qty":1}`, 500, true, RejectedByHarness},
		{"refuses a market order without a quote", `{"symbol":"MSFT","side":"buy","qty":1}`, 500, true, RejectedByHarness},
		{"reports a broker rejection", `{"symbol":"AAPL","side":"buy","qty":20}`, 5000, true, RejectedByBroker},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			settings := orderSettings(t, c.maxNotional)
			result := runPlaceOrder(t.Context(), settings, Call{ID: "toolu_1", Input: json.RawMessage(c.input)})
			if result.IsError != c.isError {
				t.Fatalf("result = %+v", result)
			}
			entries := readOrderLog(t, settings.Market.OrderLog)
			if len(entries) != 1 || entries[0].Outcome != c.outcome || entries[0].ToolUseID != "toolu_1" {
				t.Fatalf("log = %+v", entries)
			}
			if c.outcome == Submitted && (entries[0].Order == nil || entries[0].Order.ClientOrderID != "toolu_1") {
				t.Fatalf("logged order = %+v", entries[0].Order)
			}
		})
	}
}

func TestRunPlaceOrderSucceedsWhenTheLogCannotBeWritten(t *testing.T) {
	settings := orderSettings(t, 500)
	settings.Market.OrderLog = filepath.Join(t.TempDir(), "missing", "orders.jsonl")
	result := runPlaceOrder(t.Context(), settings, Call{ID: "toolu_1", Input: json.RawMessage(`{"symbol":"AAPL","side":"buy","qty":1}`)})
	if result.IsError || !strings.Contains(result.Content, "order log was not written") {
		t.Fatalf("result = %+v", result)
	}
}

func TestRunCancelOrder(t *testing.T) {
	settings := orderSettings(t, 500)
	placed := runPlaceOrder(t.Context(), settings, Call{ID: "toolu_1", Input: json.RawMessage(`{"symbol":"AAPL","side":"buy","qty":1,"type":"limit","limit_price":50}`)})
	var order market.Order
	if err := json.Unmarshal([]byte(placed.Content), &order); err != nil {
		t.Fatal(placed.Content)
	}
	first := runCancelOrder(t.Context(), settings, Call{ID: "toolu_2", Input: json.RawMessage(`{"order_id":"` + order.ID + `"}`)})
	second := runCancelOrder(t.Context(), settings, Call{ID: "toolu_3", Input: json.RawMessage(`{"order_id":"` + order.ID + `"}`)})
	missing := runCancelOrder(t.Context(), settings, Call{ID: "toolu_4", Input: json.RawMessage(`{}`)})
	if first.IsError || !second.IsError || !missing.IsError {
		t.Fatalf("first = %+v, second = %+v, missing = %+v", first, second, missing)
	}
	outcomes := []OrderOutcome{}
	for _, entry := range readOrderLog(t, settings.Market.OrderLog) {
		outcomes = append(outcomes, entry.Outcome)
	}
	if !slices.Equal(outcomes, []OrderOutcome{Submitted, Cancelled, CancelFailed, CancelFailed}) {
		t.Fatalf("outcomes = %v", outcomes)
	}
}

func TestPrepareOrderLogRefusesAPathInsideTheWorkspace(t *testing.T) {
	workspace := t.TempDir()
	if _, err := PrepareOrderLog(filepath.Join(workspace, ".dari", "orders.jsonl"), workspace); !herrors.HasCode(err, herrors.ToolSetup) {
		t.Fatalf("err = %v", err)
	}
	if _, err := PrepareOrderLog(filepath.Join(t.TempDir(), "logs", "orders.jsonl"), workspace); err != nil {
		t.Fatal(err)
	}
}

func TestOrderLogEntriesCarryTheirTags(t *testing.T) {
	settings := orderSettings(t, 500)
	settings.Market.Tags = OrderTags{Model: "dari-trader:v3", Strategy: "plan", Harness: version.Harness{Commit: "abc", Dirty: true}}
	runPlaceOrder(t.Context(), settings, Call{ID: "toolu_1", Input: json.RawMessage(`{"symbol":"AAPL","side":"buy","qty":1}`)})
	entry := readOrderLog(t, settings.Market.OrderLog)[0]
	if entry.Model != "dari-trader:v3" || entry.Strategy != "plan" || entry.Harness.Commit != "abc" || entry.MaxOrderNotional != 500 || entry.Broker != markettest.Name {
		t.Fatalf("entry = %+v", entry)
	}
}

func TestWithoutOrderTools(t *testing.T) {
	enabled := []string{"bash", "place_order", "bars", "cancel_order"}
	if got := WithoutOrderTools(enabled); !slices.Equal(got, []string{"bash", "bars"}) || !slices.Equal(enabled, []string{"bash", "place_order", "bars", "cancel_order"}) {
		t.Fatalf("got %v, enabled = %v", got, enabled)
	}
}

func TestQuotedPriceUsesTheSideThatFills(t *testing.T) {
	quote := market.Quote{Bid: 99, Ask: 101}
	if quotedPrice(quote, market.Buy) != 101 || quotedPrice(quote, market.Sell) != 99 {
		t.Fatal("buys must be checked at the ask and sells at the bid")
	}
}

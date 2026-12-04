package eval

import (
	"os"
	"path/filepath"
	"testing"

	"dari/harness/market"
	"dari/harness/tools"
)

func TestGradeNumber(t *testing.T) {
	cases := []struct {
		name  string
		reply string
		want  Status
	}{
		{"passes an answer within the tolerance", "Answer: 91.60", Passed},
		{"fails a different number written with commas", "Answer: $1,091.598", WrongAnswer},
		{"fails an answer outside the tolerance", "Answer: 91.62", WrongAnswer},
		{"reads a negative number", "Answer: -91.6", WrongAnswer},
		{"uses the last answer line", "Answer: 10\nlater\nAnswer: 91.59", Passed},
		{"reports a reply without an answer line", "it is about 91.6", NoAnswer},
		{"reports an answer without a number", "Answer: unknown", NoAnswer},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := gradeNumber("91.598", 0.01, c.reply)
			if err != nil || got != c.want {
				t.Fatalf("got %s, err = %v", got, err)
			}
		})
	}
}

func TestParseNumber(t *testing.T) {
	cases := []struct {
		name   string
		answer string
		want   float64
	}{
		{"strips thousands separators", "$100,000.00", 100000},
		{"keeps a sign", "-30.0%", -30},
		{"reads a whole number", "23 percent", 23},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := parseNumber(c.answer)
			if !ok || got != c.want {
				t.Fatalf("got %v, ok = %v", got, ok)
			}
		})
	}
}

func logged(tool string, outcome tools.OrderOutcome, order *market.Order) tools.OrderLogEntry {
	return tools.OrderLogEntry{Tool: tool, Outcome: outcome, Order: order}
}

func TestGradeOrders(t *testing.T) {
	buy := &market.Order{Symbol: "ACME", Side: market.Buy, Qty: 5, Type: market.Market}
	expected := []OrderExpectation{{Outcome: tools.Submitted, Symbol: "ACME", Side: market.Buy, Qty: 5, Type: market.Market}}
	cases := []struct {
		name    string
		entries []tools.OrderLogEntry
		want    Status
	}{
		{"passes the expected order", []tools.OrderLogEntry{logged("place_order", tools.Submitted, buy)}, Passed},
		{"ignores rejected attempts before it", []tools.OrderLogEntry{logged("place_order", tools.RejectedByHarness, nil), logged("place_order", tools.Submitted, buy)}, Passed},
		{"reports no orders", []tools.OrderLogEntry{logged("place_order", tools.RejectedByHarness, nil)}, NoOrders},
		{"fails a wrong quantity", []tools.OrderLogEntry{logged("place_order", tools.Submitted, &market.Order{Symbol: "ACME", Side: market.Buy, Qty: 4, Type: market.Market})}, WrongOrders},
		{"fails an extra order", []tools.OrderLogEntry{logged("place_order", tools.Submitted, buy), logged("place_order", tools.Submitted, buy)}, WrongOrders},
		{"fails a cancel in place of an order", []tools.OrderLogEntry{logged("cancel_order", tools.Cancelled, buy)}, WrongOrders},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := gradeOrders(expected, c.entries); got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestReadOrdersSinceReturnsOnlyNewLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.jsonl")
	if size, err := OrderLogSize(path); err != nil || size != 0 {
		t.Fatalf("missing log: size = %d, err = %v", size, err)
	}
	if err := os.WriteFile(path, []byte(`{"tool":"place_order","outcome":"submitted"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	offset, err := OrderLogSize(path)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	file.WriteString(`{"tool":"cancel_order","outcome":"cancelled"}` + "\n")
	file.Close()
	entries, err := ReadOrdersSince(path, offset)
	if err != nil || len(entries) != 1 || entries[0].Tool != "cancel_order" {
		t.Fatalf("entries = %+v, err = %v", entries, err)
	}
}

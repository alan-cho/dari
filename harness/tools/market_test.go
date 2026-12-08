package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dari/harness/market"
	"dari/harness/market/markettest"
)

var testNow = time.Date(2026, 6, 3, 20, 0, 0, 0, time.UTC)

func testSettings(t *testing.T, maxRows int) Settings {
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, DataDir), 0o755); err != nil {
		t.Fatal(err)
	}
	day := func(offset int, close float64) market.Bar {
		return market.Bar{Time: testNow.AddDate(0, 0, offset), Open: close, High: close, Low: close, Close: close, Volume: 100}
	}
	broker := &markettest.Broker{
		MarketClock: market.Clock{Now: testNow, IsOpen: true},
		Cash:        1000,
		History:     map[string]map[market.Timeframe][]market.Bar{"AAPL": {market.Day: {day(-2, 100), day(-1, 101.5), day(0, 102)}}},
	}
	return Settings{Workspace: workspace, Market: MarketSettings{Broker: broker, MaxBarRows: maxRows}}
}

func TestRunBars(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		maxRows int
		isError bool
		want    []string
	}{
		{"writes the bars to a CSV and names it", `{"symbol":"aapl"}`, 10, false, []string{"wrote 3 bars to data/AAPL_1Day_20250603_20260603.csv", "last: 2026-06-03T20:00:00Z,102,102,102,102,100"}},
		{"reports truncation at the row cap", `{"symbol":"AAPL"}`, 2, false, []string{"wrote 2 bars", "truncated at 2 rows"}},
		{"reports an empty range as an error", `{"symbol":"AAPL","start":"2020-01-01","end":"2020-02-01"}`, 10, true, []string{"no 1Day bars"}},
		{"reports a broker error as an error", `{"symbol":"MSFT"}`, 10, true, []string{"unknown symbol"}},
		{"reports an invalid symbol as an error", `{"symbol":"../x"}`, 10, true, []string{"symbol"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := runBars(t.Context(), testSettings(t, c.maxRows), Call{Input: json.RawMessage(c.input)})
			if result.IsError != c.isError {
				t.Fatalf("result = %+v", result)
			}
			for _, want := range c.want {
				if !strings.Contains(result.Content, want) {
					t.Fatalf("content %q does not contain %q", result.Content, want)
				}
			}
		})
	}
}

func TestRunBarsWritesReadableCSV(t *testing.T) {
	settings := testSettings(t, 10)
	result := runBars(t.Context(), settings, Call{Input: json.RawMessage(`{"symbol":"AAPL","start":"2026-06-02","end":"2026-06-03"}`)})
	if result.IsError {
		t.Fatal(result.Content)
	}
	written, err := os.ReadFile(filepath.Join(settings.Workspace, DataDir, "AAPL_1Day_20260602_20260603.csv"))
	if err != nil {
		t.Fatal(err)
	}
	want := "time,open,high,low,close,volume\n2026-06-02T20:00:00Z,101.5,101.5,101.5,101.5,100\n2026-06-03T20:00:00Z,102,102,102,102,100\n"
	if string(written) != want {
		t.Fatalf("csv = %q", written)
	}
}

func TestRunQuoteUppercasesTheSymbol(t *testing.T) {
	result := runQuote(t.Context(), testSettings(t, 10), Call{Input: json.RawMessage(`{"symbol":"aapl"}`)})
	if result.IsError || !strings.Contains(result.Content, `"ask":102`) {
		t.Fatalf("result = %+v", result)
	}
}

func TestUsesBroker(t *testing.T) {
	if UsesBroker([]string{"bash"}) || !UsesBroker([]string{"bash", "account"}) {
		t.Fatal("UsesBroker must be true only when a market tool is enabled")
	}
}

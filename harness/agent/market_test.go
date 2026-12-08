package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dari/harness/api"
	"dari/harness/market"
	"dari/harness/market/markettest"
	"dari/harness/tools"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func marketToolConfig(t *testing.T) tools.Config {
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, tools.DataDir), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 3, 20, 0, 0, 0, time.UTC)
	bars := []market.Bar{
		{Time: now.AddDate(0, 0, -1), Open: 99, High: 101, Low: 98, Close: 100, Volume: 1000},
		{Time: now, Open: 100, High: 103, Low: 99, Close: 102, Volume: 1200},
	}
	broker := &markettest.Broker{
		MarketClock: market.Clock{Now: now, IsOpen: true},
		Cash:        10000,
		History:     map[string]map[market.Timeframe][]market.Bar{"AAPL": {market.Day: bars}},
	}
	return tools.Config{
		Enabled:  []string{"bars", "place_order", "account"},
		MaxTurns: 5,
		Settings: tools.Settings{
			Workspace: workspace,
			Market:    tools.MarketSettings{Broker: broker, MaxBarRows: 100, MaxOrderNotional: 1000, OrderLog: filepath.Join(t.TempDir(), "orders.jsonl")},
		},
	}
}

func marketCall(id string, name string, input string) modelReply {
	block := api.Block{Type: api.ToolUse, ID: id, Name: name, Input: json.RawMessage(input)}
	return modelReply{api.Message{Role: api.Assistant, Blocks: []api.Block{block}}, anthropic.StopReasonToolUse}
}

func TestMarketToolsThroughTheLoop(t *testing.T) {
	config := marketToolConfig(t)
	call := scripted(
		marketCall("toolu_bars", "bars", `{"symbol":"aapl","start":"2026-06-01"}`),
		marketCall("toolu_order", "place_order", `{"symbol":"AAPL","side":"buy","qty":"2"}`),
		marketCall("toolu_account", "account", `{}`),
		textReply("bought 2 AAPL", anthropic.StopReasonEndTurn),
	)
	messages, _, err := runLoop(context.Background(), config.MaxTurns, call, callTool(config), []api.Message{api.TextMessage(api.User, "buy 2 AAPL")})
	if err != nil {
		t.Fatal(err)
	}
	results := map[string]api.Block{}
	for _, message := range messages {
		for _, block := range message.Blocks {
			if block.Type == api.ToolResult {
				results[block.ToolUseID] = block
			}
		}
	}
	for id, result := range results {
		if result.IsError {
			t.Fatalf("%s failed: %s", id, result.Content)
		}
	}
	if !strings.Contains(results["toolu_bars"].Content, "wrote 2 bars to data/AAPL_1Day_20260601_20260603.csv") {
		t.Fatalf("bars = %s", results["toolu_bars"].Content)
	}
	if _, err := os.Stat(filepath.Join(config.Settings.Workspace, tools.DataDir, "AAPL_1Day_20260601_20260603.csv")); err != nil {
		t.Fatal(err)
	}
	var account market.Account
	if err := json.Unmarshal([]byte(results["toolu_account"].Content), &account); err != nil {
		t.Fatal(err)
	}
	if len(account.Positions) != 1 || account.Positions[0].Qty != 2 || account.Cash != 10000-2*102 {
		t.Fatalf("account = %+v", account)
	}
	log, err := os.ReadFile(config.Settings.Market.OrderLog)
	if err != nil || !strings.Contains(string(log), `"tool_use_id":"toolu_order"`) || !strings.Contains(string(log), `"outcome":"submitted"`) {
		t.Fatalf("order log = %s, err = %v", log, err)
	}
}

func orderRequest() market.OrderRequest {
	return market.OrderRequest{ClientOrderID: "a", Symbol: "AAPL", Side: market.Buy, Qty: 1, Type: market.Market, TimeInForce: market.DayOrder}
}

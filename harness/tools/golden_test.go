package tools

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const goldenToolResults = "../../web/client/session/testdata/tool-results.json"

type goldenResult struct {
	Name    string          `json:"name"`
	Input   json.RawMessage `json:"input"`
	Content string          `json:"content"`
	IsError bool            `json:"is_error"`
}

type goldenCall struct {
	name  string
	input string
}

func TestToolResultsMatchTheGoldenFile(t *testing.T) {
	settings := fixtureSettings(t, 10)
	settings.BashTimeout = 10 * time.Second
	settings.OutputMax = 20000
	settings.Market.MaxOrderNotional = 1000
	settings.Market.OrderLog = filepath.Join(t.TempDir(), "orders.jsonl")
	unloggable := settings
	unloggable.Market.OrderLog = filepath.Join(t.TempDir(), "missing", "orders.jsonl")

	calls := []goldenCall{
		{bashName, `{"command":"echo hello && echo world"}`},
		{bashName, `{"command":"echo broken >&2; exit 3"}`},
		{barsName, `{"symbol":"aapl"}`},
		{quoteName, `{"symbol":"AAPL"}`},
		{quoteName, `{"symbol":"MSFT"}`},
		{placeOrderName, `{"symbol":"AAPL","side":"buy","qty":2}`},
		{placeOrderName, `{"symbol":"AAPL","side":"buy","qty":1,"type":"limit","limit_price":50}`},
		{placeOrderName, `{"symbol":"AAPL","side":"buy","qty":100}`},
		{cancelOrderName, `{"order_id":"fixture-2"}`},
		{accountName, `{}`},
	}
	var results []goldenResult
	for index, call := range calls {
		result := Run(t.Context(), settings, Names(), call.name, Call{ID: "toolu_" + string(rune('a'+index)), Input: json.RawMessage(call.input)})
		results = append(results, goldenResult{Name: call.name, Input: json.RawMessage(call.input), Content: result.Content, IsError: result.IsError})
	}
	unlogged := `{"symbol":"AAPL","side":"sell","qty":1}`
	result := Run(t.Context(), unloggable, Names(), placeOrderName, Call{ID: "toolu_unlogged", Input: json.RawMessage(unlogged)})
	results = append(results, goldenResult{Name: placeOrderName, Input: json.RawMessage(unlogged), Content: scrubTempDir(result.Content, unloggable.Market.OrderLog), IsError: result.IsError})

	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		t.Fatal(err)
	}
	encoded := buffer.Bytes()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(goldenToolResults, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := os.ReadFile(goldenToolResults)
	if err != nil {
		t.Fatalf("%v: run UPDATE_GOLDEN=1 go test ./harness/tools to create it", err)
	}
	if !bytes.Equal(saved, encoded) {
		t.Fatalf("tool results changed; run UPDATE_GOLDEN=1 go test ./harness/tools and check the web tool cards\n%s", encoded)
	}
}

func scrubTempDir(content string, path string) string {
	return string(bytes.ReplaceAll([]byte(content), []byte(filepath.Dir(path)), []byte("<tmp>")))
}

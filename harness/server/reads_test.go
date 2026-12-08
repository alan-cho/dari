package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dari/harness/agent"
	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/market"
	"dari/harness/tools"
)

var fixtureNow = time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)

func fixtureReads(t *testing.T) Reads {
	bars := []market.Bar{
		{Time: fixtureNow.AddDate(0, 0, -400), Open: 1, High: 1, Low: 1, Close: 1},
		{Time: fixtureNow.AddDate(0, 0, -1), Open: 1, High: 2, Low: 1, Close: 2},
		{Time: fixtureNow, Open: 2, High: 3, Low: 2, Close: 3},
	}
	broker := market.NewFixture(market.FixtureData{
		Clock: market.Clock{Now: fixtureNow, IsOpen: true},
		Cash:  1000,
		Bars:  map[string]map[market.Timeframe][]market.Bar{"ACME": {market.Day: bars}},
	})
	if _, err := broker.PlaceOrder(t.Context(), market.OrderRequest{ClientOrderID: "toolu_1", Symbol: "ACME", Side: market.Buy, Qty: 1, Type: market.Market, TimeInForce: market.DayOrder}); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "orders.jsonl")
	lines := `{"broker":"fixture","tool_use_id":"toolu_1","outcome":"submitted","model":"trader"}` + "\n" + `{"broker":"fixture","tool_use_id":"toolu_2","outcome":"rejected_by_harness","time":"2026-12-04T10:00:00Z","input":{"symbol":"acme"}}` + "\n" + `{"broker":"fix`
	if err := os.WriteFile(log, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	return Reads{Broker: broker, OrderLog: log, MaxBarRows: 100}
}

func get(t *testing.T, reads Reads, target string, out any) int {
	recorder := httptest.NewRecorder()
	NewHandler(agent.NewClient(tools.Startup{}), reads).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("%s: %v in %s", target, err, recorder.Body.String())
	}
	return recorder.Code
}

func TestReadRouteErrors(t *testing.T) {
	cases := []struct {
		name   string
		reads  Reads
		target string
		status int
		code   herrors.Code
	}{
		{"bars without a broker", Reads{}, "/market/bars?symbol=ACME", http.StatusBadRequest, herrors.ToolUnavailable},
		{"account without a broker", Reads{}, "/market/account", http.StatusBadRequest, herrors.ToolUnavailable},
		{"orders without a broker", Reads{}, "/orders", http.StatusBadRequest, herrors.ToolUnavailable},
		{"assets without a broker", Reads{}, "/market/assets", http.StatusBadRequest, herrors.ToolUnavailable},
		{"bars with days and a start", fixtureReads(t), "/market/bars?symbol=ACME&days=5&start=2026-05-01", http.StatusBadRequest, herrors.BadRequest},
		{"bars for a malformed symbol", fixtureReads(t), "/market/bars?symbol=../x", http.StatusBadRequest, herrors.BadRequest},
		{"bars for a symbol the broker does not know", fixtureReads(t), "/market/bars?symbol=XYZ", http.StatusBadGateway, herrors.BrokerRequest},
		{"orders with a malformed since", fixtureReads(t), "/orders?since=yesterday", http.StatusBadRequest, herrors.BadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body api.ErrorResponse
			status := get(t, c.reads, c.target, &body)
			if status != c.status || body.Code != c.code || body.Detail == "" {
				t.Fatalf("status = %d, body = %+v", status, body)
			}
		})
	}
}

func TestBarsRouteUsesTheBrokerClock(t *testing.T) {
	var body api.BarsResponse
	if status := get(t, fixtureReads(t), "/market/bars?symbol=acme", &body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if body.Symbol != "ACME" || len(body.Bars) != 2 || !body.End.Equal(fixtureNow) {
		t.Fatalf("body = %+v", body)
	}
}

func TestOrdersRouteJoinsTheLog(t *testing.T) {
	var body tools.OrderView
	if status := get(t, fixtureReads(t), "/orders?symbol=ACME&since=2026-05-01T00:00:00Z", &body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(body.Orders) != 1 || body.Orders[0].PlacedBy == nil || body.Orders[0].PlacedBy.Model != "trader" || body.Orders[0].FilledAt == nil {
		t.Fatalf("orders = %+v", body.Orders)
	}
	if len(body.Rejected) != 1 || body.Skipped != 1 {
		t.Fatalf("rejected = %+v, skipped = %d", body.Rejected, body.Skipped)
	}
}

func TestBarsRouteCountsDaysFromTheBrokerClock(t *testing.T) {
	var body api.BarsResponse
	if status := get(t, fixtureReads(t), "/market/bars?symbol=ACME&days=2", &body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if !body.Start.Equal(fixtureNow.AddDate(0, 0, -2)) || len(body.Bars) != 2 {
		t.Fatalf("body = %+v", body)
	}
}

func TestAssetsRouteListsTheBrokerSymbols(t *testing.T) {
	var body api.AssetsResponse
	if status := get(t, fixtureReads(t), "/market/assets", &body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(body.Assets) != 1 || body.Assets[0].Symbol != "ACME" || body.Stale || body.FetchedAt.IsZero() {
		t.Fatalf("body = %+v", body)
	}
}

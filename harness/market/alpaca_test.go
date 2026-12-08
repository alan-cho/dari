package market

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type recorded struct {
	method string
	path   string
	query  string
	body   string
}

func alpacaServer(t *testing.T, routes map[string]func(r *http.Request) (int, string)) (*Alpaca, *[]recorded) {
	var calls []recorded
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(alpacaKeyHeader) != "key" || r.Header.Get(alpacaSecretHeader) != "secret" {
			t.Errorf("missing auth headers on %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, recorded{r.Method, r.URL.Path, r.URL.RawQuery, string(body)})
		route, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		status, response := route(r)
		w.WriteHeader(status)
		io.WriteString(w, response)
	}))
	t.Cleanup(server.Close)
	return &Alpaca{http: server.Client(), tradingURL: server.URL, dataURL: server.URL, keyID: "key", secret: "secret"}, &calls
}

func fixed(status int, body string) func(*http.Request) (int, string) {
	return func(*http.Request) (int, string) { return status, body }
}

func barsRequest(maxRows int) BarsRequest {
	return BarsRequest{Symbol: "AAPL", Timeframe: Day, Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC), MaxRows: maxRows}
}

func pagedBars(r *http.Request) (int, string) {
	if r.URL.Query().Get("page_token") == "" {
		return 200, `{"bars":{"AAPL":[{"t":"2024-01-02T05:00:00Z","o":1,"h":2,"l":0.5,"c":1.5,"v":100},{"t":"2024-01-03T05:00:00Z","o":1.5,"h":2,"l":1,"c":1.8,"v":90}]},"next_page_token":"p2"}`
	}
	return 200, `{"bars":{"AAPL":[{"t":"2024-01-04T05:00:00Z","o":1.8,"h":2,"l":1.7,"c":1.9,"v":80}]},"next_page_token":null}`
}

func TestAlpacaBarsFollowsPages(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/stocks/bars": pagedBars})
	bars, err := alpaca.Bars(t.Context(), barsRequest(100))
	if err != nil {
		t.Fatal(err)
	}
	if len(bars.Bars) != 3 || bars.Truncated || bars.Bars[2].Close != 1.9 || len(*calls) != 2 {
		t.Fatalf("bars = %+v, calls = %d", bars, len(*calls))
	}
	for _, want := range []string{"adjustment=all", "feed=sip", "symbols=AAPL", "timeframe=1Day", "limit=100"} {
		if !strings.Contains((*calls)[0].query, want) {
			t.Fatalf("query %q is missing %q", (*calls)[0].query, want)
		}
	}
	if !strings.Contains((*calls)[1].query, "page_token=p2") || !strings.Contains((*calls)[1].query, "limit=98") {
		t.Fatalf("second query = %q", (*calls)[1].query)
	}
}

func TestAlpacaBarsStopsAtTheRowCap(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/stocks/bars": pagedBars})
	bars, err := alpaca.Bars(t.Context(), barsRequest(2))
	if err != nil {
		t.Fatal(err)
	}
	if len(bars.Bars) != 2 || !bars.Truncated || len(*calls) != 1 {
		t.Fatalf("bars = %+v, calls = %d", bars, len(*calls))
	}
}

func TestSipEnd(t *testing.T) {
	now := time.Date(2026, 6, 1, 15, 0, 0, 0, time.UTC)
	if got := sipEnd(now, now); !got.Equal(now.Add(-sipDelay)) {
		t.Fatalf("recent end = %v", got)
	}
	old := now.Add(-time.Hour)
	if got := sipEnd(old, now); !got.Equal(old) {
		t.Fatalf("old end = %v", got)
	}
}

func TestAlpacaQuote(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){
		"GET /v2/stocks/quotes/latest": fixed(200, `{"quotes":{"AAPL":{"t":"2026-06-01T14:30:00Z","ap":101.2,"as":1,"bp":101.1,"bs":2}}}`),
	})
	quote, err := alpaca.Quote(t.Context(), "AAPL")
	if err != nil || quote.Ask != 101.2 || quote.Bid != 101.1 || !strings.Contains((*calls)[0].query, "feed=iex") {
		t.Fatalf("quote = %+v, err = %v", quote, err)
	}
	if _, err := alpaca.Quote(t.Context(), "MSFT"); err == nil {
		t.Fatal("a symbol missing from the response must be an error")
	}
}

func accountRoutes(positions string) map[string]func(*http.Request) (int, string) {
	return map[string]func(*http.Request) (int, string){
		"GET /v2/account":   fixed(200, `{"cash":"900.5","equity":"1001.5","buying_power":"1801"}`),
		"GET /v2/positions": fixed(200, positions),
		"GET /v2/orders":    fixed(200, `[{"id":"o1","client_order_id":"toolu_1","symbol":"AAPL","side":"buy","qty":"1","type":"limit","limit_price":"90","time_in_force":"day","status":"new","filled_qty":"0","filled_avg_price":null}]`),
		"GET /v2/clock":     fixed(200, `{"timestamp":"2026-06-01T10:00:00-04:00","is_open":true,"next_open":"2026-06-02T09:30:00-04:00","next_close":"2026-06-01T16:00:00-04:00"}`),
	}
}

func TestAlpacaAccount(t *testing.T) {
	alpaca, _ := alpacaServer(t, accountRoutes(`[{"symbol":"AAPL","qty":"1","avg_entry_price":"100","market_value":"101"}]`))
	account, err := alpaca.Account(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if account.Cash != 900.5 || account.Equity != 1001.5 || account.Positions[0].Qty != 1 || account.OpenOrders[0].LimitPrice != 90 || !account.Clock.IsOpen {
		t.Fatalf("account = %+v", account)
	}
}

func TestAlpacaAccountRejectsFractionalShares(t *testing.T) {
	alpaca, _ := alpacaServer(t, accountRoutes(`[{"symbol":"AAPL","qty":"0.5","avg_entry_price":"100","market_value":"50"}]`))
	if _, err := alpaca.Account(t.Context()); err == nil {
		t.Fatal("expected an error for a fractional position")
	}
}

func TestAlpacaPlaceOrderSendsStrings(t *testing.T) {
	cases := []struct {
		name    string
		request OrderRequest
		want    map[string]string
		absent  string
	}{
		{"sends a market order without a limit price", OrderRequest{ClientOrderID: "toolu_1", Symbol: "AAPL", Side: Buy, Qty: 2, Type: Market, TimeInForce: DayOrder}, map[string]string{"qty": "2", "client_order_id": "toolu_1", "type": "market"}, "limit_price"},
		{"sends a limit order with its price", OrderRequest{ClientOrderID: "toolu_2", Symbol: "AAPL", Side: Sell, Qty: 1, Type: Limit, LimitPrice: 101.25, TimeInForce: GoodTilCancelled}, map[string]string{"limit_price": "101.25", "time_in_force": "gtc", "side": "sell"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){
				"POST /v2/orders": fixed(200, `{"id":"o1","client_order_id":"x","symbol":"AAPL","side":"buy","qty":"2","type":"market","time_in_force":"day","status":"accepted","filled_qty":"0"}`),
			})
			order, err := alpaca.PlaceOrder(t.Context(), c.request)
			if err != nil || order.ID != "o1" || order.Status != "accepted" {
				t.Fatalf("order = %+v, err = %v", order, err)
			}
			var body map[string]any
			if err := json.Unmarshal([]byte((*calls)[0].body), &body); err != nil {
				t.Fatal(err)
			}
			for key, value := range c.want {
				if body[key] != value {
					t.Fatalf("body[%s] = %#v, want %q", key, body[key], value)
				}
			}
			if _, ok := body[c.absent]; c.absent != "" && ok {
				t.Fatalf("body has %s: %v", c.absent, body)
			}
		})
	}
}

func TestAlpacaCancelOrderReadsTheOrderBack(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){
		"DELETE /v2/orders/o1": fixed(http.StatusNoContent, ""),
		"GET /v2/orders/o1":    fixed(200, `{"id":"o1","client_order_id":"x","symbol":"AAPL","side":"buy","qty":"1","type":"limit","limit_price":"90","time_in_force":"day","status":"canceled","filled_qty":"0"}`),
	})
	order, err := alpaca.CancelOrder(t.Context(), "o1")
	if err != nil || order.Status != Cancelled || len(*calls) != 2 {
		t.Fatalf("order = %+v, err = %v", order, err)
	}
}

func TestAlpacaErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"surfaces the broker message", http.StatusForbidden, `{"code":40310000,"message":"insufficient buying power"}`, "403: insufficient buying power"},
		{"explains the rate limit", http.StatusTooManyRequests, `{"message":"too many requests"}`, "rate limit"},
		{"keeps a non-JSON body", http.StatusBadGateway, `bad gateway`, "502: bad gateway"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			alpaca, _ := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/clock": fixed(c.status, c.body)})
			_, err := alpaca.Clock(t.Context())
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestAlpacaOrders(t *testing.T) {
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){
		"GET /v2/orders": fixed(200, `[
			{"id":"o2","client_order_id":"toolu_2","symbol":"AAPL","side":"sell","qty":"1","type":"limit","limit_price":"200","time_in_force":"gtc","status":"accepted","filled_qty":"0","filled_avg_price":null,"submitted_at":"2026-06-02T14:00:00.123456Z","filled_at":null},
			{"id":"o1","client_order_id":"toolu_1","symbol":"AAPL","side":"buy","qty":"2","type":"market","time_in_force":"day","status":"filled","filled_qty":"2","filled_avg_price":"101.5","submitted_at":"2026-06-01T23:00:00Z","filled_at":"2026-06-02T13:30:01.5Z"}
		]`),
	})
	since := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	history, err := alpaca.Orders(t.Context(), OrdersRequest{Symbol: "AAPL", Since: since, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	query := (*calls)[0].query
	for _, want := range []string{"status=all", "direction=desc", "limit=2", "symbols=AAPL", "after=2026-05-01T00%3A00%3A00Z"} {
		if !strings.Contains(query, want) {
			t.Fatalf("query %q has no %q", query, want)
		}
	}
	open, filled := history.Records[0], history.Records[1]
	if open.FilledAt != nil || open.SubmittedAt.IsZero() {
		t.Fatalf("open = %+v", open)
	}
	if filled.FilledAt == nil || !filled.FilledAt.Equal(time.Date(2026, 6, 2, 13, 30, 1, 500000000, time.UTC)) || filled.FilledAvgPrice != 101.5 {
		t.Fatalf("filled = %+v", filled)
	}
	if !history.Truncated {
		t.Fatal("a full page must report truncation")
	}
}

func TestAlpacaOrdersRejectsABadTime(t *testing.T) {
	alpaca, _ := alpacaServer(t, map[string]func(*http.Request) (int, string){
		"GET /v2/orders": fixed(200, `[{"id":"o1","symbol":"AAPL","side":"buy","qty":"1","type":"market","status":"filled","filled_qty":"1","submitted_at":"yesterday"}]`),
	})
	if _, err := alpaca.Orders(t.Context(), OrdersRequest{}); err == nil {
		t.Fatal("expected an error for an unparseable submitted_at")
	}
}

func TestAlpacaAssetsKeepsTradableListedSymbols(t *testing.T) {
	listing := `[
		{"symbol":"MSFT","name":"Microsoft","exchange":"NASDAQ","tradable":true},
		{"symbol":"HALT","name":"Halted","exchange":"NYSE","tradable":false},
		{"symbol":"RYCEY","name":"Rolls-Royce","exchange":"OTC","tradable":true},
		{"symbol":"BRK/B","name":"Bad symbol","exchange":"NYSE","tradable":true},
		{"symbol":"AAPL","name":"Apple","exchange":"NASDAQ","tradable":true},
		{"symbol":"RLJ.PRA","name":"RLJ preferred","exchange":"NYSE","tradable":true}
	]`
	alpaca, calls := alpacaServer(t, map[string]func(*http.Request) (int, string){"GET /v2/assets": fixed(200, listing)})
	assets, err := alpaca.Assets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var symbols []string
	for _, asset := range assets {
		symbols = append(symbols, asset.Symbol)
	}
	if strings.Join(symbols, ",") != "AAPL,MSFT,RLJ.PRA" || assets[0].Name != "Apple" || assets[0].Exchange != "NASDAQ" {
		t.Fatalf("assets = %+v", assets)
	}
	if query := (*calls)[0].query; !strings.Contains(query, "status=active") || !strings.Contains(query, "asset_class=us_equity") {
		t.Fatalf("query = %s", query)
	}
}

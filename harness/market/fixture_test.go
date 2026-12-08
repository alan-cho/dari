package market

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var (
	day1 = time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)
	day2 = day1.AddDate(0, 0, 1)
	day3 = day1.AddDate(0, 0, 2)
)

func testData(isOpen bool) FixtureData {
	return FixtureData{
		Clock: Clock{Now: day2, IsOpen: isOpen},
		Cash:  1000,
		Bars: map[string]map[Timeframe][]Bar{
			"AAPL": {Day: {
				{Time: day1, Open: 1, High: 1, Low: 1, Close: 100},
				{Time: day2, Open: 1, High: 1, Low: 1, Close: 110},
				{Time: day3, Open: 1, High: 1, Low: 1, Close: 999},
			}},
		},
	}
}

func TestSelectBars(t *testing.T) {
	cases := []struct {
		name      string
		request   BarsRequest
		closes    []float64
		truncated bool
		err       error
	}{
		{"returns bars in range up to the clock", BarsRequest{Symbol: "AAPL", Timeframe: Day, Start: day1, End: day3}, []float64{100, 110}, false, nil},
		{"includes both ends of the range", BarsRequest{Symbol: "AAPL", Timeframe: Day, Start: day2, End: day2}, []float64{110}, false, nil},
		{"stops at the row cap and reports truncation", BarsRequest{Symbol: "AAPL", Timeframe: Day, Start: day1, End: day3, MaxRows: 1}, []float64{100}, true, nil},
		{"does not report truncation when the cap is not reached", BarsRequest{Symbol: "AAPL", Timeframe: Day, Start: day1, End: day3, MaxRows: 2}, []float64{100, 110}, false, nil},
		{"rejects an unknown symbol", BarsRequest{Symbol: "MSFT", Timeframe: Day, Start: day1, End: day3}, nil, false, ErrUnknownSymbol},
		{"rejects a timeframe without data", BarsRequest{Symbol: "AAPL", Timeframe: Hour, Start: day1, End: day3}, nil, false, ErrNoData},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := selectBars(testData(true), c.request)
			if !errors.Is(err, c.err) {
				t.Fatalf("err = %v, want %v", err, c.err)
			}
			if len(got.Bars) != len(c.closes) || got.Truncated != c.truncated {
				t.Fatalf("got %+v", got)
			}
			for index, bar := range got.Bars {
				if bar.Close != c.closes[index] {
					t.Fatalf("bar %d close = %v, want %v", index, bar.Close, c.closes[index])
				}
			}
		})
	}
}

func TestLatestQuoteIgnoresBarsAfterTheClock(t *testing.T) {
	quote, err := latestQuote(testData(true), "AAPL")
	if err != nil || quote.Bid != 110 || quote.Ask != 110 {
		t.Fatalf("quote = %+v, err = %v", quote, err)
	}
}

func order(side Side, qty int64, kind OrderType, limit float64, id string) OrderRequest {
	return OrderRequest{ClientOrderID: id, Symbol: "AAPL", Side: side, Qty: qty, Type: kind, LimitPrice: limit, TimeInForce: DayOrder}
}

func TestSubmit(t *testing.T) {
	cases := []struct {
		name    string
		isOpen  bool
		request OrderRequest
		status  OrderStatus
		cash    float64
		err     error
	}{
		{"fills a market buy at the quote while open", true, order(Buy, 2, Market, 0, "a"), Filled, 780, nil},
		{"fills a market sell at the quote while open", true, order(Sell, 1, Market, 0, "a"), Filled, 1110, nil},
		{"queues a market order while closed", false, order(Buy, 2, Market, 0, "a"), Accepted, 1000, nil},
		{"fills a buy limit at or above the quote", true, order(Buy, 1, Limit, 110, "a"), Filled, 890, nil},
		{"queues a buy limit below the quote", true, order(Buy, 1, Limit, 109.99, "a"), Accepted, 1000, nil},
		{"queues a sell limit above the quote", true, order(Sell, 1, Limit, 110.01, "a"), Accepted, 1000, nil},
		{"fills a sell limit at or below the quote", true, order(Sell, 1, Limit, 110, "a"), Filled, 1110, nil},
		{"rejects a buy costing more than cash", true, order(Buy, 10, Market, 0, "a"), "", 1000, ErrInsufficientFunds},
		{"rejects a zero quantity", true, order(Buy, 0, Market, 0, "a"), "", 1000, ErrInvalidOrder},
		{"rejects a limit order without a price", true, order(Buy, 1, Limit, 0, "a"), "", 1000, ErrInvalidOrder},
		{"rejects an unknown side", true, order("hold", 1, Market, 0, "a"), "", 1000, ErrInvalidOrder},
		{"rejects an unknown time in force", true, OrderRequest{ClientOrderID: "a", Symbol: "AAPL", Side: Buy, Qty: 1, Type: Market, TimeInForce: "ioc"}, "", 1000, ErrInvalidOrder},
		{"rejects an unknown symbol", true, OrderRequest{ClientOrderID: "a", Symbol: "MSFT", Side: Buy, Qty: 1, Type: Market, TimeInForce: DayOrder}, "", 1000, ErrUnknownSymbol},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := testData(c.isOpen)
			book, placed, err := submit(data, openingLedger(data), c.request)
			if !errors.Is(err, c.err) {
				t.Fatalf("err = %v, want %v", err, c.err)
			}
			if placed.Status != c.status || book.cash != c.cash {
				t.Fatalf("status = %q, cash = %v", placed.Status, book.cash)
			}
		})
	}
}

func TestSubmitRejectsAReusedClientOrderID(t *testing.T) {
	data := testData(true)
	book, _, err := submit(data, openingLedger(data), order(Buy, 1, Market, 0, "same"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := submit(data, book, order(Buy, 1, Market, 0, "same")); !errors.Is(err, ErrDuplicateOrder) {
		t.Fatalf("err = %v", err)
	}
}

func TestPositionsAfterFills(t *testing.T) {
	cases := []struct {
		name  string
		fills []Order
		qty   int64
		entry float64
	}{
		{"averages entries in the same direction", []Order{filled(Buy, 1, 100), filled(Buy, 3, 120)}, 4, 115},
		{"keeps the entry when reducing", []Order{filled(Buy, 4, 100), filled(Sell, 1, 130)}, 3, 100},
		{"resets the entry when crossing zero", []Order{filled(Buy, 1, 100), filled(Sell, 3, 130)}, -2, 130},
		{"removes a closed position", []Order{filled(Buy, 2, 100), filled(Sell, 2, 130)}, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			book := openingLedger(testData(true))
			for _, order := range c.fills {
				book = fill(book, order)
			}
			position := book.positions["AAPL"]
			if position.Qty != c.qty || position.AvgEntryPrice != c.entry {
				t.Fatalf("position = %+v", position)
			}
		})
	}
}

func filled(side Side, qty int64, price float64) Order {
	return Order{Symbol: "AAPL", Side: side, FilledQty: qty, FilledAvgPrice: price}
}

func TestAccountValuesPositionsAtTheQuote(t *testing.T) {
	data := testData(true)
	book, _, err := submit(data, openingLedger(data), order(Buy, 2, Market, 0, "a"))
	if err != nil {
		t.Fatal(err)
	}
	book, _, err = submit(data, book, order(Buy, 1, Limit, 50, "b"))
	if err != nil {
		t.Fatal(err)
	}
	account := accountOf(data, book)
	if account.Cash != 780 || account.Equity != 1000 || len(account.Positions) != 1 || len(account.OpenOrders) != 1 || account.OpenOrders[0].ClientOrderID != "b" {
		t.Fatalf("account = %+v", account)
	}
}

func TestCancel(t *testing.T) {
	data := testData(true)
	book, _, _ := submit(data, openingLedger(data), order(Buy, 1, Market, 0, "filled"))
	book, _, _ = submit(data, book, order(Buy, 1, Limit, 50, "open"))
	cases := []struct {
		name string
		id   string
		err  error
	}{
		{"cancels an open order", "fixture-2", nil},
		{"refuses a filled order", "fixture-1", ErrNotCancellable},
		{"refuses an unknown order", "fixture-9", ErrUnknownOrder},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, cancelled, err := cancel(book, c.id)
			if !errors.Is(err, c.err) {
				t.Fatalf("err = %v, want %v", err, c.err)
			}
			if c.err == nil && (cancelled.Status != Cancelled || len(accountOf(data, next).OpenOrders) != 0) {
				t.Fatalf("cancelled = %+v", cancelled)
			}
		})
	}
	if len(accountOf(data, book).OpenOrders) != 1 {
		t.Fatal("cancel changed the ledger it was given")
	}
}

func TestResetRestoresTheOpeningLedger(t *testing.T) {
	fixture := NewFixture(testData(true))
	if _, err := fixture.PlaceOrder(t.Context(), order(Buy, 1, Market, 0, "a")); err != nil {
		t.Fatal(err)
	}
	fixture.Reset()
	account, _ := fixture.Account(t.Context())
	if account.Cash != 1000 || len(account.Positions) != 0 {
		t.Fatalf("account = %+v", account)
	}
	if _, err := fixture.PlaceOrder(t.Context(), order(Buy, 1, Market, 0, "a")); err != nil {
		t.Fatalf("client order id was not freed: %v", err)
	}
}

func TestParseBarsCSV(t *testing.T) {
	cases := []struct {
		name  string
		input string
		rows  int
		valid bool
	}{
		{"parses rows and sorts them by time", "time,open,high,low,close,volume\n2026-06-02T20:00:00Z,2,2,2,2,10\n2026-06-01T20:00:00Z,1,1,1,1,10\n", 2, true},
		{"rejects a wrong header", "date,open,high,low,close,volume\n", 0, false},
		{"rejects a missing column", "time,open,high,low,close,volume\n2026-06-01T20:00:00Z,1,1,1,1\n", 0, false},
		{"rejects a bad time", "time,open,high,low,close,volume\n2026-06-01,1,1,1,1,10\n", 0, false},
		{"rejects a zero price", "time,open,high,low,close,volume\n2026-06-01T20:00:00Z,1,1,1,0,10\n", 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bars, err := parseBarsCSV(strings.NewReader(c.input))
			if c.valid != (err == nil) {
				t.Fatalf("err = %v", err)
			}
			if len(bars) != c.rows || (c.rows == 2 && !bars[0].Time.Before(bars[1].Time)) {
				t.Fatalf("bars = %+v", bars)
			}
		})
	}
}

func TestParseBarsFileName(t *testing.T) {
	cases := []struct {
		name      string
		file      string
		symbol    string
		timeframe Timeframe
		valid     bool
	}{
		{"reads symbol and timeframe", "AAPL_1Day.csv", "AAPL", Day, true},
		{"keeps a dotted symbol", "BRK.B_1Hour.csv", "BRK.B", Hour, true},
		{"rejects an unknown timeframe", "AAPL_1Week.csv", "", "", false},
		{"rejects a name without a timeframe", "AAPL.csv", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			symbol, timeframe, err := parseBarsFileName(c.file)
			if c.valid != (err == nil) || symbol != c.symbol || timeframe != c.timeframe {
				t.Fatalf("got %q %q %v", symbol, timeframe, err)
			}
		})
	}
}

func TestOrderHistory(t *testing.T) {
	data := testData(true)
	book, _, _ := submit(data, openingLedger(data), order(Buy, 1, Market, 0, "filled"))
	book, _, _ = submit(data, book, order(Buy, 1, Limit, 50, "queued"))
	cases := []struct {
		name      string
		request   OrdersRequest
		ids       []string
		truncated bool
	}{
		{"lists the newest order first", OrdersRequest{}, []string{"queued", "filled"}, false},
		{"filters by symbol", OrdersRequest{Symbol: "MSFT"}, nil, false},
		{"drops orders submitted before since", OrdersRequest{Since: day3}, nil, false},
		{"keeps orders submitted at since", OrdersRequest{Since: day2}, []string{"queued", "filled"}, false},
		{"stops at the limit and reports truncation", OrdersRequest{Limit: 1}, []string{"queued"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			history := selectOrders(book.orders, c.request)
			var ids []string
			for _, record := range history.Records {
				ids = append(ids, record.ClientOrderID)
			}
			if strings.Join(ids, ",") != strings.Join(c.ids, ",") || history.Truncated != c.truncated {
				t.Fatalf("ids = %v, truncated = %v", ids, history.Truncated)
			}
		})
	}
}

func TestOrderHistoryStampsTheFixtureClock(t *testing.T) {
	data := testData(true)
	book, _, _ := submit(data, openingLedger(data), order(Buy, 1, Market, 0, "filled"))
	book, _, _ = submit(data, book, order(Buy, 1, Limit, 50, "queued"))
	history := selectOrders(book.orders, OrdersRequest{})
	queued, filled := history.Records[0], history.Records[1]
	if filled.FilledAt == nil || !filled.FilledAt.Equal(day2) || !filled.SubmittedAt.Equal(day2) {
		t.Fatalf("filled = %+v", filled)
	}
	if queued.FilledAt != nil || !queued.SubmittedAt.Equal(day2) {
		t.Fatalf("queued = %+v", queued)
	}
}

func TestFixtureAssetsListsItsSymbolsInOrder(t *testing.T) {
	data := FixtureData{Bars: map[string]map[Timeframe][]Bar{"BOLT": {}, "ACME": {}}}
	assets := fixtureAssets(data)
	if len(assets) != 2 || assets[0] != (Asset{Symbol: "ACME", Name: "ACME", Exchange: FixtureExchange}) || assets[1].Symbol != "BOLT" {
		t.Fatalf("assets = %+v", assets)
	}
}

package market

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"
)

const FixtureExchange = "FIXTURE"

var (
	ErrUnknownSymbol     = errors.New("unknown symbol")
	ErrNoData            = errors.New("no data for this timeframe")
	ErrInvalidOrder      = errors.New("invalid order")
	ErrInsufficientFunds = errors.New("insufficient buying power")
	ErrDuplicateOrder    = errors.New("client_order_id was already used")
	ErrUnknownOrder      = errors.New("unknown order id")
	ErrNotCancellable    = errors.New("order is not open")
)

type FixtureData struct {
	Clock Clock
	Cash  float64
	Bars  map[string]map[Timeframe][]Bar
}

type ledger struct {
	cash      float64
	positions map[string]Position
	orders    []OrderRecord
}

type Fixture struct {
	mutex  sync.Mutex
	data   FixtureData
	ledger ledger
}

func NewFixture(data FixtureData) *Fixture {
	return &Fixture{data: data, ledger: openingLedger(data)}
}

func openingLedger(data FixtureData) ledger {
	return ledger{cash: data.Cash, positions: map[string]Position{}}
}

func (f *Fixture) Reset() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.ledger = openingLedger(f.data)
}

func (f *Fixture) Assets(_ context.Context) ([]Asset, error) {
	return fixtureAssets(f.data), nil
}

func fixtureAssets(data FixtureData) []Asset {
	assets := make([]Asset, 0, len(data.Bars))
	for _, symbol := range slices.Sorted(maps.Keys(data.Bars)) {
		assets = append(assets, Asset{Symbol: symbol, Name: symbol, Exchange: FixtureExchange})
	}
	return assets
}

func (f *Fixture) Clock(_ context.Context) (Clock, error) {
	return f.data.Clock, nil
}

func (f *Fixture) Bars(_ context.Context, request BarsRequest) (Bars, error) {
	return selectBars(f.data, request)
}

func (f *Fixture) Quote(_ context.Context, symbol string) (Quote, error) {
	return latestQuote(f.data, symbol)
}

func (f *Fixture) Account(_ context.Context) (Account, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return accountOf(f.data, f.ledger), nil
}

func (f *Fixture) PlaceOrder(_ context.Context, request OrderRequest) (Order, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	next, order, err := submit(f.data, f.ledger, request)
	if err != nil {
		return Order{}, err
	}
	f.ledger = next
	return order, nil
}

func (f *Fixture) CancelOrder(_ context.Context, id string) (Order, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	next, order, err := cancel(f.ledger, id)
	if err != nil {
		return Order{}, err
	}
	f.ledger = next
	return order, nil
}

func (f *Fixture) Orders(_ context.Context, request OrdersRequest) (OrderHistory, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return selectOrders(f.ledger.orders, request), nil
}

func selectOrders(records []OrderRecord, request OrdersRequest) OrderHistory {
	var selected []OrderRecord
	for index := len(records) - 1; index >= 0; index-- {
		record := records[index]
		if (request.Symbol != "" && record.Symbol != request.Symbol) || record.SubmittedAt.Before(request.Since) {
			continue
		}
		if request.Limit > 0 && len(selected) == request.Limit {
			return OrderHistory{Records: selected, Truncated: true}
		}
		selected = append(selected, record)
	}
	return OrderHistory{Records: selected}
}

func selectBars(data FixtureData, request BarsRequest) (Bars, error) {
	byTimeframe, ok := data.Bars[request.Symbol]
	if !ok {
		return Bars{}, fmt.Errorf("%w: %s", ErrUnknownSymbol, request.Symbol)
	}
	bars, ok := byTimeframe[request.Timeframe]
	if !ok {
		return Bars{}, fmt.Errorf("%w: %s has %v", ErrNoData, request.Symbol, slices.Sorted(maps.Keys(byTimeframe)))
	}
	var selected []Bar
	for _, bar := range bars {
		if bar.Time.Before(request.Start) || bar.Time.After(request.End) || bar.Time.After(data.Clock.Now) {
			continue
		}
		if request.MaxRows > 0 && len(selected) == request.MaxRows {
			return Bars{Bars: selected, Truncated: true}, nil
		}
		selected = append(selected, bar)
	}
	return Bars{Bars: selected}, nil
}

func latestQuote(data FixtureData, symbol string) (Quote, error) {
	byTimeframe, ok := data.Bars[symbol]
	if !ok {
		return Quote{}, fmt.Errorf("%w: %s", ErrUnknownSymbol, symbol)
	}
	var latest Bar
	for _, bars := range byTimeframe {
		for _, bar := range bars {
			if !bar.Time.After(data.Clock.Now) && bar.Time.After(latest.Time) {
				latest = bar
			}
		}
	}
	if latest.Time.IsZero() {
		return Quote{}, fmt.Errorf("%w: %s has no bar before %s", ErrNoData, symbol, data.Clock.Now.Format(time.RFC3339))
	}
	return Quote{Symbol: symbol, Time: latest.Time, Bid: latest.Close, Ask: latest.Close}, nil
}

func accountOf(data FixtureData, book ledger) Account {
	equity := book.cash
	positions := make([]Position, 0, len(book.positions))
	for _, symbol := range slices.Sorted(maps.Keys(book.positions)) {
		position := book.positions[symbol]
		if quote, err := latestQuote(data, symbol); err == nil {
			position.MarketValue = float64(position.Qty) * quote.Bid
		}
		equity += position.MarketValue
		positions = append(positions, position)
	}
	open := []Order{}
	for _, record := range book.orders {
		if record.Status == Accepted {
			open = append(open, record.Order)
		}
	}
	return Account{Cash: book.cash, Equity: equity, BuyingPower: book.cash, Positions: positions, OpenOrders: open, Clock: data.Clock}
}

func submit(data FixtureData, book ledger, request OrderRequest) (ledger, Order, error) {
	if err := validateOrder(request); err != nil {
		return book, Order{}, err
	}
	if slices.ContainsFunc(book.orders, func(record OrderRecord) bool { return record.ClientOrderID == request.ClientOrderID }) {
		return book, Order{}, fmt.Errorf("%w: %s", ErrDuplicateOrder, request.ClientOrderID)
	}
	quote, err := latestQuote(data, request.Symbol)
	if err != nil {
		return book, Order{}, err
	}
	order := Order{
		ID: fmt.Sprintf("fixture-%d", len(book.orders)+1), ClientOrderID: request.ClientOrderID, Symbol: request.Symbol,
		Side: request.Side, Qty: request.Qty, Type: request.Type, LimitPrice: request.LimitPrice, TimeInForce: request.TimeInForce,
		Status: Accepted,
	}
	price := quote.Ask
	if request.Side == Sell {
		price = quote.Bid
	}
	now := data.Clock.Now
	if !data.Clock.IsOpen || !marketable(request, price) {
		return withOrder(book, OrderRecord{Order: order, SubmittedAt: now}), order, nil
	}
	if request.Side == Buy && float64(request.Qty)*price > book.cash {
		return book, Order{}, fmt.Errorf("%w: %d × %.2f > cash %.2f", ErrInsufficientFunds, request.Qty, price, book.cash)
	}
	order.Status, order.FilledQty, order.FilledAvgPrice = Filled, request.Qty, price
	return fill(withOrder(book, OrderRecord{Order: order, SubmittedAt: now, FilledAt: &now}), order), order, nil
}

func validateOrder(request OrderRequest) error {
	switch {
	case request.Qty <= 0:
		return fmt.Errorf("%w: qty must be positive", ErrInvalidOrder)
	case request.Side != Buy && request.Side != Sell:
		return fmt.Errorf("%w: side %q", ErrInvalidOrder, request.Side)
	case request.Type != Market && request.Type != Limit:
		return fmt.Errorf("%w: type %q", ErrInvalidOrder, request.Type)
	case request.Type == Limit && request.LimitPrice <= 0:
		return fmt.Errorf("%w: limit orders need a positive limit_price", ErrInvalidOrder)
	case request.TimeInForce != DayOrder && request.TimeInForce != GoodTilCancelled:
		return fmt.Errorf("%w: time_in_force %q", ErrInvalidOrder, request.TimeInForce)
	}
	return nil
}

func marketable(request OrderRequest, price float64) bool {
	switch {
	case request.Type == Market:
		return true
	case request.Side == Buy:
		return request.LimitPrice >= price
	default:
		return request.LimitPrice <= price
	}
}

func withOrder(book ledger, record OrderRecord) ledger {
	book.orders = append(slices.Clone(book.orders), record)
	return book
}

func fill(book ledger, order Order) ledger {
	signed := order.FilledQty
	if order.Side == Sell {
		signed = -signed
	}
	book.cash -= float64(signed) * order.FilledAvgPrice
	book.positions = maps.Clone(book.positions)
	position := book.positions[order.Symbol]
	position.Symbol = order.Symbol
	position.AvgEntryPrice = entryPrice(position, signed, order.FilledAvgPrice)
	position.Qty += signed
	if position.Qty == 0 {
		delete(book.positions, order.Symbol)
		return book
	}
	book.positions[order.Symbol] = position
	return book
}

func entryPrice(position Position, signed int64, price float64) float64 {
	held := position.Qty
	remaining := held + signed
	switch {
	case held == 0:
		return price
	case (held > 0) == (signed > 0):
		return (float64(held)*position.AvgEntryPrice + float64(signed)*price) / float64(remaining)
	case remaining != 0 && (remaining > 0) != (held > 0):
		return price
	default:
		return position.AvgEntryPrice
	}
}

func cancel(book ledger, id string) (ledger, Order, error) {
	index := slices.IndexFunc(book.orders, func(record OrderRecord) bool { return record.ID == id })
	if index < 0 {
		return book, Order{}, fmt.Errorf("%w: %s", ErrUnknownOrder, id)
	}
	if book.orders[index].Status != Accepted {
		return book, Order{}, fmt.Errorf("%w: %s is %s", ErrNotCancellable, id, book.orders[index].Status)
	}
	book.orders = slices.Clone(book.orders)
	book.orders[index].Status = Cancelled
	return book, book.orders[index].Order, nil
}

func sortBars(bars []Bar) {
	sort.Slice(bars, func(i, j int) bool { return bars[i].Time.Before(bars[j].Time) })
}

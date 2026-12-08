package markettest

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"dari/harness/market"
)

var (
	ErrNoData            = errors.New("no data for this timeframe")
	ErrInsufficientFunds = errors.New("insufficient buying power")
	ErrUnknownOrder      = errors.New("unknown order id")
	ErrNotCancellable    = errors.New("order is not open")
)

type Broker struct {
	MarketClock market.Clock
	Cash        float64
	History     map[string]map[market.Timeframe][]market.Bar
	mutex       sync.Mutex
	orders      []market.OrderRecord
	positions   map[string]market.Position
	spent       float64
}

const Name = "test"

func (b *Broker) Name() string {
	return Name
}

func (b *Broker) Assets(_ context.Context) ([]market.Asset, error) {
	assets := make([]market.Asset, 0, len(b.History))
	for _, symbol := range slices.Sorted(maps.Keys(b.History)) {
		assets = append(assets, market.Asset{Symbol: symbol, Name: symbol, Exchange: "TEST"})
	}
	return assets, nil
}

func (b *Broker) Clock(_ context.Context) (market.Clock, error) {
	return b.MarketClock, nil
}

func (b *Broker) Bars(_ context.Context, request market.BarsRequest) (market.Bars, error) {
	byTimeframe, ok := b.History[request.Symbol]
	if !ok {
		return market.Bars{}, fmt.Errorf("%w: %s", market.ErrUnknownSymbol, request.Symbol)
	}
	bars, ok := byTimeframe[request.Timeframe]
	if !ok {
		return market.Bars{}, fmt.Errorf("%w: %s %s", ErrNoData, request.Symbol, request.Timeframe)
	}
	var selected []market.Bar
	for _, bar := range bars {
		if bar.Time.Before(request.Start) || bar.Time.After(request.End) || bar.Time.After(b.MarketClock.Now) {
			continue
		}
		if request.MaxRows > 0 && len(selected) == request.MaxRows {
			return market.Bars{Bars: selected, Truncated: true}, nil
		}
		selected = append(selected, bar)
	}
	return market.Bars{Bars: selected}, nil
}

func (b *Broker) Quote(_ context.Context, symbol string) (market.Quote, error) {
	return b.lastClose(symbol)
}

func (b *Broker) lastClose(symbol string) (market.Quote, error) {
	for _, bar := range slices.Backward(b.History[symbol][market.Day]) {
		if !bar.Time.After(b.MarketClock.Now) {
			return market.Quote{Symbol: symbol, Time: bar.Time, Bid: bar.Close, Ask: bar.Close}, nil
		}
	}
	return market.Quote{}, fmt.Errorf("%w: %s", market.ErrUnknownSymbol, symbol)
}

func (b *Broker) Account(_ context.Context) (market.Account, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	open := []market.Order{}
	for _, record := range b.orders {
		if record.Status == market.Accepted {
			open = append(open, record.Order)
		}
	}
	positions := slices.Collect(maps.Values(b.positions))
	slices.SortFunc(positions, func(left, right market.Position) int { return strings.Compare(left.Symbol, right.Symbol) })
	equity := b.Cash - b.spent
	for index, position := range positions {
		if quote, err := b.lastClose(position.Symbol); err == nil {
			positions[index].MarketValue = float64(position.Qty) * quote.Bid
		}
		equity += positions[index].MarketValue
	}
	if positions == nil {
		positions = []market.Position{}
	}
	cash := b.Cash - b.spent
	return market.Account{Cash: cash, Equity: equity, BuyingPower: cash, Positions: positions, OpenOrders: open, Clock: b.MarketClock}, nil
}

func (b *Broker) PlaceOrder(_ context.Context, request market.OrderRequest) (market.Order, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	quote, err := b.lastClose(request.Symbol)
	if err != nil {
		return market.Order{}, err
	}
	order := market.Order{
		ID: fmt.Sprintf("order-%d", len(b.orders)+1), ClientOrderID: request.ClientOrderID, Symbol: request.Symbol, Side: request.Side,
		Qty: request.Qty, Type: request.Type, LimitPrice: request.LimitPrice, TimeInForce: request.TimeInForce, Status: market.Accepted,
	}
	now := b.MarketClock.Now
	if !b.MarketClock.IsOpen || !marketable(request, quote.Bid) {
		b.orders = append(b.orders, market.OrderRecord{Order: order, SubmittedAt: now})
		return order, nil
	}
	if request.Side == market.Buy && float64(request.Qty)*quote.Ask > b.Cash-b.spent {
		return market.Order{}, fmt.Errorf("%w: %d × %.2f", ErrInsufficientFunds, request.Qty, quote.Ask)
	}
	order.Status, order.FilledQty, order.FilledAvgPrice = market.Filled, request.Qty, quote.Bid
	b.orders = append(b.orders, market.OrderRecord{Order: order, SubmittedAt: now, FilledAt: &now})
	b.fill(order)
	return order, nil
}

func marketable(request market.OrderRequest, price float64) bool {
	switch {
	case request.Type == market.Market:
		return true
	case request.Side == market.Buy:
		return request.LimitPrice >= price
	default:
		return request.LimitPrice <= price
	}
}

func (b *Broker) fill(order market.Order) {
	signed := order.FilledQty
	if order.Side == market.Sell {
		signed = -signed
	}
	b.spent += float64(signed) * order.FilledAvgPrice
	if b.positions == nil {
		b.positions = map[string]market.Position{}
	}
	position := b.positions[order.Symbol]
	if position.Qty == 0 {
		position = market.Position{Symbol: order.Symbol, AvgEntryPrice: order.FilledAvgPrice}
	}
	position.Qty += signed
	if position.Qty == 0 {
		delete(b.positions, order.Symbol)
		return
	}
	b.positions[order.Symbol] = position
}

func (b *Broker) CancelOrder(_ context.Context, id string) (market.Order, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	index := slices.IndexFunc(b.orders, func(record market.OrderRecord) bool { return record.ID == id })
	if index < 0 {
		return market.Order{}, fmt.Errorf("%w: %s", ErrUnknownOrder, id)
	}
	if b.orders[index].Status != market.Accepted {
		return market.Order{}, fmt.Errorf("%w: %s is %s", ErrNotCancellable, id, b.orders[index].Status)
	}
	b.orders[index].Status = market.Cancelled
	return b.orders[index].Order, nil
}

func (b *Broker) Orders(_ context.Context, request market.OrdersRequest) (market.OrderHistory, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	var selected []market.OrderRecord
	for _, record := range slices.Backward(b.orders) {
		if (request.Symbol != "" && record.Symbol != request.Symbol) || record.SubmittedAt.Before(request.Since) {
			continue
		}
		if request.Limit > 0 && len(selected) == request.Limit {
			return market.OrderHistory{Records: selected, Truncated: true}, nil
		}
		selected = append(selected, record)
	}
	return market.OrderHistory{Records: selected}, nil
}

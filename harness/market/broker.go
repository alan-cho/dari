package market

import (
	"context"
	"errors"
	"time"
)

type Timeframe string

const (
	Minute         Timeframe = "1Min"
	FiveMinutes    Timeframe = "5Min"
	FifteenMinutes Timeframe = "15Min"
	Hour           Timeframe = "1Hour"
	Day            Timeframe = "1Day"
)

var Timeframes = []Timeframe{Minute, FiveMinutes, FifteenMinutes, Hour, Day}

type Side string

const (
	Buy  Side = "buy"
	Sell Side = "sell"
)

type OrderType string

const (
	Market OrderType = "market"
	Limit  OrderType = "limit"
)

type TimeInForce string

const (
	DayOrder         TimeInForce = "day"
	GoodTilCancelled TimeInForce = "gtc"
)

type OrderStatus string

const (
	Accepted  OrderStatus = "accepted"
	Filled    OrderStatus = "filled"
	Cancelled OrderStatus = "canceled"
)

type Bar struct {
	Time   time.Time `json:"time"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume float64   `json:"volume"`
}

type BarsRequest struct {
	Symbol    string
	Timeframe Timeframe
	Start     time.Time
	End       time.Time
	MaxRows   int
}

type Bars struct {
	Bars      []Bar
	Truncated bool
}

type Quote struct {
	Symbol string    `json:"symbol"`
	Time   time.Time `json:"time"`
	Bid    float64   `json:"bid"`
	Ask    float64   `json:"ask"`
}

type Clock struct {
	Now       time.Time `json:"now"`
	IsOpen    bool      `json:"is_open"`
	NextOpen  time.Time `json:"next_open"`
	NextClose time.Time `json:"next_close"`
}

type Position struct {
	Symbol        string  `json:"symbol"`
	Qty           int64   `json:"qty"`
	AvgEntryPrice float64 `json:"avg_entry_price"`
	MarketValue   float64 `json:"market_value"`
}

type OrderRequest struct {
	ClientOrderID string      `json:"client_order_id"`
	Symbol        string      `json:"symbol"`
	Side          Side        `json:"side"`
	Qty           int64       `json:"qty"`
	Type          OrderType   `json:"type"`
	LimitPrice    float64     `json:"limit_price,omitempty"`
	TimeInForce   TimeInForce `json:"time_in_force"`
}

type Order struct {
	ID             string      `json:"id"`
	ClientOrderID  string      `json:"client_order_id"`
	Symbol         string      `json:"symbol"`
	Side           Side        `json:"side"`
	Qty            int64       `json:"qty"`
	Type           OrderType   `json:"type"`
	LimitPrice     float64     `json:"limit_price,omitempty"`
	TimeInForce    TimeInForce `json:"time_in_force"`
	Status         OrderStatus `json:"status"`
	FilledQty      int64       `json:"filled_qty"`
	FilledAvgPrice float64     `json:"filled_avg_price,omitempty"`
}

type OrdersRequest struct {
	Symbol string
	Since  time.Time
	Limit  int
}

type OrderRecord struct {
	Order
	SubmittedAt time.Time  `json:"submitted_at"`
	FilledAt    *time.Time `json:"filled_at,omitempty"`
}

type OrderHistory struct {
	Records   []OrderRecord
	Truncated bool
}

type Account struct {
	Cash        float64    `json:"cash"`
	Equity      float64    `json:"equity"`
	BuyingPower float64    `json:"buying_power"`
	Positions   []Position `json:"positions"`
	OpenOrders  []Order    `json:"open_orders"`
	Clock       Clock      `json:"clock"`
}

var ErrUnknownSymbol = errors.New("unknown symbol")

type Asset struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
}

type Broker interface {
	Name() string
	Assets(ctx context.Context) ([]Asset, error)
	Clock(ctx context.Context) (Clock, error)
	Bars(ctx context.Context, request BarsRequest) (Bars, error)
	Quote(ctx context.Context, symbol string) (Quote, error)
	Account(ctx context.Context) (Account, error)
	PlaceOrder(ctx context.Context, request OrderRequest) (Order, error)
	CancelOrder(ctx context.Context, id string) (Order, error)
	Orders(ctx context.Context, request OrdersRequest) (OrderHistory, error)
}

type LiveTail interface {
	Seam(now time.Time) (time.Time, bool)
	IEXMinutes(ctx context.Context, symbol string, start time.Time, end time.Time) ([]Bar, error)
}

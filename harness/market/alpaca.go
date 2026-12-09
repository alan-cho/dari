package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	alpacaTradingURL   = "https://paper-api.alpaca.markets"
	alpacaDataURL      = "https://data.alpaca.markets"
	alpacaTimeout      = 30 * time.Second
	otcExchange        = "OTC"
	alpacaMaxPageRows  = 10000
	sipDelay           = 16 * time.Minute
	alpacaKeyHeader    = "APCA-API-KEY-ID"
	alpacaSecretHeader = "APCA-API-SECRET-KEY"
)

var errAlpacaKeys = errors.New("set both ALPACA_API_KEY_ID and ALPACA_API_SECRET_KEY, or neither")

type Alpaca struct {
	http       *http.Client
	tradingURL string
	dataURL    string
	keyID      string
	secret     string
	feed       Feed
}

func NewAlpaca(keyID string, secret string, feed Feed) *Alpaca {
	return &Alpaca{http: &http.Client{Timeout: alpacaTimeout}, tradingURL: alpacaTradingURL, dataURL: alpacaDataURL, keyID: keyID, secret: secret, feed: feed}
}

type alpacaError struct {
	Message string `json:"message"`
}

type alpacaBar struct {
	T string  `json:"t"`
	O float64 `json:"o"`
	H float64 `json:"h"`
	L float64 `json:"l"`
	C float64 `json:"c"`
	V float64 `json:"v"`
}

type alpacaBarsPage struct {
	Bars          map[string][]alpacaBar `json:"bars"`
	NextPageToken *string                `json:"next_page_token"`
}

type alpacaQuote struct {
	T  string  `json:"t"`
	Ap float64 `json:"ap"`
	Bp float64 `json:"bp"`
}

type alpacaQuotes struct {
	Quotes map[string]alpacaQuote `json:"quotes"`
}

type alpacaClock struct {
	Timestamp time.Time `json:"timestamp"`
	IsOpen    bool      `json:"is_open"`
	NextOpen  time.Time `json:"next_open"`
	NextClose time.Time `json:"next_close"`
}

type alpacaAccount struct {
	Cash        string `json:"cash"`
	Equity      string `json:"equity"`
	BuyingPower string `json:"buying_power"`
}

type alpacaPosition struct {
	Symbol        string `json:"symbol"`
	Qty           string `json:"qty"`
	AvgEntryPrice string `json:"avg_entry_price"`
	MarketValue   string `json:"market_value"`
}

type alpacaOrder struct {
	ID             string  `json:"id"`
	ClientOrderID  string  `json:"client_order_id"`
	Symbol         string  `json:"symbol"`
	Side           string  `json:"side"`
	Qty            *string `json:"qty"`
	Type           string  `json:"type"`
	LimitPrice     *string `json:"limit_price"`
	TimeInForce    string  `json:"time_in_force"`
	Status         string  `json:"status"`
	FilledQty      string  `json:"filled_qty"`
	FilledAvgPrice *string `json:"filled_avg_price"`
	SubmittedAt    *string `json:"submitted_at"`
	FilledAt       *string `json:"filled_at"`
}

type alpacaOrderRequest struct {
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	Qty           string `json:"qty"`
	Type          string `json:"type"`
	LimitPrice    string `json:"limit_price,omitempty"`
	TimeInForce   string `json:"time_in_force"`
	ClientOrderID string `json:"client_order_id"`
}

type alpacaAsset struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
	Tradable bool   `json:"tradable"`
}

func (a *Alpaca) Name() string {
	return AlpacaBroker
}

func (a *Alpaca) Assets(ctx context.Context) ([]Asset, error) {
	query := url.Values{"status": {"active"}, "asset_class": {"us_equity"}}
	var raw []alpacaAsset
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/assets?"+query.Encode(), nil, &raw); err != nil {
		return nil, err
	}
	return listedAssets(raw), nil
}

func listedAssets(raw []alpacaAsset) []Asset {
	assets := make([]Asset, 0, len(raw))
	for _, asset := range raw {
		if asset.Tradable && asset.Exchange != otcExchange && ValidSymbol(asset.Symbol) {
			assets = append(assets, Asset{Symbol: asset.Symbol, Name: asset.Name, Exchange: asset.Exchange})
		}
	}
	slices.SortFunc(assets, func(left, right Asset) int { return strings.Compare(left.Symbol, right.Symbol) })
	return assets
}

func (a *Alpaca) Clock(ctx context.Context) (Clock, error) {
	var clock alpacaClock
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/clock", nil, &clock); err != nil {
		return Clock{}, err
	}
	return Clock{Now: clock.Timestamp, IsOpen: clock.IsOpen, NextOpen: clock.NextOpen, NextClose: clock.NextClose}, nil
}

func (a *Alpaca) Bars(ctx context.Context, request BarsRequest) (Bars, error) {
	end := a.feed.historyEnd(request.End, time.Now())
	if end.Before(request.Start) {
		return Bars{}, fmt.Errorf("the free data plan only serves bars older than %s", sipDelay)
	}
	return a.fetchBars(ctx, request, end, SIPFeed)
}

func (a *Alpaca) Seam(now time.Time) (time.Time, bool) {
	return a.feed.Seam(now)
}

func (a *Alpaca) IEXMinutes(ctx context.Context, symbol string, start time.Time, end time.Time) ([]Bar, error) {
	bars, err := a.fetchBars(ctx, BarsRequest{Symbol: symbol, Timeframe: Minute, Start: start}, end, IEXFeed)
	return bars.Bars, err
}

func (a *Alpaca) fetchBars(ctx context.Context, request BarsRequest, end time.Time, feed Feed) (Bars, error) {
	var bars []Bar
	token := ""
	for {
		var page alpacaBarsPage
		query := barsQuery(request, end, feed, token, request.MaxRows-len(bars))
		if err := a.call(ctx, http.MethodGet, a.dataURL+"/v2/stocks/bars?"+query.Encode(), nil, &page); err != nil {
			return Bars{}, err
		}
		converted, err := convertBars(page.Bars[request.Symbol])
		if err != nil {
			return Bars{}, err
		}
		bars = append(bars, converted...)
		more := page.NextPageToken != nil && *page.NextPageToken != ""
		if !more {
			return Bars{Bars: bars}, nil
		}
		if request.MaxRows > 0 && len(bars) >= request.MaxRows {
			return Bars{Bars: bars[:request.MaxRows], Truncated: true}, nil
		}
		token = *page.NextPageToken
	}
}

func sipEnd(end time.Time, now time.Time) time.Time {
	if latest := now.Add(-sipDelay); end.After(latest) {
		return latest
	}
	return end
}

func barsQuery(request BarsRequest, end time.Time, feed Feed, token string, remaining int) url.Values {
	limit := alpacaMaxPageRows
	if request.MaxRows > 0 && remaining < limit {
		limit = remaining
	}
	query := url.Values{
		"symbols":    {request.Symbol},
		"timeframe":  {string(request.Timeframe)},
		"start":      {request.Start.UTC().Format(time.RFC3339)},
		"end":        {end.UTC().Format(time.RFC3339)},
		"limit":      {strconv.Itoa(limit)},
		"adjustment": {"all"},
		"feed":       {string(feed)},
		"sort":       {"asc"},
	}
	if token != "" {
		query.Set("page_token", token)
	}
	return query
}

func convertBars(raw []alpacaBar) ([]Bar, error) {
	bars := make([]Bar, 0, len(raw))
	for _, bar := range raw {
		moment, err := time.Parse(time.RFC3339, bar.T)
		if err != nil {
			return nil, fmt.Errorf("alpaca bar time %q: %w", bar.T, err)
		}
		bars = append(bars, Bar{Time: moment, Open: bar.O, High: bar.H, Low: bar.L, Close: bar.C, Volume: bar.V})
	}
	return bars, nil
}

func (a *Alpaca) Quote(ctx context.Context, symbol string) (Quote, error) {
	var quotes alpacaQuotes
	query := url.Values{"symbols": {symbol}, "feed": {a.feed.quoteFeed()}}
	if err := a.call(ctx, http.MethodGet, a.dataURL+"/v2/stocks/quotes/latest?"+query.Encode(), nil, &quotes); err != nil {
		return Quote{}, err
	}
	quote, ok := quotes.Quotes[symbol]
	if !ok {
		return Quote{}, fmt.Errorf("%w: %s", ErrUnknownSymbol, symbol)
	}
	moment, err := time.Parse(time.RFC3339, quote.T)
	if err != nil {
		return Quote{}, fmt.Errorf("alpaca quote time %q: %w", quote.T, err)
	}
	return Quote{Symbol: symbol, Time: moment, Bid: quote.Bp, Ask: quote.Ap}, nil
}

func (a *Alpaca) Account(ctx context.Context) (Account, error) {
	var account alpacaAccount
	var positions []alpacaPosition
	var orders []alpacaOrder
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/account", nil, &account); err != nil {
		return Account{}, err
	}
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/positions", nil, &positions); err != nil {
		return Account{}, err
	}
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/orders?status=open", nil, &orders); err != nil {
		return Account{}, err
	}
	clock, err := a.Clock(ctx)
	if err != nil {
		return Account{}, err
	}
	return convertAccount(account, positions, orders, clock)
}

func convertAccount(account alpacaAccount, positions []alpacaPosition, orders []alpacaOrder, clock Clock) (Account, error) {
	converted := Account{Positions: []Position{}, OpenOrders: []Order{}, Clock: clock}
	var err error
	if converted.Cash, err = parseDecimal("cash", account.Cash); err != nil {
		return Account{}, err
	}
	if converted.Equity, err = parseDecimal("equity", account.Equity); err != nil {
		return Account{}, err
	}
	if converted.BuyingPower, err = parseDecimal("buying_power", account.BuyingPower); err != nil {
		return Account{}, err
	}
	for _, position := range positions {
		parsed, err := convertPosition(position)
		if err != nil {
			return Account{}, err
		}
		converted.Positions = append(converted.Positions, parsed)
	}
	for _, order := range orders {
		parsed, err := convertOrder(order)
		if err != nil {
			return Account{}, err
		}
		converted.OpenOrders = append(converted.OpenOrders, parsed)
	}
	return converted, nil
}

func convertPosition(position alpacaPosition) (Position, error) {
	qty, err := parseShares("qty", &position.Qty)
	if err != nil {
		return Position{}, err
	}
	entry, err := parseDecimal("avg_entry_price", position.AvgEntryPrice)
	if err != nil {
		return Position{}, err
	}
	value, err := parseDecimal("market_value", position.MarketValue)
	if err != nil {
		return Position{}, err
	}
	return Position{Symbol: position.Symbol, Qty: qty, AvgEntryPrice: entry, MarketValue: value}, nil
}

func convertOrder(order alpacaOrder) (Order, error) {
	qty, err := parseShares("qty", order.Qty)
	if err != nil {
		return Order{}, err
	}
	filledQty, err := parseShares("filled_qty", &order.FilledQty)
	if err != nil {
		return Order{}, err
	}
	limitPrice, err := parseOptionalDecimal("limit_price", order.LimitPrice)
	if err != nil {
		return Order{}, err
	}
	filledPrice, err := parseOptionalDecimal("filled_avg_price", order.FilledAvgPrice)
	if err != nil {
		return Order{}, err
	}
	return Order{
		ID: order.ID, ClientOrderID: order.ClientOrderID, Symbol: order.Symbol, Side: Side(order.Side), Qty: qty,
		Type: OrderType(order.Type), LimitPrice: limitPrice, TimeInForce: TimeInForce(order.TimeInForce),
		Status: OrderStatus(order.Status), FilledQty: filledQty, FilledAvgPrice: filledPrice,
	}, nil
}

func parseDecimal(field string, raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("alpaca %s %q is not a number", field, raw)
	}
	return value, nil
}

func parseOptionalDecimal(field string, raw *string) (float64, error) {
	if raw == nil || *raw == "" {
		return 0, nil
	}
	return parseDecimal(field, *raw)
}

func parseShares(field string, raw *string) (int64, error) {
	value, err := parseOptionalDecimal(field, raw)
	if err != nil {
		return 0, err
	}
	if value != math.Trunc(value) {
		return 0, fmt.Errorf("alpaca %s %v is fractional; only whole shares are supported", field, value)
	}
	return int64(value), nil
}

func (a *Alpaca) PlaceOrder(ctx context.Context, request OrderRequest) (Order, error) {
	var order alpacaOrder
	if err := a.call(ctx, http.MethodPost, a.tradingURL+"/v2/orders", orderBody(request), &order); err != nil {
		return Order{}, err
	}
	return convertOrder(order)
}

func orderBody(request OrderRequest) alpacaOrderRequest {
	body := alpacaOrderRequest{
		Symbol: request.Symbol, Side: string(request.Side), Qty: strconv.FormatInt(request.Qty, 10), Type: string(request.Type),
		TimeInForce: string(request.TimeInForce), ClientOrderID: request.ClientOrderID,
	}
	if request.Type == Limit {
		body.LimitPrice = strconv.FormatFloat(request.LimitPrice, 'f', -1, 64)
	}
	return body
}

func (a *Alpaca) CancelOrder(ctx context.Context, id string) (Order, error) {
	path := a.tradingURL + "/v2/orders/" + url.PathEscape(id)
	if err := a.call(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return Order{}, err
	}
	var order alpacaOrder
	if err := a.call(ctx, http.MethodGet, path, nil, &order); err != nil {
		return Order{}, err
	}
	return convertOrder(order)
}

func (a *Alpaca) Orders(ctx context.Context, request OrdersRequest) (OrderHistory, error) {
	var orders []alpacaOrder
	if err := a.call(ctx, http.MethodGet, a.tradingURL+"/v2/orders?"+ordersQuery(request).Encode(), nil, &orders); err != nil {
		return OrderHistory{}, err
	}
	records := make([]OrderRecord, 0, len(orders))
	for _, order := range orders {
		record, err := convertOrderRecord(order)
		if err != nil {
			return OrderHistory{}, err
		}
		records = append(records, record)
	}
	return OrderHistory{Records: records, Truncated: request.Limit > 0 && len(records) >= request.Limit}, nil
}

func ordersQuery(request OrdersRequest) url.Values {
	query := url.Values{"status": {"all"}, "direction": {"desc"}}
	if request.Limit > 0 {
		query.Set("limit", strconv.Itoa(request.Limit))
	}
	if request.Symbol != "" {
		query.Set("symbols", request.Symbol)
	}
	if !request.Since.IsZero() {
		query.Set("after", request.Since.UTC().Format(time.RFC3339))
	}
	return query
}

func convertOrderRecord(order alpacaOrder) (OrderRecord, error) {
	converted, err := convertOrder(order)
	if err != nil {
		return OrderRecord{}, err
	}
	submitted, err := parseOptionalTime("submitted_at", order.SubmittedAt)
	if err != nil {
		return OrderRecord{}, err
	}
	filled, err := parseOptionalTime("filled_at", order.FilledAt)
	if err != nil {
		return OrderRecord{}, err
	}
	record := OrderRecord{Order: converted, FilledAt: filled}
	if submitted != nil {
		record.SubmittedAt = *submitted
	}
	return record, nil
}

func parseOptionalTime(field string, raw *string) (*time.Time, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *raw)
	if err != nil {
		return nil, fmt.Errorf("alpaca %s %q is not a time", field, *raw)
	}
	return &parsed, nil
}

func (a *Alpaca) call(ctx context.Context, method string, target string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = strings.NewReader(string(encoded))
	}
	request, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return err
	}
	request.Header.Set(alpacaKeyHeader, a.keyID)
	request.Header.Set(alpacaSecretHeader, a.secret)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := a.http.Do(request)
	if err != nil {
		return fmt.Errorf("alpaca request failed: %w", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("alpaca response could not be read: %w", err)
	}
	if response.StatusCode >= http.StatusMultipleChoices {
		return responseError(response.StatusCode, payload)
	}
	if out == nil || len(payload) == 0 {
		return nil
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return fmt.Errorf("alpaca response is not the expected JSON: %w", err)
	}
	return nil
}

func responseError(status int, payload []byte) error {
	var parsed alpacaError
	message := strings.TrimSpace(string(payload))
	if json.Unmarshal(payload, &parsed) == nil && parsed.Message != "" {
		message = parsed.Message
	}
	if status == http.StatusTooManyRequests {
		return errors.New("alpaca rate limit reached; wait a minute before calling again")
	}
	return fmt.Errorf("alpaca returned %d: %s", status, message)
}

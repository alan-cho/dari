package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"dari/harness/market"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	placeOrderName  = "place_order"
	cancelOrderName = "cancel_order"
)

type OrderOutcome string

const (
	Submitted         OrderOutcome = "submitted"
	RejectedByHarness OrderOutcome = "rejected_by_harness"
	RejectedByBroker  OrderOutcome = "rejected_by_broker"
	Cancelled         OrderOutcome = "cancelled"
	CancelFailed      OrderOutcome = "cancel_failed"
)

type placeOrderInput struct {
	Symbol      string  `json:"symbol"`
	Side        string  `json:"side"`
	Qty         *number `json:"qty"`
	Type        string  `json:"type"`
	LimitPrice  *number `json:"limit_price"`
	TimeInForce string  `json:"time_in_force"`
}

type cancelOrderInput struct {
	OrderID string `json:"order_id"`
}

type OrderLogEntry struct {
	OrderTags
	Broker           string          `json:"broker,omitempty"`
	MaxOrderNotional float64         `json:"max_order_notional"`
	Time             time.Time       `json:"time"`
	ToolUseID        string          `json:"tool_use_id"`
	Tool             string          `json:"tool"`
	Input            json.RawMessage `json:"input"`
	Outcome          OrderOutcome    `json:"outcome"`
	Order            *market.Order   `json:"order,omitempty"`
	Error            string          `json:"error,omitempty"`
}

func OrderTools() []string {
	return []string{placeOrderName, cancelOrderName}
}

func WithoutOrderTools(enabled []string) []string {
	return slices.DeleteFunc(slices.Clone(enabled), func(name string) bool { return slices.Contains(OrderTools(), name) })
}

func placeOrderDefinition(settings Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name: placeOrderName,
		Description: anthropic.String(fmt.Sprintf(
			"Submit an order for a US stock or ETF to the paper-trading account. Orders worth more than $%.0f are refused. "+
				"Market orders sent while the market is closed are queued until it opens. Returns the order with its id and status.",
			settings.Market.MaxOrderNotional)),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"symbol":        map[string]any{"type": "string", "description": "Ticker, such as AAPL."},
				"side":          map[string]any{"type": "string", "enum": []market.Side{market.Buy, market.Sell}},
				"qty":           map[string]any{"type": "integer", "minimum": 1, "description": "Whole number of shares."},
				"type":          map[string]any{"type": "string", "enum": []market.OrderType{market.Market, market.Limit}, "description": "Default market."},
				"limit_price":   map[string]any{"type": "number", "description": "Required for limit orders."},
				"time_in_force": map[string]any{"type": "string", "enum": []market.TimeInForce{market.DayOrder, market.GoodTilCancelled}, "description": "Default day."},
			},
			Required: []string{"symbol", "side", "qty"},
		},
	}
}

func cancelOrderDefinition(Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name:        cancelOrderName,
		Description: anthropic.String("Cancel an open order by the id that place_order or account returned."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{"order_id": map[string]any{"type": "string"}},
			Required:   []string{"order_id"},
		},
	}
}

func runPlaceOrder(ctx context.Context, settings Settings, call Call) Result {
	entry := newLogEntry(settings.Market, call, placeOrderName)
	order, outcome, err := placeOrder(ctx, settings.Market, call)
	return finishOrderCall(settings.Market.OrderLog, entry, order, outcome, err)
}

func placeOrder(ctx context.Context, settings MarketSettings, call Call) (market.Order, OrderOutcome, error) {
	request, err := parsePlaceOrder(call)
	if err != nil {
		return market.Order{}, RejectedByHarness, err
	}
	reference := request.LimitPrice
	if request.Type == market.Market {
		quote, err := settings.Broker.Quote(ctx, request.Symbol)
		if err != nil {
			return market.Order{}, RejectedByHarness, fmt.Errorf("no quote to check the order size: %w", err)
		}
		reference = quotedPrice(quote, request.Side)
	}
	if err := checkNotional(request.Qty, reference, settings.MaxOrderNotional); err != nil {
		return market.Order{}, RejectedByHarness, err
	}
	order, err := settings.Broker.PlaceOrder(ctx, request)
	if err != nil {
		return market.Order{}, RejectedByBroker, err
	}
	return order, Submitted, nil
}

func parsePlaceOrder(call Call) (market.OrderRequest, error) {
	var parsed placeOrderInput
	if err := json.Unmarshal(call.Input, &parsed); err != nil {
		return market.OrderRequest{}, fmt.Errorf("input is not valid JSON: %w", err)
	}
	symbol, err := parseSymbol(parsed.Symbol)
	if err != nil {
		return market.OrderRequest{}, err
	}
	side, err := parseChoice("side", parsed.Side, "", []market.Side{market.Buy, market.Sell})
	if err != nil {
		return market.OrderRequest{}, err
	}
	kind, err := parseChoice("type", parsed.Type, market.Market, []market.OrderType{market.Market, market.Limit})
	if err != nil {
		return market.OrderRequest{}, err
	}
	timeInForce, err := parseChoice("time_in_force", parsed.TimeInForce, market.DayOrder, []market.TimeInForce{market.DayOrder, market.GoodTilCancelled})
	if err != nil {
		return market.OrderRequest{}, err
	}
	qty, err := parseQty(parsed.Qty)
	if err != nil {
		return market.OrderRequest{}, err
	}
	limitPrice, err := parseLimitPrice(kind, parsed.LimitPrice)
	if err != nil {
		return market.OrderRequest{}, err
	}
	return market.OrderRequest{ClientOrderID: call.ID, Symbol: symbol, Side: side, Qty: qty, Type: kind, LimitPrice: limitPrice, TimeInForce: timeInForce}, nil
}

func parseChoice[T ~string](field string, raw string, fallback T, allowed []T) (T, error) {
	value := T(strings.ToLower(strings.TrimSpace(raw)))
	if value == "" && fallback != "" {
		return fallback, nil
	}
	if !slices.Contains(allowed, value) {
		return "", fmt.Errorf("%s %q must be one of %v", field, raw, allowed)
	}
	return value, nil
}

func parseQty(raw *number) (int64, error) {
	if raw == nil {
		return 0, errors.New("qty is required")
	}
	qty, ok := raw.whole()
	if !ok || qty < 1 {
		return 0, fmt.Errorf("qty %v must be a whole number of shares of at least 1", float64(*raw))
	}
	return qty, nil
}

func parseLimitPrice(kind market.OrderType, raw *number) (float64, error) {
	switch {
	case kind == market.Market && raw != nil:
		return 0, errors.New("limit_price is only for limit orders")
	case kind == market.Market:
		return 0, nil
	case raw == nil || *raw <= 0:
		return 0, errors.New("limit orders need a positive limit_price")
	default:
		return float64(*raw), nil
	}
}

func quotedPrice(quote market.Quote, side market.Side) float64 {
	if side == market.Sell {
		return quote.Bid
	}
	return quote.Ask
}

func checkNotional(qty int64, reference float64, maxNotional float64) error {
	if reference <= 0 {
		return fmt.Errorf("no positive price to check the order size against; use a limit order")
	}
	if notional := float64(qty) * reference; notional > maxNotional {
		return fmt.Errorf("order is worth $%.2f (%d × $%.2f), above the $%.0f limit per order", notional, qty, reference, maxNotional)
	}
	return nil
}

func runCancelOrder(ctx context.Context, settings Settings, call Call) Result {
	entry := newLogEntry(settings.Market, call, cancelOrderName)
	var parsed cancelOrderInput
	if err := json.Unmarshal(call.Input, &parsed); err != nil || strings.TrimSpace(parsed.OrderID) == "" {
		return finishOrderCall(settings.Market.OrderLog, entry, market.Order{}, CancelFailed, errors.New("order_id is required"))
	}
	order, err := settings.Market.Broker.CancelOrder(ctx, strings.TrimSpace(parsed.OrderID))
	if err != nil {
		return finishOrderCall(settings.Market.OrderLog, entry, market.Order{}, CancelFailed, err)
	}
	return finishOrderCall(settings.Market.OrderLog, entry, order, Cancelled, nil)
}

func newLogEntry(settings MarketSettings, call Call, tool string) OrderLogEntry {
	return OrderLogEntry{OrderTags: settings.Tags, Broker: market.Name(settings.Broker), MaxOrderNotional: settings.MaxOrderNotional, ToolUseID: call.ID, Tool: tool, Input: call.Input}
}

func finishOrderCall(logPath string, entry OrderLogEntry, order market.Order, outcome OrderOutcome, err error) Result {
	entry.Time, entry.Outcome = time.Now().UTC(), outcome
	result := jsonResult(order, err)
	if err != nil {
		entry.Error = err.Error()
	} else {
		entry.Order = &order
	}
	if logErr := appendOrderLog(logPath, entry); logErr != nil {
		result.Content += "\nwarning: the order log was not written: " + logErr.Error()
	}
	return result
}

func appendOrderLog(path string, entry OrderLogEntry) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(append(line, '\n'))
	return err
}

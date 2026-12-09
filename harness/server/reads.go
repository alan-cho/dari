package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/market"
	"dari/harness/tools"
)

const orderHistoryLimit = 500

var errNoBroker = errors.New("no broker: set ALPACA_API_KEY_ID and ALPACA_API_SECRET_KEY")

type Reads struct {
	Broker     market.Broker
	OrderLog   string
	MaxBarRows int
	Stream     Stream
	Heartbeat  time.Duration
}

func readHandler(read func(r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := read(r)
		if err != nil {
			log.Println(err)
			status, errorBody := errorResponse(err)
			writeJSON(w, status, errorBody)
			return
		}
		writeJSON(w, http.StatusOK, body)
	}
}

func requireBroker(reads Reads) error {
	if reads.Broker == nil {
		return herrors.New(herrors.ToolUnavailable, errNoBroker)
	}
	return nil
}

func chartBars(ctx context.Context, reads Reads, query url.Values) (api.BarsResponse, error) {
	if err := requireBroker(reads); err != nil {
		return api.BarsResponse{}, err
	}
	clock, err := reads.Broker.Clock(ctx)
	if err != nil {
		return api.BarsResponse{}, herrors.New(herrors.BrokerRequest, err)
	}
	chart := tools.ChartQuery{Symbol: query.Get("symbol"), Timeframe: query.Get("timeframe"), Start: query.Get("start"), End: query.Get("end"), Days: query.Get("days")}
	request, err := tools.ParseChartRequest(chart, clock.Now, reads.MaxBarRows)
	if err != nil {
		return api.BarsResponse{}, herrors.New(herrors.BadRequest, err)
	}
	bars, iexFrom, err := historyWithTail(ctx, reads.Broker, request, clock.Now)
	if err != nil {
		return api.BarsResponse{}, herrors.New(herrors.BrokerRequest, err)
	}
	return api.BarsResponse{
		Symbol: request.Symbol, Timeframe: request.Timeframe, Start: request.Start, End: request.End,
		Bars: nonNilBars(bars.Bars), Truncated: bars.Truncated, IEXFrom: iexFrom,
	}, nil
}

func historyWithTail(ctx context.Context, broker market.Broker, request market.BarsRequest, now time.Time) (market.Bars, *time.Time, error) {
	tail, ok := broker.(market.LiveTail)
	if !ok {
		bars, err := broker.Bars(ctx, request)
		return bars, nil, err
	}
	seam, ok := tail.Seam(now)
	if !ok || !request.End.After(seam) {
		bars, err := broker.Bars(ctx, request)
		return bars, nil, err
	}
	history, err := sipHistory(ctx, broker, request, seam)
	if err != nil || history.Truncated {
		return history, nil, err
	}
	minutes, err := tail.IEXMinutes(ctx, request.Symbol, later(seam, request.Start), request.End)
	if err != nil {
		return market.Bars{}, nil, err
	}
	return market.Bars{Bars: market.FoldTail(history.Bars, minutes, request.Timeframe)}, &seam, nil
}

func sipHistory(ctx context.Context, broker market.Broker, request market.BarsRequest, seam time.Time) (market.Bars, error) {
	request.End = seam.Add(-time.Second)
	if request.Start.After(request.End) {
		return market.Bars{}, nil
	}
	return broker.Bars(ctx, request)
}

func later(left time.Time, right time.Time) time.Time {
	if left.After(right) {
		return left
	}
	return right
}

func nonNilBars(bars []market.Bar) []market.Bar {
	if bars == nil {
		return []market.Bar{}
	}
	return bars
}

func account(ctx context.Context, reads Reads) (market.Account, error) {
	if err := requireBroker(reads); err != nil {
		return market.Account{}, err
	}
	result, err := reads.Broker.Account(ctx)
	if err != nil {
		return market.Account{}, herrors.New(herrors.BrokerRequest, err)
	}
	return result, nil
}

func orders(ctx context.Context, reads Reads, query url.Values) (tools.OrderView, error) {
	if err := requireBroker(reads); err != nil {
		return tools.OrderView{}, err
	}
	filter, err := parseOrderFilter(query, market.Name(reads.Broker))
	if err != nil {
		return tools.OrderView{}, herrors.New(herrors.BadRequest, err)
	}
	history, err := reads.Broker.Orders(ctx, market.OrdersRequest{Symbol: filter.Symbol, Since: filter.Since, Limit: orderHistoryLimit})
	if err != nil {
		return tools.OrderView{}, herrors.New(herrors.BrokerRequest, err)
	}
	entries, skipped, err := tools.ReadOrderLog(reads.OrderLog)
	if err != nil {
		return tools.OrderView{}, err
	}
	view := tools.JoinOrders(history, entries, filter)
	view.Skipped = skipped
	return view, nil
}

func parseOrderFilter(query url.Values, broker string) (tools.OrderFilter, error) {
	symbol, err := tools.ParseChartSymbol(query.Get("symbol"))
	if err != nil {
		return tools.OrderFilter{}, err
	}
	filter := tools.OrderFilter{Broker: broker, Symbol: symbol}
	if raw := strings.TrimSpace(query.Get("since")); raw != "" {
		filter.Since, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return tools.OrderFilter{}, fmt.Errorf("since %q must be an RFC 3339 time", raw)
		}
	}
	return filter, nil
}

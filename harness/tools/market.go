package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"dari/harness/market"
	"dari/harness/version"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	barsName    = "bars"
	quoteName   = "quote"
	accountName = "account"
	fileDateFmt = "20060102"
)

var DataDir = "data"

type MarketSettings struct {
	Broker           market.Broker
	MaxBarRows       int
	MaxOrderNotional float64
	OrderLog         string
	Tags             OrderTags
}

type OrderTags struct {
	Model    string          `json:"model"`
	Strategy string          `json:"strategy"`
	Harness  version.Harness `json:"harness"`
}

func marketTools() []string {
	return append([]string{barsName, quoteName, accountName}, OrderTools()...)
}

func UsesBroker(enabled []string) bool {
	for _, name := range marketTools() {
		if slices.Contains(enabled, name) {
			return true
		}
	}
	return false
}

type barsInput struct {
	Symbol    string `json:"symbol"`
	Timeframe string `json:"timeframe"`
	Start     string `json:"start"`
	End       string `json:"end"`
}

type symbolInput struct {
	Symbol string `json:"symbol"`
}

func barsDefinition(settings Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name: barsName,
		Description: anthropic.String(fmt.Sprintf(
			"Download split- and dividend-adjusted price bars for a US stock or ETF into a CSV file in the workspace, and return the file path with the first and last rows. "+
				"Columns: %s. Times are UTC. Read and analyze the file with bash scripts. "+
				"At most %d rows per call; split longer ranges into several calls.",
			strings.Join([]string{"time", "open", "high", "low", "close", "volume"}, ","), settings.Market.MaxBarRows)),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"symbol":    map[string]any{"type": "string", "description": "Ticker, such as AAPL."},
				"timeframe": map[string]any{"type": "string", "enum": market.Timeframes, "description": "Bar size. Default 1Day."},
				"start":     map[string]any{"type": "string", "description": "First date, YYYY-MM-DD or RFC 3339. Default one year before end."},
				"end":       map[string]any{"type": "string", "description": "Last date, YYYY-MM-DD or RFC 3339. Default now."},
			},
			Required: []string{"symbol"},
		},
	}
}

func quoteDefinition(Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name:        quoteName,
		Description: anthropic.String("Get the latest bid and ask for a US stock or ETF."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{"symbol": map[string]any{"type": "string", "description": "Ticker, such as AAPL."}},
			Required:   []string{"symbol"},
		},
	}
}

func accountDefinition(Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name:        accountName,
		Description: anthropic.String("Get the paper-trading account: cash, equity, buying power, positions, open orders, and the market clock (current time and whether the market is open)."),
		InputSchema: anthropic.ToolInputSchemaParam{Properties: map[string]any{}},
	}
}

func runBars(ctx context.Context, settings Settings, call Call) Result {
	var parsed barsInput
	if err := json.Unmarshal(call.Input, &parsed); err != nil {
		return errorResult(fmt.Errorf("input is not valid JSON: %w", err))
	}
	clock, err := settings.Market.Broker.Clock(ctx)
	if err != nil {
		return errorResult(err)
	}
	request, err := parseBarsRequest(parsed, clock.Now, settings.Market.MaxBarRows, func(market.Timeframe) func(time.Time) time.Time { return oneYearBefore })
	if err != nil {
		return errorResult(err)
	}
	bars, err := settings.Market.Broker.Bars(ctx, request)
	if err != nil {
		return errorResult(err)
	}
	if len(bars.Bars) == 0 {
		return errorResult(fmt.Errorf("no %s bars for %s between %s and %s", request.Timeframe, request.Symbol, request.Start.Format(time.RFC3339), request.End.Format(time.RFC3339)))
	}
	path := filepath.Join(DataDir, barsFileName(request))
	if err := os.WriteFile(filepath.Join(settings.Workspace, path), []byte(formatBarsCSV(bars.Bars)), 0o644); err != nil {
		return errorResult(err)
	}
	return Result{Content: formatBarsResult(path, bars, settings.Market.MaxBarRows)}
}

type lookback func(timeframe market.Timeframe) func(end time.Time) time.Time

func oneYearBefore(end time.Time) time.Time {
	return end.AddDate(-1, 0, 0)
}

func parseBarsRequest(input barsInput, now time.Time, maxRows int, defaultStart lookback) (market.BarsRequest, error) {
	symbol, err := parseSymbol(input.Symbol)
	if err != nil {
		return market.BarsRequest{}, err
	}
	timeframe, err := parseTimeframe(input.Timeframe)
	if err != nil {
		return market.BarsRequest{}, err
	}
	start, end, err := parseRange(input.Start, input.End, now, defaultStart(timeframe))
	if err != nil {
		return market.BarsRequest{}, err
	}
	return market.BarsRequest{Symbol: symbol, Timeframe: timeframe, Start: start, End: end, MaxRows: maxRows}, nil
}

func barsFileName(request market.BarsRequest) string {
	return fmt.Sprintf("%s_%s_%s_%s.csv", request.Symbol, request.Timeframe, request.Start.UTC().Format(fileDateFmt), request.End.UTC().Format(fileDateFmt))
}

func formatBarsCSV(bars []market.Bar) string {
	var builder strings.Builder
	builder.WriteString("time,open,high,low,close,volume\n")
	for _, bar := range bars {
		builder.WriteString(formatBarRow(bar))
		builder.WriteString("\n")
	}
	return builder.String()
}

func formatBarRow(bar market.Bar) string {
	fields := []string{bar.Time.UTC().Format(time.RFC3339)}
	for _, value := range []float64{bar.Open, bar.High, bar.Low, bar.Close, bar.Volume} {
		fields = append(fields, strconv.FormatFloat(value, 'f', -1, 64))
	}
	return strings.Join(fields, ",")
}

func formatBarsResult(path string, bars market.Bars, maxRows int) string {
	lines := []string{
		fmt.Sprintf("wrote %d bars to %s", len(bars.Bars), path),
		"first: " + formatBarRow(bars.Bars[0]),
		"last: " + formatBarRow(bars.Bars[len(bars.Bars)-1]),
	}
	if bars.Truncated {
		lines = append(lines, fmt.Sprintf("truncated at %d rows: request the range after the last row in another call", maxRows))
	}
	return strings.Join(lines, "\n")
}

func runQuote(ctx context.Context, settings Settings, call Call) Result {
	var parsed symbolInput
	if err := json.Unmarshal(call.Input, &parsed); err != nil {
		return errorResult(fmt.Errorf("input is not valid JSON: %w", err))
	}
	symbol, err := parseSymbol(parsed.Symbol)
	if err != nil {
		return errorResult(err)
	}
	quote, err := settings.Market.Broker.Quote(ctx, symbol)
	return jsonResult(quote, err)
}

func runAccount(ctx context.Context, settings Settings, _ Call) Result {
	account, err := settings.Market.Broker.Account(ctx)
	return jsonResult(account, err)
}

func jsonResult(value any, err error) Result {
	if err != nil {
		return errorResult(err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return errorResult(err)
	}
	return Result{Content: string(encoded)}
}

func errorResult(err error) Result {
	return Result{Content: err.Error(), IsError: true}
}

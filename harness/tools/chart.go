package tools

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dari/harness/market"
)

type ChartQuery struct {
	Symbol    string
	Timeframe string
	Start     string
	End       string
	Days      string
}

const MaxChartDays = 3660

var errDaysWithStart = errors.New("give days or start, not both")

var chartLookbackDays = map[market.Timeframe]int{
	market.Minute:         2,
	market.FiveMinutes:    7,
	market.FifteenMinutes: 20,
	market.Hour:           60,
}

func ParseChartRequest(query ChartQuery, now time.Time, maxRows int) (market.BarsRequest, error) {
	defaultStart, err := chartStart(query)
	if err != nil {
		return market.BarsRequest{}, err
	}
	input := barsInput{Symbol: query.Symbol, Timeframe: query.Timeframe, Start: query.Start, End: query.End}
	return parseBarsRequest(input, now, maxRows, defaultStart)
}

func chartStart(query ChartQuery) (lookback, error) {
	raw := strings.TrimSpace(query.Days)
	if raw == "" {
		return chartLookback, nil
	}
	if strings.TrimSpace(query.Start) != "" {
		return nil, errDaysWithStart
	}
	days, err := strconv.Atoi(raw)
	if err != nil || days < 1 || days > MaxChartDays {
		return nil, fmt.Errorf("days %q must be a whole number from 1 to %d", raw, MaxChartDays)
	}
	return func(market.Timeframe) func(time.Time) time.Time {
		return func(end time.Time) time.Time { return end.AddDate(0, 0, -days) }
	}, nil
}

func ParseChartSymbol(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	return parseSymbol(raw)
}

func chartLookback(timeframe market.Timeframe) func(time.Time) time.Time {
	days, ok := chartLookbackDays[timeframe]
	if !ok {
		return oneYearBefore
	}
	return func(end time.Time) time.Time { return end.AddDate(0, 0, -days) }
}

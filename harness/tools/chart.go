package tools

import (
	"time"

	"dari/harness/market"
)

type ChartQuery struct {
	Symbol    string
	Timeframe string
	Start     string
	End       string
}

var chartLookbackDays = map[market.Timeframe]int{
	market.Minute:         2,
	market.FiveMinutes:    7,
	market.FifteenMinutes: 20,
	market.Hour:           60,
}

func ParseChartRequest(query ChartQuery, now time.Time, maxRows int) (market.BarsRequest, error) {
	input := barsInput{Symbol: query.Symbol, Timeframe: query.Timeframe, Start: query.Start, End: query.End}
	return parseBarsRequest(input, now, maxRows, chartLookback)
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

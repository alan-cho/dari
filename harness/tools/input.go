package tools

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"dari/harness/market"
)

const dateLayout = "2006-01-02"

var symbolPattern = regexp.MustCompile(`^[A-Z.]{1,10}$`)

func parseSymbol(raw string) (string, error) {
	symbol := strings.ToUpper(strings.TrimSpace(raw))
	if !symbolPattern.MatchString(symbol) {
		return "", fmt.Errorf("symbol %q must be 1 to 10 letters or dots, such as AAPL or BRK.B", raw)
	}
	return symbol, nil
}

func parseTimeframe(raw string) (market.Timeframe, error) {
	if strings.TrimSpace(raw) == "" {
		return market.Day, nil
	}
	index := slices.IndexFunc(market.Timeframes, func(timeframe market.Timeframe) bool {
		return strings.EqualFold(string(timeframe), strings.TrimSpace(raw))
	})
	if index < 0 {
		return "", fmt.Errorf("timeframe %q must be one of %v", raw, market.Timeframes)
	}
	return market.Timeframes[index], nil
}

func parseRange(rawStart string, rawEnd string, now time.Time, defaultStart func(end time.Time) time.Time) (time.Time, time.Time, error) {
	end := now
	if strings.TrimSpace(rawEnd) != "" {
		parsed, dateOnly, err := parseMoment(rawEnd)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("end: %w", err)
		}
		end = parsed
		if dateOnly {
			end = parsed.AddDate(0, 0, 1).Add(-time.Nanosecond)
		}
	}
	start := defaultStart(end)
	if strings.TrimSpace(rawStart) != "" {
		parsed, _, err := parseMoment(rawStart)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("start: %w", err)
		}
		start = parsed
	}
	if start.After(end) {
		return time.Time{}, time.Time{}, fmt.Errorf("start %s is after end %s", start.Format(time.RFC3339), end.Format(time.RFC3339))
	}
	return start, end, nil
}

func parseMoment(raw string) (time.Time, bool, error) {
	raw = strings.TrimSpace(raw)
	if parsed, err := time.Parse(dateLayout, raw); err == nil {
		return parsed, true, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("%q must be YYYY-MM-DD or RFC 3339, such as 2026-06-01 or 2026-06-01T14:30:00Z", raw)
	}
	return parsed, false, nil
}

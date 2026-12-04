package tools

import (
	"testing"
	"time"

	"dari/harness/market"
)

func TestParseSymbol(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		want  string
		valid bool
	}{
		{"uppercases and trims a ticker", " aapl ", "AAPL", true},
		{"keeps a share class dot", "brk.b", "BRK.B", true},
		{"rejects a path", "../x", "", false},
		{"rejects an empty symbol", "", "", false},
		{"rejects more than ten characters", "ABCDEFGHIJK", "", false},
		{"rejects digits", "A1", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseSymbol(c.raw)
			if c.valid != (err == nil) || got != c.want {
				t.Fatalf("got %q, err = %v", got, err)
			}
		})
	}
}

func TestParseTimeframe(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		want  market.Timeframe
		valid bool
	}{
		{"defaults to daily bars", "", market.Day, true},
		{"ignores case", "1hour", market.Hour, true},
		{"rejects an unknown timeframe", "weekly", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseTimeframe(c.raw)
			if c.valid != (err == nil) || got != c.want {
				t.Fatalf("got %q, err = %v", got, err)
			}
		})
	}
}

func TestParseRange(t *testing.T) {
	now := time.Date(2026, 6, 10, 15, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		start string
		end   string
		want  [2]time.Time
		valid bool
	}{
		{"defaults to the year before now", "", "", [2]time.Time{now.AddDate(-1, 0, 0), now}, true},
		{"includes the whole end date", "2026-06-01", "2026-06-02", [2]time.Time{time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC).Add(-time.Nanosecond)}, true},
		{"defaults start to a year before the given end", "", "2026-01-01T00:00:00Z", [2]time.Time{time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, true},
		{"accepts RFC 3339 times", "2026-06-01T14:30:00Z", "", [2]time.Time{time.Date(2026, 6, 1, 14, 30, 0, 0, time.UTC), now}, true},
		{"rejects start after end", "2026-06-05", "2026-06-01", [2]time.Time{}, false},
		{"rejects an unreadable date", "June 1", "", [2]time.Time{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, end, err := parseRange(c.start, c.end, now, oneYearBefore)
			if c.valid != (err == nil) || !start.Equal(c.want[0]) || !end.Equal(c.want[1]) {
				t.Fatalf("got %v to %v, err = %v", start, end, err)
			}
		})
	}
}

package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"dari/harness/market"
	"dari/harness/market/markettest"
)

type tailBroker struct {
	*markettest.Broker
	seamless bool
	minutes  []market.Bar
}

var seam = time.Date(2026, 12, 8, 15, 44, 0, 0, time.UTC)

func (b *tailBroker) Seam(time.Time) (time.Time, bool) {
	return seam, !b.seamless
}

func (b *tailBroker) Bars(ctx context.Context, request market.BarsRequest) (market.Bars, error) {
	if request.End.Before(request.Start) {
		return market.Bars{}, errors.New("end is before start")
	}
	return b.Broker.Bars(ctx, request)
}

func (b *tailBroker) IEXMinutes(_ context.Context, _ string, start time.Time, end time.Time) ([]market.Bar, error) {
	var selected []market.Bar
	for _, bar := range b.minutes {
		if !bar.Time.Before(start) && !bar.Time.After(end) {
			selected = append(selected, bar)
		}
	}
	return selected, nil
}

func priced(at time.Time, price float64) market.Bar {
	return market.Bar{Time: at, Open: price, High: price, Low: price, Close: price, Volume: 1}
}

func newTailBroker(seamless bool) *tailBroker {
	now := seam.Add(16 * time.Minute)
	sip := []market.Bar{priced(seam.Add(-2*time.Minute), 1), priced(seam.Add(-time.Minute), 2), priced(seam, 99), priced(seam.Add(time.Minute), 99)}
	return &tailBroker{
		Broker:   &markettest.Broker{MarketClock: market.Clock{Now: now}, History: map[string]map[market.Timeframe][]market.Bar{"ACME": {market.Minute: sip}}},
		seamless: seamless,
		minutes:  []market.Bar{priced(seam, 3), priced(seam.Add(time.Minute), 4)},
	}
}

func closes(bars []market.Bar) []float64 {
	values := make([]float64, len(bars))
	for index, bar := range bars {
		values[index] = bar.Close
	}
	return values
}

func TestHistoryWithTail(t *testing.T) {
	now := seam.Add(16 * time.Minute)
	cases := []struct {
		name       string
		seamless   bool
		start      time.Time
		maxRows    int
		wantCloses []float64
		wantSeam   bool
	}{
		{"ends SIP history before the seam and appends IEX minutes", false, seam.Add(-time.Hour), 100, []float64{1, 2, 3, 4}, true},
		{"reads only IEX when the request starts after the seam", false, seam.Add(time.Minute), 100, []float64{4}, true},
		{"skips the tail when SIP history is truncated", false, seam.Add(-time.Hour), 1, []float64{1}, false},
		{"reads SIP to now without a tail on the sip feed", true, seam.Add(-time.Hour), 100, []float64{1, 2, 99, 99}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := market.BarsRequest{Symbol: "ACME", Timeframe: market.Minute, Start: c.start, End: now, MaxRows: c.maxRows}
			bars, iexFrom, err := historyWithTail(t.Context(), newTailBroker(c.seamless), request, now)
			if err != nil {
				t.Fatal(err)
			}
			got := closes(bars.Bars)
			if len(got) != len(c.wantCloses) || (iexFrom != nil) != c.wantSeam {
				t.Fatalf("closes = %v, iex_from = %v", got, iexFrom)
			}
			for index := range got {
				if got[index] != c.wantCloses[index] || bars.Bars[index].High != got[index] {
					t.Fatalf("closes = %v, want %v", got, c.wantCloses)
				}
			}
			if iexFrom != nil && !iexFrom.Equal(seam) {
				t.Fatalf("iex_from = %v", iexFrom)
			}
		})
	}
}

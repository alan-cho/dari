package market

import (
	"testing"
	"time"
)

func minute(at time.Time, open float64, high float64, low float64, close float64, volume float64) Bar {
	return Bar{Time: at, Open: open, High: high, Low: low, Close: close, Volume: volume}
}

func TestBucketStart(t *testing.T) {
	cases := []struct {
		name      string
		moment    time.Time
		timeframe Timeframe
		want      time.Time
	}{
		{"floors minutes", time.Date(2026, 12, 8, 15, 7, 59, 0, time.UTC), Minute, time.Date(2026, 12, 8, 15, 7, 0, 0, time.UTC)},
		{"floors five minutes", time.Date(2026, 12, 8, 15, 7, 59, 0, time.UTC), FiveMinutes, time.Date(2026, 12, 8, 15, 5, 0, 0, time.UTC)},
		{"floors hours in UTC", time.Date(2026, 12, 8, 15, 59, 0, 0, time.UTC), Hour, time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)},
		{"floors days to New York midnight in winter", time.Date(2026, 1, 15, 4, 30, 0, 0, time.UTC), Day, time.Date(2026, 1, 14, 5, 0, 0, 0, time.UTC)},
		{"floors days to New York midnight in summer", time.Date(2026, 7, 1, 3, 0, 0, 0, time.UTC), Day, time.Date(2026, 6, 30, 4, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := BucketStart(c.moment, c.timeframe); !got.Equal(c.want) {
				t.Fatalf("bucket = %v, want %v", got, c.want)
			}
		})
	}
}

func TestFoldTail(t *testing.T) {
	seam := time.Date(2026, 12, 8, 15, 44, 0, 0, time.UTC)
	tail := []Bar{
		minute(seam, 10, 12, 9, 11, 5),
		minute(seam.Add(time.Minute), 11, 11, 8, 8, 3),
		minute(seam.Add(16*time.Minute), 8, 9, 7, 9, 2),
	}
	cases := []struct {
		name      string
		timeframe Timeframe
		history   []Bar
		want      []Bar
	}{
		{"appends each minute after the seam", Minute,
			[]Bar{minute(seam.Add(-time.Minute), 9, 10, 9, 10, 100)},
			[]Bar{minute(seam.Add(-time.Minute), 9, 10, 9, 10, 100), tail[0], tail[1], tail[2]}},
		{"extends the hour that straddles the seam and starts the next", Hour,
			[]Bar{minute(time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC), 9.5, 10, 9.5, 10, 100)},
			[]Bar{minute(time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC), 9.5, 12, 8, 8, 108), minute(time.Date(2026, 12, 8, 16, 0, 0, 0, time.UTC), 8, 9, 7, 9, 2)}},
		{"extends the forming day", Day,
			[]Bar{minute(time.Date(2026, 12, 8, 5, 0, 0, 0, time.UTC), 9, 13, 9, 10, 1000)},
			[]Bar{minute(time.Date(2026, 12, 8, 5, 0, 0, 0, time.UTC), 9, 13, 7, 9, 1010)}},
		{"starts from the tail alone when history is empty", Day,
			nil,
			[]Bar{minute(time.Date(2026, 12, 8, 5, 0, 0, 0, time.UTC), 10, 12, 7, 9, 10)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FoldTail(c.history, tail, c.timeframe)
			if len(got) != len(c.want) {
				t.Fatalf("bars = %+v, want %+v", got, c.want)
			}
			for index := range got {
				if !got[index].Time.Equal(c.want[index].Time) || got[index] != c.want[index] {
					t.Fatalf("bar %d = %+v, want %+v", index, got[index], c.want[index])
				}
			}
		})
	}
}

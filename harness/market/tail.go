package market

import (
	"time"
	_ "time/tzdata"
)

var newYork = mustLoadLocation("America/New_York")

var bucketWidths = map[Timeframe]time.Duration{
	Minute:         time.Minute,
	FiveMinutes:    5 * time.Minute,
	FifteenMinutes: 15 * time.Minute,
	Hour:           time.Hour,
}

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

func BucketStart(moment time.Time, timeframe Timeframe) time.Time {
	if width, ok := bucketWidths[timeframe]; ok {
		return moment.UTC().Truncate(width)
	}
	local := moment.In(newYork)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, newYork).UTC()
}

func FoldTail(bars []Bar, tail []Bar, timeframe Timeframe) []Bar {
	folded := append([]Bar(nil), bars...)
	for _, minute := range tail {
		bucket := BucketStart(minute.Time, timeframe)
		last := len(folded) - 1
		switch {
		case last >= 0 && folded[last].Time.Equal(bucket):
			folded[last] = extendBar(folded[last], minute)
		case last < 0 || folded[last].Time.Before(bucket):
			folded = append(folded, Bar{Time: bucket, Open: minute.Open, High: minute.High, Low: minute.Low, Close: minute.Close, Volume: minute.Volume})
		}
	}
	return folded
}

func extendBar(bar Bar, minute Bar) Bar {
	bar.High = max(bar.High, minute.High)
	bar.Low = min(bar.Low, minute.Low)
	bar.Close = minute.Close
	bar.Volume += minute.Volume
	return bar
}

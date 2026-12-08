package market

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

const marketFixtureDir = "../../evals/suites/market/fixture"

var (
	sessionOpen  = 9*time.Hour + 30*time.Minute
	sessionClose = 16 * time.Hour
)

var intradaySessions = map[Timeframe]int{
	Minute:         10,
	FiveMinutes:    25,
	FifteenMinutes: 60,
	Hour:           140,
}

var timeframeSteps = map[Timeframe]time.Duration{
	Minute:         time.Minute,
	FiveMinutes:    5 * time.Minute,
	FifteenMinutes: 15 * time.Minute,
	Hour:           time.Hour,
}

func newYork(t *testing.T) *time.Location {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func intradayBars(symbol string, daily []Bar, timeframe Timeframe, sessions int, location *time.Location) []Bar {
	first := max(0, len(daily)-sessions)
	var bars []Bar
	for _, day := range daily[first:] {
		bars = append(bars, sessionBars(symbol, day, timeframeSteps[timeframe], location)...)
	}
	return bars
}

func sessionStarts(day Bar, step time.Duration, location *time.Location) []time.Time {
	local := day.Time.In(location)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	var starts []time.Time
	for offset := sessionOpen; offset < sessionClose; offset += step {
		starts = append(starts, midnight.Add(offset).UTC())
	}
	return starts
}

func sessionBars(symbol string, day Bar, step time.Duration, location *time.Location) []Bar {
	starts := sessionStarts(day, step, location)
	points := pricePath(symbol, day, len(starts))
	volumes := splitVolume(day.Volume, len(starts))
	bars := make([]Bar, len(starts))
	for index, start := range starts {
		open, close := points[index], points[index+1]
		bars[index] = Bar{Time: start, Open: open, High: max(open, close), Low: min(open, close), Close: close, Volume: volumes[index]}
	}
	return bars
}

func pricePath(symbol string, day Bar, bars int) []float64 {
	random := rand.New(rand.NewPCG(uint64(day.Time.Unix()), seedOf(symbol)))
	first := 1 + random.IntN(bars-2)
	second := first + 1 + random.IntN(bars-1-first)
	firstExtreme, secondExtreme := day.High, day.Low
	if day.Close >= day.Open {
		firstExtreme, secondExtreme = day.Low, day.High
	}
	anchors := []struct {
		index int
		price float64
	}{{0, day.Open}, {first, firstExtreme}, {second, secondExtreme}, {bars, day.Close}}
	points := make([]float64, bars+1)
	noise := (day.High - day.Low) * 0.1
	for segment := range len(anchors) - 1 {
		from, to := anchors[segment], anchors[segment+1]
		for index := from.index; index <= to.index; index++ {
			share := float64(index-from.index) / float64(max(1, to.index-from.index))
			wiggle := math.Sin(share*math.Pi) * noise * (random.Float64()*2 - 1)
			points[index] = clampPrice(from.price+(to.price-from.price)*share+wiggle, day.Low, day.High)
		}
	}
	for _, anchor := range anchors {
		points[anchor.index] = anchor.price
	}
	return points
}

func seedOf(symbol string) uint64 {
	var seed uint64
	for _, letter := range symbol {
		seed = seed*31 + uint64(letter)
	}
	return seed
}

func clampPrice(price float64, low float64, high float64) float64 {
	return min(max(math.Round(price*100)/100, low), high)
}

func splitVolume(total float64, bars int) []float64 {
	weights := make([]float64, bars)
	var sum float64
	for index := range weights {
		middle := (float64(index)+0.5)/float64(bars) - 0.5
		weights[index] = 1 + 8*middle*middle
		sum += weights[index]
	}
	volumes := make([]float64, bars)
	var assigned float64
	for index, weight := range weights {
		volumes[index] = math.Floor(total * weight / sum)
		assigned += volumes[index]
	}
	volumes[bars-1] += total - assigned
	return volumes
}

func formatBarsFile(bars []Bar) string {
	var builder strings.Builder
	builder.WriteString(strings.Join(barsHeader, ","))
	builder.WriteByte('\n')
	for _, bar := range bars {
		fields := []string{bar.Time.Format(time.RFC3339)}
		for _, value := range []float64{bar.Open, bar.High, bar.Low, bar.Close, bar.Volume} {
			fields = append(fields, strconv.FormatFloat(value, 'f', -1, 64))
		}
		builder.WriteString(strings.Join(fields, ","))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func TestMarketFixtureIntradayBarsMatchTheGenerator(t *testing.T) {
	data, err := ReadFixture(marketFixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	location := newYork(t)
	for _, symbol := range slices.Sorted(maps.Keys(data.Bars)) {
		for timeframe, sessions := range intradaySessions {
			want := formatBarsFile(intradayBars(symbol, data.Bars[symbol][Day], timeframe, sessions, location))
			path := filepath.Join(marketFixtureDir, barsDir, fmt.Sprintf("%s_%s%s", symbol, timeframe, csvSuffix))
			if os.Getenv("UPDATE_FIXTURE") == "1" {
				if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != want {
				t.Errorf("%s differs from the generator; run UPDATE_FIXTURE=1 go test ./harness/market", path)
			}
		}
	}
}

func TestMarketFixtureIntradayBarsMatchTheirDailyBar(t *testing.T) {
	data, err := ReadFixture(marketFixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	location := newYork(t)
	for symbol, byTimeframe := range data.Bars {
		daily := byTimeframe[Day]
		for timeframe := range intradaySessions {
			sessions := groupBySession(byTimeframe[timeframe], location)
			if len(sessions) != intradaySessions[timeframe] {
				t.Errorf("%s %s has %d sessions, want %d", symbol, timeframe, len(sessions), intradaySessions[timeframe])
			}
			for date, bars := range sessions {
				day, ok := dailyBarOn(daily, date, location)
				if !ok {
					t.Errorf("%s %s session %s has no daily bar", symbol, timeframe, date)
					continue
				}
				if problem := sessionProblem(day, bars); problem != "" {
					t.Errorf("%s %s %s: %s", symbol, timeframe, date, problem)
				}
			}
		}
		quote, err := latestQuote(data, symbol)
		if err != nil || quote.Bid != daily[len(daily)-1].Close {
			t.Errorf("%s quote = %+v, %v, want the last daily close %v", symbol, quote, err, daily[len(daily)-1].Close)
		}
	}
}

func sessionProblem(day Bar, bars []Bar) string {
	high, low, volume := bars[0].High, bars[0].Low, 0.0
	for _, bar := range bars {
		high, low, volume = max(high, bar.High), min(low, bar.Low), volume+bar.Volume
	}
	switch {
	case bars[0].Open != day.Open:
		return fmt.Sprintf("first open %v, daily open %v", bars[0].Open, day.Open)
	case bars[len(bars)-1].Close != day.Close:
		return fmt.Sprintf("last close %v, daily close %v", bars[len(bars)-1].Close, day.Close)
	case high != day.High || low != day.Low:
		return fmt.Sprintf("range %v-%v, daily range %v-%v", low, high, day.Low, day.High)
	case volume != day.Volume:
		return fmt.Sprintf("volume %v, daily volume %v", volume, day.Volume)
	}
	return ""
}

func groupBySession(bars []Bar, location *time.Location) map[string][]Bar {
	sessions := map[string][]Bar{}
	for _, bar := range bars {
		date := bar.Time.In(location).Format(time.DateOnly)
		sessions[date] = append(sessions[date], bar)
	}
	return sessions
}

func dailyBarOn(daily []Bar, date string, location *time.Location) (Bar, bool) {
	index := slices.IndexFunc(daily, func(bar Bar) bool { return bar.Time.In(location).Format(time.DateOnly) == date })
	if index < 0 {
		return Bar{}, false
	}
	return daily[index], true
}

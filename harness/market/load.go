package market

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	fixtureFile = "fixture.json"
	barsDir     = "bars"
	csvSuffix   = ".csv"
)

var barsHeader = []string{"time", "open", "high", "low", "close", "volume"}

type fixtureFileContents struct {
	Clock Clock   `json:"clock"`
	Cash  float64 `json:"cash"`
}

func ReadFixture(dir string) (FixtureData, error) {
	contents, err := os.ReadFile(filepath.Join(dir, fixtureFile))
	if err != nil {
		return FixtureData{}, err
	}
	var settings fixtureFileContents
	if err := json.Unmarshal(contents, &settings); err != nil {
		return FixtureData{}, fmt.Errorf("%s: %w", fixtureFile, err)
	}
	if settings.Clock.Now.IsZero() || settings.Cash <= 0 {
		return FixtureData{}, fmt.Errorf("%s needs clock.now and a positive cash", fixtureFile)
	}
	paths, err := filepath.Glob(filepath.Join(dir, barsDir, "*"+csvSuffix))
	if err != nil {
		return FixtureData{}, err
	}
	data := FixtureData{Clock: settings.Clock, Cash: settings.Cash, Bars: map[string]map[Timeframe][]Bar{}}
	for _, path := range paths {
		if err := addBarsFile(data.Bars, path); err != nil {
			return FixtureData{}, err
		}
	}
	return data, nil
}

func addBarsFile(bars map[string]map[Timeframe][]Bar, path string) error {
	symbol, timeframe, err := parseBarsFileName(filepath.Base(path))
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	parsed, err := parseBarsCSV(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if bars[symbol] == nil {
		bars[symbol] = map[Timeframe][]Bar{}
	}
	bars[symbol][timeframe] = parsed
	return nil
}

func parseBarsFileName(name string) (string, Timeframe, error) {
	symbol, timeframe, ok := strings.Cut(strings.TrimSuffix(name, csvSuffix), "_")
	if !ok || symbol == "" || !slices.Contains(Timeframes, Timeframe(timeframe)) {
		return "", "", fmt.Errorf("bars file %q is not named <SYMBOL>_<timeframe>.csv with a timeframe in %v", name, Timeframes)
	}
	return symbol, Timeframe(timeframe), nil
}

func parseBarsCSV(reader io.Reader) ([]Bar, error) {
	rows, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 || !slices.Equal(rows[0], barsHeader) {
		return nil, fmt.Errorf("header must be %s", strings.Join(barsHeader, ","))
	}
	bars := make([]Bar, 0, len(rows)-1)
	for index, row := range rows[1:] {
		bar, err := parseBarRow(row)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", index+2, err)
		}
		bars = append(bars, bar)
	}
	sortBars(bars)
	return bars, nil
}

func parseBarRow(row []string) (Bar, error) {
	moment, err := time.Parse(time.RFC3339, row[0])
	if err != nil {
		return Bar{}, err
	}
	values := make([]float64, len(row)-1)
	for index, field := range row[1:] {
		values[index], err = strconv.ParseFloat(field, 64)
		if err != nil {
			return Bar{}, err
		}
	}
	if values[0] <= 0 || values[1] <= 0 || values[2] <= 0 || values[3] <= 0 {
		return Bar{}, errors.New("prices must be positive")
	}
	return Bar{Time: moment, Open: values[0], High: values[1], Low: values[2], Close: values[3], Volume: values[4]}, nil
}

package eval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	herrors "dari/harness/errors"
)

type Suite string

const (
	Knowledge Suite = "knowledge"
	Logic     Suite = "logic"
	Coding    Suite = "coding"
	Market    Suite = "market"
)

var (
	Suites        = []Suite{Knowledge, Logic, Coding, Market}
	DefaultSuites = []Suite{Knowledge, Logic, Coding}
)

const casesFile = "cases.jsonl"

type Case struct {
	Suite      Suite              `json:"-"`
	ID         string             `json:"id"`
	Source     string             `json:"source"`
	Prompt     string             `json:"prompt"`
	Choices    []string           `json:"choices,omitempty"`
	Answer     string             `json:"answer,omitempty"`
	Entrypoint string             `json:"entrypoint,omitempty"`
	Tolerance  *float64           `json:"tolerance,omitempty"`
	Orders     []OrderExpectation `json:"orders,omitempty"`
}

func SuiteNames() []string {
	names := make([]string, len(Suites))
	for index, suite := range Suites {
		names[index] = string(suite)
	}
	return names
}

func Load(suitesDir string, suites []Suite) ([]Case, error) {
	var cases []Case
	for _, suite := range suites {
		suiteCases, err := loadSuite(filepath.Join(suitesDir, string(suite), casesFile), suite)
		if err != nil {
			return nil, err
		}
		cases = append(cases, suiteCases...)
	}
	return cases, nil
}

func loadSuite(path string, suite Suite) ([]Case, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, herrors.New(herrors.InvalidCases, err)
	}
	defer file.Close()
	cases, err := parseCases(file, suite)
	if err != nil {
		return nil, herrors.New(herrors.InvalidCases, fmt.Errorf("%s: %w", path, err))
	}
	return cases, nil
}

func parseCases(reader io.Reader, suite Suite) ([]Case, error) {
	var cases []Case
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(nil, 1<<20)
	for line := 1; scanner.Scan(); line++ {
		var c Case
		if err := json.Unmarshal(scanner.Bytes(), &c); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		c.Suite = suite
		cases = append(cases, c)
	}
	return cases, scanner.Err()
}

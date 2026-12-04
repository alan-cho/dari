package eval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/version"
)

const (
	fileTimeFormat = "20060102-150405"
	shortCommit    = 7
)

type Run struct {
	StartedAt time.Time       `json:"startedAt"`
	Harness   version.Harness `json:"harness"`
	Model     string          `json:"model"`
	MaxTokens int64           `json:"maxTokens"`
	Strategy  string          `json:"strategy"`
	Tools     []string        `json:"tools"`
	Suites    []Suite         `json:"suites"`
	Broker    string          `json:"broker,omitempty"`
	MaxTurns  int             `json:"maxTurns"`
	Results   []Result        `json:"results"`
	Summary   map[Suite]Tally `json:"summary"`
}

type Tally struct {
	Passed     int       `json:"passed"`
	Total      int       `json:"total"`
	Usage      api.Usage `json:"usage"`
	Turns      int       `json:"turns"`
	ToolCalls  int       `json:"toolCalls"`
	DurationMs int64     `json:"durationMs"`
}

func Summarize(results []Result) map[Suite]Tally {
	summary := make(map[Suite]Tally)
	for _, result := range results {
		tally := summary[result.Suite]
		tally.Total++
		tally.Usage.Prompt += result.Usage.Prompt
		tally.Usage.Output += result.Usage.Output
		tally.Turns += result.Turns
		tally.ToolCalls += result.ToolCalls
		tally.DurationMs += result.DurationMs
		if result.Status == Passed {
			tally.Passed++
		}
		summary[result.Suite] = tally
	}
	return summary
}

func FileName(run Run) string {
	commit := run.Harness.Commit
	if len(commit) > shortCommit {
		commit = commit[:shortCommit]
	}
	return run.StartedAt.UTC().Format(fileTimeFormat) + "-" + commit + ".json"
}

func Record(run Run, runsDir string) (string, error) {
	body, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return "", herrors.New(herrors.RecordWrite, err)
	}
	if err := os.MkdirAll(runsDir, 0o755); err != nil {
		return "", herrors.New(herrors.RecordWrite, err)
	}
	path := filepath.Join(runsDir, FileName(run))
	if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
		return "", herrors.New(herrors.RecordWrite, err)
	}
	return path, nil
}

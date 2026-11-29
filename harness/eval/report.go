package eval

import (
	"fmt"
	"strings"
)

func FormatResult(result Result) string {
	return fmt.Sprintf("%-9s %-36s %-14s %6.1fs  %5d in  %5d out", result.Suite, result.ID, result.Status, seconds(result.DurationMs), result.Usage.Prompt, result.Usage.Output)
}

func FormatSummary(summary map[Suite]Tally) string {
	var report strings.Builder
	for _, suite := range Suites {
		tally := summary[suite]
		fmt.Fprintf(&report, "%-9s %d/%d passed  %6.1fs  %6d in  %6d out\n", suite, tally.Passed, tally.Total, seconds(tally.DurationMs), tally.Usage.Prompt, tally.Usage.Output)
	}
	return report.String()
}

func seconds(milliseconds int64) float64 {
	return float64(milliseconds) / 1000
}

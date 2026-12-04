package tools

import "strings"

var hiddenEnvPrefixes = []string{"ALPACA_", "ANTHROPIC_"}

func scrubEnv(environ []string) []string {
	kept := make([]string, 0, len(environ))
	for _, entry := range environ {
		if !hasHiddenPrefix(entry) {
			kept = append(kept, entry)
		}
	}
	return kept
}

func hasHiddenPrefix(entry string) bool {
	for _, prefix := range hiddenEnvPrefixes {
		if strings.HasPrefix(entry, prefix) {
			return true
		}
	}
	return false
}

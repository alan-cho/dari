package config

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	herrors "dari/harness/errors"
)

var Moved = map[string]string{
	"MODEL":              "/set model, or eval -model",
	"MAX_TOKENS":         "/set maxTokens, or eval -max-tokens",
	"STRATEGY":           "/set strategy, or eval -strategy",
	"TOOLS":              "/set tools, or eval -tools",
	"MAX_TURNS":          "/set maxTurns, or eval -max-turns",
	"BASH_TIMEOUT":       "/set bashTimeoutS, or eval -bash-timeout",
	"TOOL_OUTPUT_MAX":    "/set toolOutputMax, or eval -tool-output-max",
	"MAX_BAR_ROWS":       "/set maxBarRows, or eval -max-bar-rows",
	"MAX_ORDER_NOTIONAL": "/set maxOrderNotional, or eval -max-order-notional",
	"WORKSPACE":          "server -model-workspace",
	"ORDER_LOG":          "server -order-log",
	"BROKER":             "nothing: Alpaca is the broker, and evals start the server with -fixture",
	"FIXTURE_DIR":        "server -fixture",
	"SUITES":             "eval -suites",
}

func RejectMoved() error {
	return movedError(os.LookupEnv)
}

func movedError(lookup func(string) (string, bool)) error {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(Moved)) {
		if value, ok := lookup(name); ok && value != "" {
			found = append(found, fmt.Sprintf("%s (use %s)", name, Moved[name]))
		}
	}
	if len(found) == 0 {
		return nil
	}
	return herrors.New(herrors.InvalidEnv, fmt.Errorf("remove these from .env, they are no longer read: %s", strings.Join(found, "; ")))
}

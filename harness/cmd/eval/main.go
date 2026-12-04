package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"dari/harness/agent"
	"dari/harness/config"
	"dari/harness/eval"
	"dari/harness/tools"
	"dari/harness/version"
)

const (
	serverURLEnv = "SERVER_URL"
	modelEnv     = "MODEL"
	maxTokensEnv = "MAX_TOKENS"
	strategyEnv  = "STRATEGY"
	suitesDir    = "evals/suites"
	runsDir      = "evals/runs"
)

var testdataDir = filepath.Join(suitesDir, string(eval.Coding), "testdata")

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	harness, err := version.Read()
	if err != nil {
		return err
	}
	serverURL, err := config.RequireURL(serverURLEnv)
	if err != nil {
		return err
	}
	model, err := config.Require(modelEnv)
	if err != nil {
		return err
	}
	maxTokens, err := config.RequirePositiveInt(maxTokensEnv)
	if err != nil {
		return err
	}
	strategy, err := config.RequireOneOf(strategyEnv, agent.StrategyNames())
	if err != nil {
		return err
	}
	toolConfig, err := tools.Load()
	if err != nil {
		return err
	}
	cases, err := eval.Load(suitesDir)
	if err != nil {
		return err
	}

	record := eval.Run{StartedAt: time.Now(), Harness: harness, Model: model, MaxTokens: maxTokens, Strategy: strategy, Tools: toolConfig.Enabled, MaxTurns: toolConfig.MaxTurns}
	for _, c := range cases {
		result := eval.Evaluate(ctx, serverURL.String(), testdataDir, c)
		fmt.Println(eval.FormatResult(result))
		record.Results = append(record.Results, result)
	}
	record.Summary = eval.Summarize(record.Results)

	path, err := eval.Record(record, runsDir)
	if err != nil {
		return err
	}
	fmt.Println()
	fmt.Print(eval.FormatSummary(record.Summary))
	fmt.Println("saved", path)
	return nil
}

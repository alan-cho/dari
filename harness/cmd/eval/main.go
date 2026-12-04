package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"dari/harness/agent"
	"dari/harness/config"
	"dari/harness/eval"
	"dari/harness/market"
	"dari/harness/tools"
	"dari/harness/version"
)

const (
	serverURLEnv = "SERVER_URL"
	modelEnv     = "MODEL"
	maxTokensEnv = "MAX_TOKENS"
	strategyEnv  = "STRATEGY"
	suitesEnv    = "SUITES"
	brokerEnv    = "BROKER"
	orderLogEnv  = "ORDER_LOG"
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
	suites, err := selectSuites()
	if err != nil {
		return err
	}
	env, broker, err := marketEnvironment(suites, tools.UsesBroker(toolConfig.Enabled))
	if err != nil {
		return err
	}
	env.BaseURL, env.TestdataDir = serverURL.String(), testdataDir
	cases, err := eval.Load(suitesDir, suites)
	if err != nil {
		return err
	}

	record := eval.Run{StartedAt: time.Now(), Harness: harness, Model: model, MaxTokens: maxTokens, Strategy: strategy, Tools: toolConfig.Enabled, Suites: suites, Broker: broker, MaxTurns: toolConfig.MaxTurns}
	for _, c := range cases {
		result := eval.Evaluate(ctx, env, c)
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

func selectSuites() ([]eval.Suite, error) {
	names, err := config.OptionalList(suitesEnv, eval.SuiteNames())
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return eval.DefaultSuites, nil
	}
	suites := make([]eval.Suite, len(names))
	for index, name := range names {
		suites[index] = eval.Suite(name)
	}
	return suites, nil
}

func marketEnvironment(suites []eval.Suite, usesBroker bool) (eval.Environment, string, error) {
	if !slices.Contains(suites, eval.Market) {
		return eval.Environment{}, "", nil
	}
	broker, err := config.RequireOneOf(brokerEnv, []string{market.FixtureBroker})
	if err != nil {
		return eval.Environment{}, "", err
	}
	orderLog, err := config.Require(orderLogEnv)
	if err != nil {
		return eval.Environment{}, "", err
	}
	return eval.Environment{OrderLog: orderLog, ResetFixture: usesBroker}, broker, nil
}

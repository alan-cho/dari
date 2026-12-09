package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"dari/harness/agent"
	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/eval"
)

type args struct {
	settings api.Settings
	suites   []eval.Suite
}

func parseArgs(argv []string) (args, error) {
	set := flag.NewFlagSet("eval", flag.ContinueOnError)
	model := set.String("model", "", "model name")
	maxTokens := set.Int64("max-tokens", 0, "max output tokens per model call")
	strategy := set.String("strategy", "", "strategy: "+strings.Join(agent.StrategyNames(), ", "))
	thinking := set.String("thinking", "", "thinking: "+strings.Join(agent.ThinkingNames(), ", "))
	toolList := set.String("tools", "", "comma-separated tools; empty means none")
	maxTurns := set.Int64("max-turns", 0, "turn limit")
	bashTimeout := set.Int64("bash-timeout", 0, "default bash timeout in seconds")
	outputMax := set.Int64("tool-output-max", 0, "tool output bytes before truncation")
	maxBarRows := set.Int64("max-bar-rows", 0, "rows per bars call")
	maxNotional := set.Int64("max-order-notional", 0, "dollar cap per order")
	suiteList := set.String("suites", "", "comma-separated suites; empty means the default suites")
	if err := set.Parse(argv); err != nil {
		return args{}, herrors.New(herrors.BadRequest, err)
	}
	suites, err := parseSuites(*suiteList)
	if err != nil {
		return args{}, err
	}
	toolNames := splitList(*toolList)
	settings := api.Settings{Tools: &toolNames}
	set.Visit(func(given *flag.Flag) {
		switch given.Name {
		case "model":
			settings.Model = model
		case "max-tokens":
			settings.MaxTokens = maxTokens
		case "strategy":
			settings.Strategy = strategy
		case "thinking":
			settings.Thinking = thinking
		case "max-turns":
			settings.MaxTurns = maxTurns
		case "bash-timeout":
			settings.BashTimeoutS = bashTimeout
		case "tool-output-max":
			settings.ToolOutputMax = outputMax
		case "max-bar-rows":
			settings.MaxBarRows = maxBarRows
		case "max-order-notional":
			settings.MaxOrderNotional = maxNotional
		}
	})
	return args{settings: settings, suites: suites}, nil
}

func parseSuites(raw string) ([]eval.Suite, error) {
	names := splitList(raw)
	if len(names) == 0 {
		return eval.DefaultSuites, nil
	}
	suites := make([]eval.Suite, 0, len(names))
	for _, name := range names {
		if !slices.Contains(eval.SuiteNames(), name) {
			return nil, herrors.New(herrors.BadRequest, fmt.Errorf("suite %q must be one of %v", name, eval.SuiteNames()))
		}
		suites = append(suites, eval.Suite(name))
	}
	return suites, nil
}

func splitList(raw string) []string {
	items := []string{}
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" && !slices.Contains(items, item) {
			items = append(items, item)
		}
	}
	return items
}

func preflight(info api.SettingsInfo, parsed args) (agent.Settings, error) {
	merged, err := agent.MergeSettings(agent.FromAPI(info.Defaults), parsed.settings, agent.SettingLimits, info.Options.Tools)
	if err != nil {
		return agent.Settings{}, err
	}
	return merged, nil
}

func environment(parsed args, baseURL string) eval.Environment {
	return eval.Environment{Settings: parsed.settings, BaseURL: baseURL, TestdataDir: testdataDir}
}

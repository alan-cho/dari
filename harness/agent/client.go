package agent

import (
	"dari/harness/config"
	"dari/harness/tools"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	modelEnv     = "MODEL"
	maxTokensEnv = "MAX_TOKENS"
	strategyEnv  = "STRATEGY"
)

type Client struct {
	api       anthropic.Client
	model     string
	maxTokens int64
	strategy  Strategy
	tools     tools.Config
}

func CreateClient() (Client, error) {
	model, err := config.Require(modelEnv)
	if err != nil {
		return Client{}, err
	}
	maxTokens, err := config.RequirePositiveInt(maxTokensEnv)
	if err != nil {
		return Client{}, err
	}
	strategy, err := config.RequireOneOf(strategyEnv, StrategyNames())
	if err != nil {
		return Client{}, err
	}
	toolConfig, err := tools.Load()
	if err != nil {
		return Client{}, err
	}
	if tools.UsesBroker(toolConfig.Enabled) {
		toolConfig.Settings.Market, err = tools.LoadMarket(toolConfig.Settings.Workspace)
		if err != nil {
			return Client{}, err
		}
	}
	return Client{api: anthropic.NewClient(), model: model, maxTokens: maxTokens, strategy: Strategy(strategy), tools: toolConfig}, nil
}

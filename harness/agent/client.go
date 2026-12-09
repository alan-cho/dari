package agent

import (
	"dari/harness/api"
	"dari/harness/market"
	"dari/harness/tools"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

type Client struct {
	api     anthropic.Client
	startup tools.Startup
}

type session struct {
	client   Client
	settings Settings
	tools    tools.Config
}

func NewClient(startup tools.Startup) Client {
	return Client{api: anthropic.NewClient(), startup: startup}
}

func (c Client) Defaults() Settings {
	return DefaultSettings(c.startup.Availability().Available())
}

func (c Client) Merge(request api.Settings) (Settings, error) {
	return MergeSettings(c.Defaults(), request, SettingLimits, c.startup.Availability().Available())
}

func (c Client) Info() api.SettingsInfo {
	return api.SettingsInfo{
		Defaults: c.Defaults().API(),
		Limits:   LimitsAPI(SettingLimits),
		Options:  api.SettingOptions{Strategy: StrategyNames(), Thinking: ThinkingNames(), Tools: c.startup.Availability().Available()},
		Broker:   market.Name(c.startup.Broker),
	}
}

func newSession(client Client, settings Settings) session {
	runtime := tools.Runtime{
		Enabled: settings.Tools, MaxTurns: settings.MaxTurns, BashTimeoutS: settings.BashTimeoutS, OutputMax: settings.ToolOutputMax,
		MaxBarRows: settings.MaxBarRows, MaxOrderNotional: settings.MaxOrderNotional, Model: settings.Model, Strategy: string(settings.Strategy),
	}
	return session{client: client, settings: settings, tools: tools.NewConfig(client.startup, runtime)}
}

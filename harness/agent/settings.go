package agent

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/tools"
)

const DefaultModel = "llama3.2:3b"

type Settings struct {
	Model            string
	MaxTokens        int64
	Strategy         Strategy
	Thinking         Thinking
	Tools            []string
	MaxTurns         int64
	BashTimeoutS     int64
	ToolOutputMax    int64
	MaxBarRows       int64
	MaxOrderNotional int64
}

type limit struct {
	name  string
	value int64
	max   int64
}

var SettingLimits = Settings{
	MaxTokens:        32768,
	MaxTurns:         100,
	BashTimeoutS:     3600,
	ToolOutputMax:    200000,
	MaxBarRows:       100000,
	MaxOrderNotional: 100000,
}

func DefaultSettings(available []string) Settings {
	return Settings{
		Model:            DefaultModel,
		MaxTokens:        4096,
		Strategy:         Single,
		Thinking:         ThinkingAuto,
		Tools:            slices.Clone(available),
		MaxTurns:         20,
		BashTimeoutS:     120,
		ToolOutputMax:    20000,
		MaxBarRows:       10000,
		MaxOrderNotional: 1000,
	}
}

func MergeSettings(defaults Settings, request api.Settings, limits Settings, available []string) (Settings, error) {
	merged := overlay(defaults, request)
	if strings.TrimSpace(merged.Model) == "" {
		return Settings{}, herrors.New(herrors.BadRequest, errors.New("model must not be empty"))
	}
	if !slices.Contains(StrategyNames(), string(merged.Strategy)) {
		return Settings{}, herrors.New(herrors.BadRequest, fmt.Errorf("strategy %q must be one of %v", merged.Strategy, StrategyNames()))
	}
	if !slices.Contains(ThinkingNames(), string(merged.Thinking)) {
		return Settings{}, herrors.New(herrors.BadRequest, fmt.Errorf("thinking %q must be one of %v", merged.Thinking, ThinkingNames()))
	}
	for _, bound := range bounds(merged, limits) {
		if bound.value < 1 || bound.value > bound.max {
			return Settings{}, herrors.New(herrors.BadRequest, fmt.Errorf("%s %d must be between 1 and %d", bound.name, bound.value, bound.max))
		}
	}
	if err := checkTools(merged.Tools, available); err != nil {
		return Settings{}, err
	}
	return merged, nil
}

func overlay(defaults Settings, request api.Settings) Settings {
	merged := defaults
	merged.Tools = slices.Clone(defaults.Tools)
	if request.Model != nil {
		merged.Model = *request.Model
	}
	if request.MaxTokens != nil {
		merged.MaxTokens = *request.MaxTokens
	}
	if request.Strategy != nil {
		merged.Strategy = Strategy(*request.Strategy)
	}
	if request.Thinking != nil {
		merged.Thinking = Thinking(*request.Thinking)
	}
	if request.Tools != nil {
		merged.Tools = slices.Clone(*request.Tools)
	}
	for _, field := range []struct {
		target *int64
		value  *int64
	}{
		{&merged.MaxTurns, request.MaxTurns},
		{&merged.BashTimeoutS, request.BashTimeoutS},
		{&merged.ToolOutputMax, request.ToolOutputMax},
		{&merged.MaxBarRows, request.MaxBarRows},
		{&merged.MaxOrderNotional, request.MaxOrderNotional},
	} {
		if field.value != nil {
			*field.target = *field.value
		}
	}
	return merged
}

func bounds(settings Settings, limits Settings) []limit {
	return []limit{
		{"maxTokens", settings.MaxTokens, limits.MaxTokens},
		{"maxTurns", settings.MaxTurns, limits.MaxTurns},
		{"bashTimeoutS", settings.BashTimeoutS, limits.BashTimeoutS},
		{"toolOutputMax", settings.ToolOutputMax, limits.ToolOutputMax},
		{"maxBarRows", settings.MaxBarRows, limits.MaxBarRows},
		{"maxOrderNotional", settings.MaxOrderNotional, limits.MaxOrderNotional},
	}
}

func checkTools(requested []string, available []string) error {
	for _, name := range requested {
		if !slices.Contains(tools.Names(), name) {
			return herrors.New(herrors.BadRequest, fmt.Errorf("tool %q must be one of %v", name, tools.Names()))
		}
		if !slices.Contains(available, name) {
			return herrors.New(herrors.ToolUnavailable, fmt.Errorf("tool %q cannot run on this server; available: %v", name, available))
		}
	}
	return nil
}

func (s Settings) API() api.Settings {
	model, strategy, thinking, toolNames := s.Model, string(s.Strategy), string(s.Thinking), slices.Clone(s.Tools)
	if toolNames == nil {
		toolNames = []string{}
	}
	return api.Settings{
		Model: &model, MaxTokens: &s.MaxTokens, Strategy: &strategy, Thinking: &thinking, Tools: &toolNames,
		MaxTurns: &s.MaxTurns, BashTimeoutS: &s.BashTimeoutS, ToolOutputMax: &s.ToolOutputMax,
		MaxBarRows: &s.MaxBarRows, MaxOrderNotional: &s.MaxOrderNotional,
	}
}

func LimitsAPI(limits Settings) map[string]int64 {
	named := map[string]int64{}
	for _, bound := range bounds(Settings{}, limits) {
		named[bound.name] = bound.max
	}
	return named
}

func FromAPI(settings api.Settings) Settings {
	return overlay(Settings{}, settings)
}

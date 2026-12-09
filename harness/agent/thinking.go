package agent

import "github.com/anthropics/anthropic-sdk-go/v2"

type Thinking string

const (
	ThinkingAuto Thinking = "auto"
	ThinkingOn   Thinking = "on"
	ThinkingOff  Thinking = "off"
)

func ThinkingNames() []string {
	return []string{string(ThinkingAuto), string(ThinkingOn), string(ThinkingOff)}
}

func thinkingParam(thinking Thinking) anthropic.ThinkingConfigParamUnion {
	switch thinking {
	case ThinkingOn:
		return anthropic.ThinkingConfigParamUnion{OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{}}
	case ThinkingOff:
		return anthropic.ThinkingConfigParamUnion{OfDisabled: &anthropic.ThinkingConfigDisabledParam{}}
	default:
		return anthropic.ThinkingConfigParamUnion{}
	}
}

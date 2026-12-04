package agent

import (
	"context"
	"fmt"
	"slices"

	"dari/harness/api"
	herrors "dari/harness/errors"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func Send(ctx context.Context, client Client, transcript []api.Message, input string) ([]api.Message, string, api.Usage, error) {
	request := append(slices.Clone(transcript), userMessage(input))
	messages, usage, err := strategies[client.strategy](ctx, client, request)
	if err != nil {
		return transcript, "", api.Usage{}, err
	}
	return messages, messages[len(messages)-1].Text(), usage, nil
}

func complete(ctx context.Context, client Client, system string, messages []api.Message) (string, api.Usage, error) {
	message, err := client.api.Messages.New(ctx, newParams(client, system, toParams(messages)))
	if err != nil {
		return "", api.Usage{}, herrors.New(herrors.APIRequest, err)
	}
	if err := checkStopReason(message.StopReason); err != nil {
		return "", api.Usage{}, err
	}
	return fromResponse(message).Text(), usageFrom(message.Usage), nil
}

func newParams(client Client, system string, messages []anthropic.MessageParam) anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     client.model,
		MaxTokens: client.maxTokens,
		Messages:  messages,
	}
	if system != "" {
		params.System = []anthropic.TextBlockParam{{Text: system}}
	}
	return params
}

func checkStopReason(reason anthropic.StopReason) error {
	switch reason {
	case anthropic.StopReasonEndTurn, anthropic.StopReasonStopSequence:
		return nil
	case anthropic.StopReasonMaxTokens:
		return herrors.New(herrors.Truncated, nil)
	case anthropic.StopReasonToolUse:
		return herrors.New(herrors.UnsupportedToolUse, nil)
	case anthropic.StopReasonRefusal:
		return herrors.New(herrors.Refused, nil)
	default:
		return herrors.New(herrors.UnexpectedStop, fmt.Errorf("stop reason %q", reason))
	}
}

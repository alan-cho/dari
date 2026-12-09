package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/tools"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

type modelCall func(ctx context.Context, messages []api.Message) (api.Message, anthropic.StopReason, api.Usage, error)

type toolCall func(ctx context.Context, toolUse api.Block) api.Block

func loop(ctx context.Context, current session, system string, messages []api.Message) ([]api.Message, api.Usage, error) {
	return runLoop(ctx, current.tools.MaxTurns, callModel(current, system), callTool(current.tools), messages)
}

func runLoop(ctx context.Context, maxTurns int, call modelCall, execute toolCall, messages []api.Message) ([]api.Message, api.Usage, error) {
	var total api.Usage
	start := len(messages)
	for turn := 0; turn < maxTurns; turn++ {
		reply, stop, usage, err := call(ctx, messages)
		total = addUsage(total, usage)
		if err != nil {
			return messages, total, err
		}
		messages = append(messages, reply)
		finished, err := isFinished(stop)
		if err != nil {
			return messages, total, err
		}
		if finished && !hasVisibleOutput(messages[start:]) {
			return messages, total, herrors.New(herrors.EmptyReply, errors.New("if this model was trained without thinking, try /set thinking off"))
		}
		if finished {
			return messages, total, nil
		}
		results, err := runTools(ctx, execute, reply)
		if err != nil {
			return messages, total, err
		}
		messages = append(messages, results)
	}
	return messages, total, herrors.New(herrors.TurnLimit, fmt.Errorf("stopped after %d turns", maxTurns))
}

func hasVisibleOutput(added []api.Message) bool {
	return slices.ContainsFunc(added, func(message api.Message) bool { return len(message.Blocks) > 0 })
}

func runTools(ctx context.Context, execute toolCall, reply api.Message) (api.Message, error) {
	var results []api.Block
	for _, block := range reply.Blocks {
		if block.Type == api.ToolUse {
			results = append(results, execute(ctx, block))
		}
	}
	if len(results) == 0 {
		return api.Message{}, herrors.New(herrors.UnexpectedStop, fmt.Errorf("stop reason %q without a tool call", anthropic.StopReasonToolUse))
	}
	return api.Message{Role: api.User, Blocks: results}, nil
}

func isFinished(reason anthropic.StopReason) (bool, error) {
	switch reason {
	case anthropic.StopReasonEndTurn, anthropic.StopReasonStopSequence:
		return true, nil
	case anthropic.StopReasonToolUse:
		return false, nil
	case anthropic.StopReasonMaxTokens:
		return false, herrors.New(herrors.Truncated, nil)
	case anthropic.StopReasonRefusal:
		return false, herrors.New(herrors.Refused, nil)
	default:
		return false, herrors.New(herrors.UnexpectedStop, fmt.Errorf("stop reason %q", reason))
	}
}

func callModel(current session, system string) modelCall {
	return func(ctx context.Context, messages []api.Message) (api.Message, anthropic.StopReason, api.Usage, error) {
		message, err := current.client.api.Messages.New(ctx, newParams(current, system, toParams(messages)))
		if err != nil {
			return api.Message{}, "", api.Usage{}, herrors.New(herrors.APIRequest, err)
		}
		return fromResponse(message), message.StopReason, usageFrom(message.Usage), nil
	}
}

func callTool(config tools.Config) toolCall {
	return func(ctx context.Context, toolUse api.Block) api.Block {
		result := tools.Run(ctx, config.Settings, config.Enabled, toolUse.Name, tools.Call{ID: toolUse.ID, Input: toolUse.Input})
		return api.Block{Type: api.ToolResult, ToolUseID: toolUse.ID, Content: result.Content, IsError: result.IsError}
	}
}

func newParams(current session, system string, messages []anthropic.MessageParam) anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     current.settings.Model,
		MaxTokens: current.settings.MaxTokens,
		Messages:  messages,
		Tools:     tools.Definitions(current.tools.Settings, current.tools.Enabled),
		Thinking:  thinkingParam(current.settings.Thinking),
	}
	if system != "" {
		params.System = []anthropic.TextBlockParam{{Text: system}}
	}
	return params
}

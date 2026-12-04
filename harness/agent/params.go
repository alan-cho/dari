package agent

import (
	"dari/harness/api"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

func toParams(messages []api.Message) []anthropic.MessageParam {
	params := make([]anthropic.MessageParam, 0, len(messages))
	for _, message := range messages {
		params = append(params, toParam(message))
	}
	return params
}

func toParam(message api.Message) anthropic.MessageParam {
	blocks := make([]anthropic.ContentBlockParamUnion, 0, len(message.Blocks))
	for _, block := range message.Blocks {
		blocks = append(blocks, toBlockParam(block))
	}
	if message.Role == api.Assistant {
		return anthropic.NewAssistantMessage(blocks...)
	}
	return anthropic.NewUserMessage(blocks...)
}

func toBlockParam(block api.Block) anthropic.ContentBlockParamUnion {
	switch block.Type {
	case api.ToolUse:
		return anthropic.NewToolUseBlock(block.ID, block.Input, block.Name)
	case api.ToolResult:
		return anthropic.NewToolResultBlock(block.ToolUseID, block.Content, block.IsError)
	default:
		return anthropic.NewTextBlock(block.Text)
	}
}

func fromResponse(message *anthropic.Message) api.Message {
	blocks := []api.Block{}
	for _, content := range message.Content {
		switch block := content.AsAny().(type) {
		case anthropic.TextBlock:
			if block.Text != "" {
				blocks = append(blocks, api.Block{Type: api.Text, Text: block.Text})
			}
		case anthropic.ToolUseBlock:
			blocks = append(blocks, api.Block{Type: api.ToolUse, ID: block.ID, Name: block.Name, Input: block.Input})
		}
	}
	return api.Message{Role: api.Assistant, Blocks: blocks}
}

package eval

import (
	"testing"

	"dari/harness/api"
)

func TestCountTurns(t *testing.T) {
	messages := []api.Message{
		api.TextMessage(api.User, "solve"),
		{Role: api.Assistant, Blocks: []api.Block{
			{Type: api.ToolUse, ID: "a", Name: "bash"},
			{Type: api.ToolUse, ID: "b", Name: "bash"},
		}},
		{Role: api.User, Blocks: []api.Block{
			{Type: api.ToolResult, ToolUseID: "a"},
			{Type: api.ToolResult, ToolUseID: "b"},
		}},
		api.TextMessage(api.Assistant, "done"),
	}
	turns, toolCalls := countTurns(messages)
	if turns != 2 || toolCalls != 2 {
		t.Fatalf("turns = %d, toolCalls = %d; want 2, 2", turns, toolCalls)
	}
}

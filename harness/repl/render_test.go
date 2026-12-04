package repl

import (
	"slices"
	"testing"

	"dari/harness/api"
)

func TestToolLines(t *testing.T) {
	messages := []api.Message{
		api.TextMessage(api.User, "list files"),
		{Role: api.Assistant, Blocks: []api.Block{
			{Type: api.Text, Text: "checking"},
			{Type: api.ToolUse, ID: "a", Name: "bash", Input: []byte(`{"command":"ls -la"}`)},
			{Type: api.ToolUse, ID: "b", Name: "search", Input: []byte(`{"query":"x"}`)},
		}},
		{Role: api.User, Blocks: []api.Block{
			{Type: api.ToolResult, ToolUseID: "a", Content: "exit code: 0\nfile.txt"},
			{Type: api.ToolResult, ToolUseID: "b"},
		}},
		api.TextMessage(api.Assistant, "done"),
	}
	want := []string{"$ ls -la", `search {"query":"x"}`, "exit code: 0", emptyResult}
	if got := toolLines(messages); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

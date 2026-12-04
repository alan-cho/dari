package server

import (
	"testing"

	"dari/harness/api"
	herrors "dari/harness/errors"
)

func TestValidate(t *testing.T) {
	toolUse := api.Block{Type: api.ToolUse, ID: "call_1", Name: "bash", Input: []byte(`{}`)}
	toolResult := api.Block{Type: api.ToolResult, ToolUseID: "call_1", Content: "ok"}
	cases := []struct {
		name     string
		messages []api.Message
		valid    bool
	}{
		{"accepts a tool round trip", []api.Message{
			api.TextMessage(api.User, "list files"),
			{Role: api.Assistant, Blocks: []api.Block{{Type: api.Text, Text: "running"}, toolUse}},
			{Role: api.User, Blocks: []api.Block{toolResult}},
			api.TextMessage(api.Assistant, "done"),
		}, true},
		{"rejects an unknown role", []api.Message{{Role: "system", Blocks: []api.Block{{Type: api.Text, Text: "hi"}}}}, false},
		{"rejects a message without blocks", []api.Message{{Role: api.User}}, false},
		{"rejects an unknown block type", []api.Message{{Role: api.User, Blocks: []api.Block{{Type: "image"}}}}, false},
		{"rejects tool_use from the user", []api.Message{{Role: api.User, Blocks: []api.Block{toolUse}}}, false},
		{"rejects tool_result from the assistant", []api.Message{{Role: api.Assistant, Blocks: []api.Block{toolResult}}}, false},
		{"rejects tool_use without a name", []api.Message{{Role: api.Assistant, Blocks: []api.Block{{Type: api.ToolUse, ID: "call_1"}}}}, false},
		{"rejects tool_result without a tool_use_id", []api.Message{{Role: api.User, Blocks: []api.Block{{Type: api.ToolResult}}}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validate(api.SendRequest{Messages: c.messages, Input: "next"})
			if c.valid && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !c.valid && !herrors.HasCode(err, herrors.BadRequest) {
				t.Fatalf("expected %s, got %v", herrors.BadRequest, err)
			}
		})
	}
}

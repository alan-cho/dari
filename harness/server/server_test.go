package server

import (
	"errors"
	"strings"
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

func TestDecodeRejectsUnknownSettings(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		valid bool
	}{
		{"accepts known settings", `{"input":"hi","settings":{"maxTurns":5,"tools":[]}}`, true},
		{"rejects an unknown setting", `{"input":"hi","settings":{"turbo":true}}`, false},
		{"rejects a wrongly typed setting", `{"input":"hi","settings":{"maxTurns":"five"}}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := decode(strings.NewReader(c.body))
			if c.valid != (err == nil) || (!c.valid && !herrors.HasCode(err, herrors.BadRequest)) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestErrorResponseDetail(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		detail string
	}{
		{"explains a fixable request", herrors.New(herrors.BadRequest, errors.New("maxTurns 1000 must be between 1 and 100")), "maxTurns 1000 must be between 1 and 100"},
		{"names an unavailable tool", herrors.New(herrors.ToolUnavailable, errors.New("tool \"bars\" cannot run")), "tool \"bars\" cannot run"},
		{"suggests turning thinking off for an empty reply", herrors.New(herrors.EmptyReply, errors.New("try /set thinking off")), "try /set thinking off"},
		{"hides the cause of a server failure", herrors.New(herrors.APIRequest, errors.New("dial tcp 127.0.0.1:11434")), ""},
		{"hides an error without a harness code", errors.New("boom"), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, body := errorResponse(c.err); body.Detail != c.detail {
				t.Fatalf("detail = %q", body.Detail)
			}
		})
	}
}

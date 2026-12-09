package agent

import (
	"context"
	"testing"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/tools"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

type modelReply struct {
	message api.Message
	stop    anthropic.StopReason
}

func scripted(replies ...modelReply) modelCall {
	turn := 0
	return func(context.Context, []api.Message) (api.Message, anthropic.StopReason, api.Usage, error) {
		reply := replies[turn]
		turn++
		return reply.message, reply.stop, api.Usage{Prompt: 10, Output: 1}, nil
	}
}

func echoTool(_ context.Context, toolUse api.Block) api.Block {
	return api.Block{Type: api.ToolResult, ToolUseID: toolUse.ID, Content: toolUse.Name}
}

func toolUseReply(ids ...string) modelReply {
	blocks := []api.Block{{Type: api.Text, Text: "checking"}}
	for _, id := range ids {
		blocks = append(blocks, api.Block{Type: api.ToolUse, ID: id, Name: "bash"})
	}
	return modelReply{api.Message{Role: api.Assistant, Blocks: blocks}, anthropic.StopReasonToolUse}
}

func textReply(text string, stop anthropic.StopReason) modelReply {
	return modelReply{api.TextMessage(api.Assistant, text), stop}
}

func TestRunLoop(t *testing.T) {
	request := []api.Message{api.TextMessage(api.User, "go")}

	t.Run("feeds every tool result back until the model ends its turn", func(t *testing.T) {
		call := scripted(toolUseReply("a", "b"), toolUseReply("c"), textReply("done", anthropic.StopReasonEndTurn))
		messages, usage, err := runLoop(context.Background(), 5, call, echoTool, request)
		if err != nil {
			t.Fatal(err)
		}
		if len(messages) != 6 || messages[5].Text() != "done" {
			t.Fatalf("unexpected transcript %+v", messages)
		}
		results := messages[2].Blocks
		if messages[2].Role != api.User || len(results) != 2 || results[0].ToolUseID != "a" || results[1].ToolUseID != "b" {
			t.Fatalf("tool results do not answer each tool_use: %+v", messages[2])
		}
		if usage != (api.Usage{Prompt: 30, Output: 3}) {
			t.Fatalf("usage not summed across turns: %+v", usage)
		}
	})

	t.Run("stops with a turn limit error and keeps the transcript", func(t *testing.T) {
		call := scripted(toolUseReply("a"), toolUseReply("b"), textReply("late", anthropic.StopReasonEndTurn))
		messages, _, err := runLoop(context.Background(), 2, call, echoTool, request)
		if !herrors.HasCode(err, herrors.TurnLimit) {
			t.Fatalf("expected %s, got %v", herrors.TurnLimit, err)
		}
		if len(messages) != 5 {
			t.Fatalf("expected transcript so far, got %d messages", len(messages))
		}
	})

	t.Run("finishes on the last allowed turn", func(t *testing.T) {
		call := scripted(toolUseReply("a"), textReply("done", anthropic.StopReasonEndTurn))
		if _, _, err := runLoop(context.Background(), 2, call, echoTool, request); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("fails when the model ends its turn with nothing visible", func(t *testing.T) {
		call := scripted(modelReply{api.Message{Role: api.Assistant, Blocks: []api.Block{}}, anthropic.StopReasonEndTurn})
		_, _, err := runLoop(context.Background(), 5, call, echoTool, request)
		if !herrors.HasCode(err, herrors.EmptyReply) {
			t.Fatalf("expected %s, got %v", herrors.EmptyReply, err)
		}
	})

	t.Run("succeeds with an empty final message after running tools", func(t *testing.T) {
		toolOnly := modelReply{api.Message{Role: api.Assistant, Blocks: []api.Block{{Type: api.ToolUse, ID: "a", Name: "bash"}}}, anthropic.StopReasonToolUse}
		empty := modelReply{api.Message{Role: api.Assistant, Blocks: []api.Block{}}, anthropic.StopReasonEndTurn}
		if _, _, err := runLoop(context.Background(), 5, scripted(toolOnly, empty), echoTool, request); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ignores earlier assistant messages when judging this reply", func(t *testing.T) {
		history := append([]api.Message{api.TextMessage(api.Assistant, "earlier answer")}, request...)
		empty := modelReply{api.Message{Role: api.Assistant, Blocks: []api.Block{}}, anthropic.StopReasonEndTurn}
		_, _, err := runLoop(context.Background(), 5, scripted(empty), echoTool, history)
		if !herrors.HasCode(err, herrors.EmptyReply) {
			t.Fatalf("expected %s, got %v", herrors.EmptyReply, err)
		}
	})

	t.Run("fails when tool_use stop carries no tool call", func(t *testing.T) {
		call := scripted(textReply("hmm", anthropic.StopReasonToolUse))
		_, _, err := runLoop(context.Background(), 5, call, echoTool, request)
		if !herrors.HasCode(err, herrors.UnexpectedStop) {
			t.Fatalf("expected %s, got %v", herrors.UnexpectedStop, err)
		}
	})
}

func TestIsFinished(t *testing.T) {
	cases := []struct {
		name     string
		reason   anthropic.StopReason
		finished bool
		code     herrors.Code
	}{
		{"finishes on end_turn", anthropic.StopReasonEndTurn, true, ""},
		{"finishes on a stop sequence", anthropic.StopReasonStopSequence, true, ""},
		{"continues on tool_use", anthropic.StopReasonToolUse, false, ""},
		{"fails on max_tokens", anthropic.StopReasonMaxTokens, false, herrors.Truncated},
		{"fails on refusal", anthropic.StopReasonRefusal, false, herrors.Refused},
		{"fails on an unknown reason", "pause_turn", false, herrors.UnexpectedStop},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			finished, err := isFinished(c.reason)
			if finished != c.finished {
				t.Fatalf("finished = %v, want %v", finished, c.finished)
			}
			if c.code == "" && err != nil || c.code != "" && !herrors.HasCode(err, c.code) {
				t.Fatalf("err = %v, want code %q", err, c.code)
			}
		})
	}
}

func TestCallToolAnswersTheToolUse(t *testing.T) {
	result := callTool(tools.Config{})(context.Background(), api.Block{Type: api.ToolUse, ID: "call_1", Name: "missing"})
	if result.Type != api.ToolResult || result.ToolUseID != "call_1" || !result.IsError {
		t.Fatalf("unexpected result %+v", result)
	}
}

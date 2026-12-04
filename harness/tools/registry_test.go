package tools

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRun(t *testing.T) {
	registry["echo"] = tool{run: func(_ context.Context, _ Settings, call Call) Result {
		return Result{Content: string(call.Input)}
	}}
	t.Cleanup(func() { delete(registry, "echo") })
	cases := []struct {
		name    string
		enabled []string
		tool    string
		isError bool
	}{
		{"runs an enabled tool", []string{"echo"}, "echo", false},
		{"refuses a registered tool that is not enabled", nil, "echo", true},
		{"refuses an unknown tool", []string{"echo"}, "missing", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := Run(context.Background(), Settings{}, c.enabled, c.tool, Call{Input: json.RawMessage(`{}`)})
			if result.IsError != c.isError {
				t.Fatalf("IsError = %v, want %v (%s)", result.IsError, c.isError, result.Content)
			}
		})
	}
}

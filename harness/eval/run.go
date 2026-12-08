package eval

import (
	"context"
	"time"

	"dari/harness/api"
)

type Result struct {
	Suite      Suite         `json:"suite"`
	ID         string        `json:"id"`
	Status     Status        `json:"status"`
	Reply      string        `json:"reply"`
	Messages   []api.Message `json:"messages"`
	Usage      api.Usage     `json:"usage"`
	Turns      int           `json:"turns"`
	ToolCalls  int           `json:"toolCalls"`
	DurationMs int64         `json:"durationMs"`
	Error      string        `json:"error,omitempty"`
}

type Environment struct {
	Settings    api.Settings
	BaseURL     string
	TestdataDir string
}

func Evaluate(ctx context.Context, env Environment, c Case) Result {
	result := Result{Suite: c.Suite, ID: c.ID}
	started := time.Now()
	response, sendErr := api.Send(ctx, env.BaseURL, api.SendRequest{Input: Prompt(c), Settings: env.Settings})
	result.DurationMs = time.Since(started).Milliseconds()
	if sendErr != nil {
		result.Status, result.Error = RequestFailed, sendErr.Error()
		return result
	}
	result.Reply = response.Reply
	result.Messages = response.Messages
	result.Usage = response.Usage
	result.Turns, result.ToolCalls = countTurns(response.Messages)
	status, err := Grade(ctx, c, response.Reply, env.TestdataDir)
	result.Status = status
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

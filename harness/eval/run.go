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

func Evaluate(ctx context.Context, baseURL string, testdataDir string, c Case) Result {
	result := Result{Suite: c.Suite, ID: c.ID}
	started := time.Now()
	response, err := api.Send(ctx, baseURL, api.SendRequest{Input: Prompt(c)})
	result.DurationMs = time.Since(started).Milliseconds()
	if err != nil {
		result.Status = RequestFailed
		result.Error = err.Error()
		return result
	}
	result.Reply = response.Reply
	result.Messages = response.Messages
	result.Usage = response.Usage
	result.Turns, result.ToolCalls = countTurns(response.Messages)
	result.Status, err = Grade(ctx, c, response.Reply, testdataDir)
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

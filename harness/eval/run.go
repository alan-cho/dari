package eval

import (
	"context"
	"time"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/tools"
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
	Settings     api.Settings
	BaseURL      string
	TestdataDir  string
	OrderLog     string
	ResetFixture bool
}

func Evaluate(ctx context.Context, env Environment, c Case) Result {
	result := Result{Suite: c.Suite, ID: c.ID}
	offset, err := prepareCase(ctx, env, c)
	if err != nil {
		result.Status, result.Error = GradeFailed, err.Error()
		return result
	}
	started := time.Now()
	response, sendErr := api.Send(ctx, env.BaseURL, api.SendRequest{Input: Prompt(c), Settings: env.Settings})
	result.DurationMs = time.Since(started).Milliseconds()
	if sendErr != nil {
		result.Error = sendErr.Error()
	}
	if sendErr != nil && c.Orders == nil {
		result.Status = RequestFailed
		return result
	}
	result.Reply = response.Reply
	result.Messages = response.Messages
	result.Usage = response.Usage
	result.Turns, result.ToolCalls = countTurns(response.Messages)
	orders, err := ordersSince(env, c, offset)
	if err != nil {
		result.Status, result.Error = GradeFailed, err.Error()
		return result
	}
	status, err := Grade(ctx, c, response.Reply, env.TestdataDir, orders)
	result.Status = status
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

func prepareCase(ctx context.Context, env Environment, c Case) (int64, error) {
	if c.Suite != Market {
		return 0, nil
	}
	if env.ResetFixture {
		if err := api.ResetFixture(ctx, env.BaseURL); err != nil {
			return 0, err
		}
	}
	if c.Orders == nil {
		return 0, nil
	}
	offset, err := OrderLogSize(env.OrderLog)
	if err != nil {
		return 0, herrors.New(herrors.GradeSetup, err)
	}
	return offset, nil
}

func ordersSince(env Environment, c Case, offset int64) ([]tools.OrderLogEntry, error) {
	if c.Orders == nil {
		return nil, nil
	}
	orders, err := ReadOrdersSince(env.OrderLog, offset)
	if err != nil {
		return nil, herrors.New(herrors.GradeSetup, err)
	}
	return orders, nil
}

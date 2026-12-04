package agent

import (
	"context"

	"dari/harness/api"
	"dari/harness/tools"
)

type Strategy string

const (
	Single         Strategy = "single"
	PlanThenAnswer Strategy = "plan"
)

const (
	planSystem   = "Do not give a final answer yet. Think through the request: restate what is being asked, reason through it step by step, and outline how you will answer."
	answerPrompt = "Using your reasoning above, now give your final answer. Follow any format the original request asked for."
)

type strategyFunc func(ctx context.Context, current session, request []api.Message) ([]api.Message, api.Usage, error)

var strategies = map[Strategy]strategyFunc{
	Single:         single,
	PlanThenAnswer: planThenAnswer,
}

func StrategyNames() []string {
	return []string{string(Single), string(PlanThenAnswer)}
}

func single(ctx context.Context, current session, request []api.Message) ([]api.Message, api.Usage, error) {
	return loop(ctx, current, "", request)
}

func planThenAnswer(ctx context.Context, current session, request []api.Message) ([]api.Message, api.Usage, error) {
	withPlan, planUsage, err := loop(ctx, withoutOrderTools(current), planSystem, request)
	if err != nil {
		return nil, api.Usage{}, err
	}
	answered, answerUsage, err := loop(ctx, current, "", append(withPlan, userMessage(answerPrompt)))
	if err != nil {
		return nil, api.Usage{}, err
	}
	return answered, addUsage(planUsage, answerUsage), nil
}

func withoutOrderTools(current session) session {
	current.tools.Enabled = tools.WithoutOrderTools(current.tools.Enabled)
	return current
}

func userMessage(text string) api.Message {
	return api.TextMessage(api.User, text)
}

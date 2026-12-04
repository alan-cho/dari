package agent

import (
	"context"

	"dari/harness/api"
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

type strategyFunc func(ctx context.Context, client Client, request []api.Message) ([]api.Message, api.Usage, error)

var strategies = map[Strategy]strategyFunc{
	Single:         single,
	PlanThenAnswer: planThenAnswer,
}

func StrategyNames() []string {
	return []string{string(Single), string(PlanThenAnswer)}
}

func single(ctx context.Context, client Client, request []api.Message) ([]api.Message, api.Usage, error) {
	reply, usage, err := complete(ctx, client, "", request)
	if err != nil {
		return nil, api.Usage{}, err
	}
	return append(request, assistantMessage(reply)), usage, nil
}

func planThenAnswer(ctx context.Context, client Client, request []api.Message) ([]api.Message, api.Usage, error) {
	plan, planUsage, err := complete(ctx, client, planSystem, request)
	if err != nil {
		return nil, api.Usage{}, err
	}
	withPlan := append(request, assistantMessage(plan), userMessage(answerPrompt))
	answer, answerUsage, err := complete(ctx, client, "", withPlan)
	if err != nil {
		return nil, api.Usage{}, err
	}
	return append(withPlan, assistantMessage(answer)), addUsage(planUsage, answerUsage), nil
}

func userMessage(text string) api.Message {
	return api.Message{Role: api.User, Text: text}
}

func assistantMessage(text string) api.Message {
	return api.Message{Role: api.Assistant, Text: text}
}

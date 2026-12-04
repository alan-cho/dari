package agent

import (
	"context"
	"slices"

	"dari/harness/api"
)

func Send(ctx context.Context, client Client, transcript []api.Message, input string) ([]api.Message, string, api.Usage, error) {
	request := append(slices.Clone(transcript), userMessage(input))
	messages, usage, err := strategies[client.strategy](ctx, client, request)
	if err != nil {
		return transcript, "", api.Usage{}, err
	}
	return messages, messages[len(messages)-1].Text(), usage, nil
}

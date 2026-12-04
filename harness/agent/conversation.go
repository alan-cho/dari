package agent

import (
	"context"
	"slices"

	"dari/harness/api"
)

func Send(ctx context.Context, client Client, settings Settings, transcript []api.Message, input string) ([]api.Message, string, api.Usage, error) {
	request := append(slices.Clone(transcript), userMessage(input))
	messages, usage, err := strategies[settings.Strategy](ctx, newSession(client, settings), request)
	if err != nil {
		return transcript, "", api.Usage{}, err
	}
	return messages, messages[len(messages)-1].Text(), usage, nil
}

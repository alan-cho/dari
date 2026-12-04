package repl

import (
	"context"
	"fmt"
	"os"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/repl/parser"
)

const prompt = "> "

func Run(ctx context.Context, baseURL string) error {
	scanner := parser.InitScanner()
	var transcript []api.Message
	var previousTotal int64
	current := overrides{}
	for {
		fmt.Print(prompt)
		input, err := parser.ParseInput(scanner)
		if herrors.HasCode(err, herrors.EndOfInput) {
			fmt.Println()
			return nil
		}
		if err != nil {
			return err
		}
		if input == "" {
			continue
		}

		if isCommand(input) {
			current = handleCommand(ctx, baseURL, input, current)
			continue
		}
		settings, err := toSettings(current)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		response, err := api.Send(ctx, baseURL, api.SendRequest{Messages: transcript, Input: input, Settings: settings})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		for _, line := range toolLines(response.Messages[len(transcript):]) {
			fmt.Println(line)
		}
		transcript = response.Messages
		fmt.Println(response.Reply)
		fmt.Println(formatUsage(messageInput(response.Usage, previousTotal), response.Usage.Output, total(response.Usage)))
		previousTotal = total(response.Usage)
	}
}

func handleCommand(ctx context.Context, baseURL string, input string, current overrides) overrides {
	info, err := api.GetSettings(ctx, baseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return current
	}
	next, lines, err := runCommand(input, current, info.Defaults)
	if err == nil {
		err = validate(ctx, baseURL, next)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return current
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	return next
}

func validate(ctx context.Context, baseURL string, next overrides) error {
	settings, err := toSettings(next)
	if err != nil {
		return err
	}
	_, err = api.ValidateSettings(ctx, baseURL, settings)
	return err
}

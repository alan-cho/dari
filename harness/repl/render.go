package repl

import (
	"encoding/json"
	"strings"

	"dari/harness/api"
)

const emptyResult = "(no output)"

func toolLines(messages []api.Message) []string {
	var lines []string
	for _, message := range messages {
		for _, block := range message.Blocks {
			switch block.Type {
			case api.ToolUse:
				lines = append(lines, toolUseLine(block))
			case api.ToolResult:
				lines = append(lines, toolResultLine(block))
			}
		}
	}
	return lines
}

func toolUseLine(block api.Block) string {
	var input struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(block.Input, &input) == nil && input.Command != "" {
		return "$ " + input.Command
	}
	return block.Name + " " + string(block.Input)
}

func toolResultLine(block api.Block) string {
	first, _, _ := strings.Cut(block.Content, "\n")
	if first == "" {
		return emptyResult
	}
	return first
}

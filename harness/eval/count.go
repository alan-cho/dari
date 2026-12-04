package eval

import "dari/harness/api"

func countTurns(messages []api.Message) (turns int, toolCalls int) {
	for _, message := range messages {
		if message.Role != api.Assistant {
			continue
		}
		turns++
		for _, block := range message.Blocks {
			if block.Type == api.ToolUse {
				toolCalls++
			}
		}
	}
	return turns, toolCalls
}

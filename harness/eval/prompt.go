package eval

import (
	"fmt"
	"strings"
)

const (
	letters           = "ABCDEFGHIJ"
	answerInstruction = "Think it through step by step, then end your reply with a final line of the form \"Answer: <%s>\"."
	marketContext     = "Market data may be available through your tools or as CSV files in the data directory of your workspace."
	codingInstruction = "Complete the following Go function. Use only the standard library. Reply with the complete function, including any imports it needs, in a single ```go code block."
)

func Prompt(c Case) string {
	switch c.Suite {
	case Knowledge:
		return c.Prompt + "\n\n" + formatChoices(c.Choices) + "\n\n" + fmt.Sprintf(answerInstruction, "letter")
	case Coding:
		return codingInstruction + "\n\n```go\n" + c.Prompt + "```"
	case Market:
		if c.Orders != nil {
			return c.Prompt + "\n\n" + marketContext
		}
		return c.Prompt + "\n\n" + marketContext + "\n\n" + fmt.Sprintf(answerInstruction, "number")
	default:
		return c.Prompt + "\n\n" + fmt.Sprintf(answerInstruction, "answer")
	}
}

func formatChoices(choices []string) string {
	lines := make([]string, len(choices))
	for index, choice := range choices {
		lines[index] = fmt.Sprintf("(%c) %s", letters[index], choice)
	}
	return strings.Join(lines, "\n")
}

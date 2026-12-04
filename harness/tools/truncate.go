package tools

import (
	"fmt"
	"unicode/utf8"
)

func truncateMiddle(output string, max int) string {
	if len(output) <= max {
		return output
	}
	head := runeStart(output, max/2)
	tail := runeStart(output, len(output)-(max-max/2))
	return fmt.Sprintf("%s\n[... %d bytes truncated ...]\n%s", output[:head], tail-head, output[tail:])
}

func runeStart(text string, index int) int {
	for index > 0 && !utf8.RuneStart(text[index]) {
		index--
	}
	return index
}

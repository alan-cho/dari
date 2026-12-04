package api

import "strings"

func TextMessage(role Role, text string) Message {
	return Message{Role: role, Blocks: []Block{{Type: Text, Text: text}}}
}

func (m Message) Text() string {
	var text strings.Builder
	for _, block := range m.Blocks {
		if block.Type == Text {
			text.WriteString(block.Text)
		}
	}
	return text.String()
}

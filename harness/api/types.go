package api

import (
	"encoding/json"

	herrors "dari/harness/errors"
)

type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

type BlockType string

const (
	Text       BlockType = "text"
	ToolUse    BlockType = "tool_use"
	ToolResult BlockType = "tool_result"
)

type Block struct {
	Type      BlockType       `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type Message struct {
	Role   Role    `json:"role"`
	Blocks []Block `json:"blocks"`
}

type SendRequest struct {
	Messages []Message `json:"messages"`
	Input    string    `json:"input"`
}

type Usage struct {
	Prompt int64 `json:"prompt"`
	Output int64 `json:"output"`
}

type SendResponse struct {
	Messages []Message `json:"messages"`
	Reply    string    `json:"reply"`
	Usage    Usage     `json:"usage"`
}

type ErrorResponse struct {
	Code        herrors.Code `json:"code"`
	Description string       `json:"description"`
}

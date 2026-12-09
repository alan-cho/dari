package api

import (
	"encoding/json"
	"time"

	herrors "dari/harness/errors"
	"dari/harness/market"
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

type Settings struct {
	Model            *string   `json:"model,omitempty"`
	MaxTokens        *int64    `json:"maxTokens,omitempty"`
	Strategy         *string   `json:"strategy,omitempty"`
	Thinking         *string   `json:"thinking,omitempty"`
	Tools            *[]string `json:"tools,omitempty"`
	MaxTurns         *int64    `json:"maxTurns,omitempty"`
	BashTimeoutS     *int64    `json:"bashTimeoutS,omitempty"`
	ToolOutputMax    *int64    `json:"toolOutputMax,omitempty"`
	MaxBarRows       *int64    `json:"maxBarRows,omitempty"`
	MaxOrderNotional *int64    `json:"maxOrderNotional,omitempty"`
}

type SettingOptions struct {
	Strategy []string `json:"strategy"`
	Thinking []string `json:"thinking"`
	Tools    []string `json:"tools"`
}

type SettingsInfo struct {
	Defaults Settings         `json:"defaults"`
	Limits   map[string]int64 `json:"limits"`
	Options  SettingOptions   `json:"options"`
	Broker   string           `json:"broker"`
}

type SendRequest struct {
	Messages []Message `json:"messages"`
	Input    string    `json:"input"`
	Settings Settings  `json:"settings"`
}

type Usage struct {
	Prompt int64 `json:"prompt"`
	Output int64 `json:"output"`
}

type SendResponse struct {
	Messages []Message `json:"messages"`
	Reply    string    `json:"reply"`
	Usage    Usage     `json:"usage"`
	Settings Settings  `json:"settings"`
}

type ErrorResponse struct {
	Code        herrors.Code `json:"code"`
	Description string       `json:"description"`
	Detail      string       `json:"detail,omitempty"`
}

type AssetsResponse struct {
	Assets    []market.Asset `json:"assets"`
	FetchedAt time.Time      `json:"fetched_at"`
	Stale     bool           `json:"stale"`
}

type BarsResponse struct {
	Symbol    string           `json:"symbol"`
	Timeframe market.Timeframe `json:"timeframe"`
	Start     time.Time        `json:"start"`
	End       time.Time        `json:"end"`
	Bars      []market.Bar     `json:"bars"`
	Truncated bool             `json:"truncated"`
	IEXFrom   *time.Time       `json:"iex_from,omitempty"`
}

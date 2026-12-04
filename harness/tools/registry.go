package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

type Settings struct {
	Workspace   string
	BashTimeout time.Duration
	OutputMax   int
	Market      MarketSettings
}

type Result struct {
	Content string
	IsError bool
}

type Call struct {
	ID    string
	Input json.RawMessage
}

type handler func(ctx context.Context, settings Settings, call Call) Result

type tool struct {
	definition func(settings Settings) anthropic.ToolParam
	run        handler
}

var registry = map[string]tool{
	bashName:        {definition: bashDefinition, run: runBash},
	barsName:        {definition: barsDefinition, run: runBars},
	quoteName:       {definition: quoteDefinition, run: runQuote},
	accountName:     {definition: accountDefinition, run: runAccount},
	placeOrderName:  {definition: placeOrderDefinition, run: runPlaceOrder},
	cancelOrderName: {definition: cancelOrderDefinition, run: runCancelOrder},
}

func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func Definitions(settings Settings, names []string) []anthropic.ToolUnionParam {
	definitions := make([]anthropic.ToolUnionParam, 0, len(names))
	for _, name := range names {
		definition := registry[name].definition(settings)
		definitions = append(definitions, anthropic.ToolUnionParam{OfTool: &definition})
	}
	return definitions
}

func Run(ctx context.Context, settings Settings, enabled []string, name string, call Call) Result {
	selected, ok := registry[name]
	if !ok || !slices.Contains(enabled, name) {
		return Result{Content: fmt.Sprintf("unknown tool %q", name), IsError: true}
	}
	return selected.run(ctx, settings, call)
}

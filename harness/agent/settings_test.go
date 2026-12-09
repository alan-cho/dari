package agent

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/tools"
)

func pointer[T any](value T) *T {
	return &value
}

func TestMergeSettings(t *testing.T) {
	everything := tools.Names()
	defaults := DefaultSettings(everything)
	cases := []struct {
		name      string
		request   api.Settings
		available []string
		code      herrors.Code
		check     func(Settings) bool
	}{
		{"uses every default when nothing is sent", api.Settings{}, everything, "", func(s Settings) bool {
			return s.Model == DefaultModel && s.MaxTurns == 20 && slices.Equal(s.Tools, tools.Names())
		}},
		{"keeps an explicit empty tool list", api.Settings{Tools: &[]string{}}, everything, "", func(s Settings) bool { return len(s.Tools) == 0 }},
		{"overrides only what is sent", api.Settings{Strategy: pointer("plan"), MaxOrderNotional: pointer(int64(5000))}, everything, "", func(s Settings) bool {
			return s.Strategy == PlanThenAnswer && s.MaxOrderNotional == 5000 && s.MaxTokens == 4096
		}},
		{"accepts a value at its ceiling", api.Settings{MaxTurns: pointer(int64(100))}, everything, "", func(s Settings) bool { return s.MaxTurns == 100 }},
		{"rejects a value above its ceiling", api.Settings{MaxBarRows: pointer(int64(100001))}, everything, herrors.BadRequest, nil},
		{"rejects zero", api.Settings{MaxTurns: pointer(int64(0))}, everything, herrors.BadRequest, nil},
		{"rejects an order cap above its ceiling", api.Settings{MaxOrderNotional: pointer(int64(100001))}, everything, herrors.BadRequest, nil},
		{"leaves thinking to the model by default", api.Settings{}, everything, "", func(s Settings) bool { return s.Thinking == ThinkingAuto }},
		{"accepts thinking off", api.Settings{Thinking: pointer("off")}, everything, "", func(s Settings) bool { return s.Thinking == ThinkingOff }},
		{"rejects an unknown thinking value", api.Settings{Thinking: pointer("maybe")}, everything, herrors.BadRequest, nil},
		{"rejects an unknown strategy", api.Settings{Strategy: pointer("guess")}, everything, herrors.BadRequest, nil},
		{"rejects an empty model", api.Settings{Model: pointer(" ")}, everything, herrors.BadRequest, nil},
		{"rejects an unknown tool", api.Settings{Tools: &[]string{"browser"}}, everything, herrors.BadRequest, nil},
		{"rejects a tool the server cannot run", api.Settings{Tools: &[]string{"place_order"}}, []string{"bash"}, herrors.ToolUnavailable, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			merged, err := MergeSettings(defaults, c.request, SettingLimits, c.available)
			if c.code != "" {
				if !herrors.HasCode(err, c.code) {
					t.Fatalf("err = %v, want %s", err, c.code)
				}
				return
			}
			if err != nil || !c.check(merged) {
				t.Fatalf("merged = %+v, err = %v", merged, err)
			}
		})
	}
}

func TestMergeSettingsDoesNotShareTheDefaultToolList(t *testing.T) {
	defaults := DefaultSettings([]string{"bash"})
	merged, _ := MergeSettings(defaults, api.Settings{}, SettingLimits, []string{"bash"})
	merged.Tools[0] = "changed"
	if defaults.Tools[0] != "bash" {
		t.Fatal("merged settings share the defaults' tool list")
	}
}

func TestSettingsRoundTripThroughTheAPI(t *testing.T) {
	settings := DefaultSettings([]string{"bash", "bars"})
	settings.Strategy, settings.Thinking, settings.MaxOrderNotional = PlanThenAnswer, ThinkingOff, 2500
	if got := FromAPI(settings.API()); !slices.Equal(got.Tools, settings.Tools) || got.Strategy != settings.Strategy || got.Thinking != ThinkingOff || got.MaxOrderNotional != 2500 {
		t.Fatalf("got %+v", got)
	}
	if tools := *DefaultSettings(nil).API().Tools; tools == nil {
		t.Fatal("no tools must encode as an empty list, not null")
	}
}

func TestMakefilePullsTheDefaultModel(t *testing.T) {
	makefile, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?m)^DEFAULT_MODEL\s*:=\s*(\S+)$`).FindSubmatch(makefile)
	if match == nil || string(match[1]) != DefaultModel {
		t.Fatalf("Makefile DEFAULT_MODEL = %q, want %q", match, DefaultModel)
	}
}

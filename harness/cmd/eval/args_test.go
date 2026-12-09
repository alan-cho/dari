package main

import (
	"slices"
	"testing"

	"dari/harness/agent"
	"dari/harness/api"
	herrors "dari/harness/errors"
	"dari/harness/eval"
	"dari/harness/market"
	"dari/harness/tools"
)

func TestParseArgs(t *testing.T) {
	t.Run("sends an explicit empty tool list and leaves other settings to the server", func(t *testing.T) {
		parsed, err := parseArgs(nil)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.settings.Tools == nil || len(*parsed.settings.Tools) != 0 || parsed.settings.MaxTurns != nil || parsed.settings.Model != nil {
			t.Fatalf("settings = %+v", parsed.settings)
		}
		if !slices.Equal(parsed.suites, eval.DefaultSuites) {
			t.Fatalf("suites = %v", parsed.suites)
		}
	})
	t.Run("sets only the flags that were given", func(t *testing.T) {
		parsed, err := parseArgs([]string{"-tools", "bash, bars", "-max-turns", "10", "-strategy", "plan", "-thinking", "off", "-suites", "logic"})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(*parsed.settings.Tools, []string{"bash", "bars"}) || *parsed.settings.MaxTurns != 10 || *parsed.settings.Strategy != "plan" || *parsed.settings.Thinking != "off" || parsed.settings.BashTimeoutS != nil {
			t.Fatalf("settings = %+v", parsed.settings)
		}
		if !slices.Equal(parsed.suites, []eval.Suite{eval.Logic}) {
			t.Fatalf("suites = %v", parsed.suites)
		}
	})
	t.Run("rejects an unknown suite", func(t *testing.T) {
		if _, err := parseArgs([]string{"-suites", "poetry"}); !herrors.HasCode(err, herrors.BadRequest) {
			t.Fatalf("err = %v", err)
		}
	})
}

func serverInfo(broker string, available []string) api.SettingsInfo {
	return api.SettingsInfo{Defaults: agent.DefaultSettings(available).API(), Options: api.SettingOptions{Tools: available}, Broker: broker}
}

func TestPreflight(t *testing.T) {
	cases := []struct {
		name string
		info api.SettingsInfo
		argv []string
		code herrors.Code
	}{
		{"accepts the default suites against any broker", serverInfo(market.AlpacaBroker, tools.Names()), nil, ""},
		{"refuses a tool the server cannot run", serverInfo(market.NoBroker, []string{"bash"}), []string{"-tools", "bars"}, herrors.ToolUnavailable},
		{"refuses a setting above its ceiling", serverInfo(market.NoBroker, nil), []string{"-max-turns", "1000"}, herrors.BadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parsed, err := parseArgs(c.argv)
			if err != nil {
				t.Fatal(err)
			}
			_, err = preflight(c.info, parsed)
			if (c.code == "") != (err == nil) || (c.code != "" && !herrors.HasCode(err, c.code)) {
				t.Fatalf("err = %v, want %q", err, c.code)
			}
		})
	}
}

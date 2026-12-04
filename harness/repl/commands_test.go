package repl

import (
	"slices"
	"testing"

	"dari/harness/api"
)

func defaults() api.Settings {
	model, strategy, maxTurns, tools := "llama3.2:3b", "single", int64(20), []string{"bash", "bars"}
	return api.Settings{Model: &model, Strategy: &strategy, MaxTurns: &maxTurns, Tools: &tools}
}

func TestRunCommandSet(t *testing.T) {
	cases := []struct {
		name  string
		line  string
		check func(api.Settings) bool
	}{
		{"parses a number", "/set maxTurns 5", func(s api.Settings) bool { return s.MaxTurns != nil && *s.MaxTurns == 5 }},
		{"parses a comma list", "/set tools bash, quote", func(s api.Settings) bool { return slices.Equal(*s.Tools, []string{"bash", "quote"}) }},
		{"reads none as no tools", "/set tools none", func(s api.Settings) bool { return s.Tools != nil && len(*s.Tools) == 0 }},
		{"keeps a string with spaces", "/set model dari trader", func(s api.Settings) bool { return *s.Model == "dari trader" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, _, err := runCommand(c.line, overrides{}, defaults())
			if err != nil {
				t.Fatal(err)
			}
			settings, err := toSettings(next)
			if err != nil || !c.check(settings) {
				t.Fatalf("settings = %+v, err = %v", settings, err)
			}
		})
	}
}

func TestRunCommandRejects(t *testing.T) {
	for name, line := range map[string]string{
		"an unknown setting":      "/set turbo 1",
		"a number that is not":    "/set maxTurns many",
		"a reset of unknown keys": "/reset turbo",
	} {
		t.Run(name, func(t *testing.T) {
			current := overrides{"maxTurns": int64(5)}
			next, _, err := runCommand(line, current, defaults())
			if err == nil || len(next) != 1 {
				t.Fatalf("next = %v, err = %v", next, err)
			}
		})
	}
}

func TestRunCommandReset(t *testing.T) {
	current := overrides{"maxTurns": int64(5), "model": "x"}
	one, _, _ := runCommand("/reset maxTurns", current, defaults())
	all, _, _ := runCommand("/reset", current, defaults())
	if _, ok := one["maxTurns"]; ok || one["model"] != "x" || len(all) != 0 || len(current) != 2 {
		t.Fatalf("one = %v, all = %v, current = %v", one, all, current)
	}
}

func TestRunCommandShowsSettingsAndHelp(t *testing.T) {
	_, lines, _ := runCommand("/settings", overrides{"maxTurns": int64(5)}, defaults())
	if !slices.Contains(lines, "maxTurns: 5 (set)") || !slices.Contains(lines, "strategy: single") {
		t.Fatalf("lines = %v", lines)
	}
	_, help, err := runCommand("/sett", overrides{}, defaults())
	if err != nil || len(help) != 1 || help[0] != commandHelp {
		t.Fatalf("help = %v, err = %v", help, err)
	}
}

func TestRunCommandSetLeavesTheCurrentOverridesUnchanged(t *testing.T) {
	current := overrides{"model": "x"}
	next, _, err := runCommand("/set maxTurns 5", current, defaults())
	if err != nil || len(current) != 1 || len(next) != 2 {
		t.Fatalf("current = %v, next = %v, err = %v", current, next, err)
	}
}

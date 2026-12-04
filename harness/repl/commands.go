package repl

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"dari/harness/api"
)

const (
	settingsCommand = "/settings"
	setCommand      = "/set"
	resetCommand    = "/reset"
	noTools         = "none"
	commandHelp     = "commands: /settings, /set <key> <value>, /reset [key]"
)

type overrides map[string]any

func isCommand(line string) bool {
	return strings.HasPrefix(line, "/")
}

func runCommand(line string, current overrides, defaults api.Settings) (overrides, []string, error) {
	fields := strings.Fields(line)
	switch {
	case fields[0] == settingsCommand && len(fields) == 1:
		return current, formatSettings(defaults, current), nil
	case fields[0] == setCommand && len(fields) >= 3:
		next, err := set(current, defaults, fields[1], strings.Join(fields[2:], " "))
		return next, []string{fmt.Sprintf("%s: %s (set)", fields[1], formatValue(next[fields[1]]))}, err
	case fields[0] == resetCommand && len(fields) <= 2:
		next, err := reset(current, defaults, fields[1:])
		return next, []string{resetLine(fields[1:])}, err
	default:
		return current, []string{commandHelp}, nil
	}
}

func set(current overrides, defaults api.Settings, key string, raw string) (overrides, error) {
	fallback, ok := settingValues(defaults)[key]
	if !ok {
		return current, fmt.Errorf("unknown setting %q; settings: %s", key, strings.Join(slices.Sorted(maps.Keys(settingValues(defaults))), ", "))
	}
	value, err := parseValue(fallback, raw)
	if err != nil {
		return current, fmt.Errorf("%s: %w", key, err)
	}
	next := maps.Clone(current)
	next[key] = value
	return next, nil
}

func reset(current overrides, defaults api.Settings, keys []string) (overrides, error) {
	if len(keys) == 0 {
		return overrides{}, nil
	}
	if _, ok := settingValues(defaults)[keys[0]]; !ok {
		return current, fmt.Errorf("unknown setting %q", keys[0])
	}
	next := maps.Clone(current)
	delete(next, keys[0])
	return next, nil
}

func parseValue(fallback any, raw string) (any, error) {
	switch fallback.(type) {
	case float64:
		number, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a whole number", raw)
		}
		return number, nil
	case []any:
		if raw == noTools {
			return []string{}, nil
		}
		var items []string
		for _, item := range strings.Split(raw, ",") {
			if item = strings.TrimSpace(item); item != "" {
				items = append(items, item)
			}
		}
		return items, nil
	default:
		return raw, nil
	}
}

func settingValues(settings api.Settings) map[string]any {
	encoded, _ := json.Marshal(settings)
	values := map[string]any{}
	json.Unmarshal(encoded, &values)
	return values
}

func toSettings(current overrides) (api.Settings, error) {
	encoded, err := json.Marshal(current)
	if err != nil {
		return api.Settings{}, err
	}
	var settings api.Settings
	return settings, json.Unmarshal(encoded, &settings)
}

func formatSettings(defaults api.Settings, current overrides) []string {
	values := settingValues(defaults)
	lines := make([]string, 0, len(values))
	for _, key := range slices.Sorted(maps.Keys(values)) {
		value, marker := values[key], ""
		if override, ok := current[key]; ok {
			value, marker = override, " (set)"
		}
		lines = append(lines, fmt.Sprintf("%s: %s%s", key, formatValue(value), marker))
	}
	return lines
}

func formatValue(value any) string {
	encoded, _ := json.Marshal(value)
	return strings.Trim(string(encoded), `"`)
}

func resetLine(keys []string) string {
	if len(keys) == 0 {
		return "all settings reset to defaults"
	}
	return keys[0] + " reset to default"
}

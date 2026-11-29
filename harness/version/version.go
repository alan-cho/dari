package version

import (
	"errors"
	"runtime/debug"

	herrors "dari/harness/errors"
)

const (
	revisionKey = "vcs.revision"
	modifiedKey = "vcs.modified"
)

type Harness struct {
	Commit string `json:"commit"`
	Dirty  bool   `json:"dirty"`
}

func Read() (Harness, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return Harness{}, herrors.New(herrors.MissingVersion, errors.New("binary has no build info"))
	}
	return fromSettings(info.Settings)
}

func fromSettings(settings []debug.BuildSetting) (Harness, error) {
	values := make(map[string]string, len(settings))
	for _, setting := range settings {
		values[setting.Key] = setting.Value
	}
	commit := values[revisionKey]
	if commit == "" {
		return Harness{}, herrors.New(herrors.MissingVersion, errors.New("binary was not built with go build inside the git repository"))
	}
	return Harness{Commit: commit, Dirty: values[modifiedKey] == "true"}, nil
}

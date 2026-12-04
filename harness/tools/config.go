package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dari/harness/config"
	herrors "dari/harness/errors"
)

const (
	toolsEnv       = "TOOLS"
	workspaceEnv   = "WORKSPACE"
	maxTurnsEnv    = "MAX_TURNS"
	bashTimeoutEnv = "BASH_TIMEOUT"
	outputMaxEnv   = "TOOL_OUTPUT_MAX"
	textOnlyTurns  = 1
)

var OutputsDir = filepath.Join(".dari", "outputs")

type Config struct {
	Enabled  []string
	MaxTurns int
	Settings Settings
}

func Load() (Config, error) {
	enabled, err := config.OptionalList(toolsEnv, Names())
	if err != nil {
		return Config{}, err
	}
	if len(enabled) == 0 {
		return Config{MaxTurns: textOnlyTurns}, nil
	}
	workspace, err := config.Require(workspaceEnv)
	if err != nil {
		return Config{}, err
	}
	maxTurns, err := config.RequirePositiveInt(maxTurnsEnv)
	if err != nil {
		return Config{}, err
	}
	bashTimeout, err := config.RequirePositiveInt(bashTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	outputMax, err := config.RequirePositiveInt(outputMaxEnv)
	if err != nil {
		return Config{}, err
	}
	workspace, err = prepareWorkspace(workspace)
	if err != nil {
		return Config{}, err
	}
	settings := Settings{Workspace: workspace, BashTimeout: time.Duration(bashTimeout) * time.Second, OutputMax: int(outputMax)}
	return Config{Enabled: enabled, MaxTurns: int(maxTurns), Settings: settings}, nil
}

func prepareWorkspace(workspace string) (string, error) {
	absolute, err := filepath.Abs(workspace)
	if err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	if !info.IsDir() {
		return "", herrors.New(herrors.ToolSetup, &os.PathError{Op: "workspace", Path: absolute, Err: os.ErrInvalid})
	}
	serverDir, err := os.Getwd()
	if err != nil {
		return "", herrors.New(herrors.ToolSetup, err)
	}
	if containsPath(absolute, serverDir) {
		return "", herrors.New(herrors.ToolSetup, fmt.Errorf("workspace %s contains the server directory %s", absolute, serverDir))
	}
	for _, dir := range []string{OutputsDir, DataDir} {
		if err := os.MkdirAll(filepath.Join(absolute, dir), 0o755); err != nil {
			return "", herrors.New(herrors.ToolSetup, err)
		}
	}
	return absolute, nil
}

func containsPath(parent string, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

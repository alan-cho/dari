package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const (
	bashName      = "bash"
	pipeWaitDelay = 2 * time.Second
	spillIDBytes  = 8
)

type bashInput struct {
	Command  string  `json:"command"`
	TimeoutS *number `json:"timeout_s"`
}

type bashRequest struct {
	command string
	timeout time.Duration
}

type bashRun struct {
	output   []byte
	exitCode int
	timedOut bool
	err      error
}

func bashDefinition(settings Settings) anthropic.ToolParam {
	return anthropic.ToolParam{
		Name: bashName,
		Description: anthropic.String(fmt.Sprintf(
			"Run a command with `bash -c` in the workspace directory and return its exit code and combined stdout and stderr. "+
				"The command is killed after timeout_s seconds (default %d); set timeout_s for longer commands. "+
				"Long jobs can be detached with `nohup CMD > LOG 2>&1 &` and LOG read in a later call.",
			int(settings.BashTimeout.Seconds()))),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"command":   map[string]any{"type": "string", "description": "The bash command to run."},
				"timeout_s": map[string]any{"type": "integer", "minimum": 1, "description": "Seconds before the command is killed."},
			},
			Required: []string{"command"},
		},
	}
}

func runBash(ctx context.Context, settings Settings, input json.RawMessage) Result {
	request, err := parseBashInput(input, settings.BashTimeout)
	if err != nil {
		return Result{Content: err.Error(), IsError: true}
	}
	run := execute(ctx, settings.Workspace, request)
	spill := ""
	if len(run.output) > settings.OutputMax {
		spill = spillOutput(settings.Workspace, run.output)
	}
	return formatBashResult(run, request.timeout, settings.OutputMax, spill)
}

func parseBashInput(input json.RawMessage, defaultTimeout time.Duration) (bashRequest, error) {
	var parsed bashInput
	if err := json.Unmarshal(input, &parsed); err != nil {
		return bashRequest{}, fmt.Errorf("input is not valid JSON: %w", err)
	}
	if parsed.Command == "" {
		return bashRequest{}, errors.New("command is required")
	}
	if parsed.TimeoutS == nil {
		return bashRequest{command: parsed.Command, timeout: defaultTimeout}, nil
	}
	seconds, ok := parsed.TimeoutS.whole()
	if !ok || seconds < 1 {
		return bashRequest{}, errors.New("timeout_s must be a whole number of at least 1")
	}
	return bashRequest{command: parsed.Command, timeout: time.Duration(seconds) * time.Second}, nil
}

func formatBashResult(run bashRun, timeout time.Duration, outputMax int, spill string) Result {
	output := truncateMiddle(string(run.output), outputMax)
	if spill != "" {
		output += "\n[full output: " + spill + "]"
	}
	switch {
	case run.err != nil:
		return Result{Content: fmt.Sprintf("failed to run: %v\n%s", run.err, output), IsError: true}
	case run.timedOut:
		return Result{Content: fmt.Sprintf("timed out after %ds and was killed\n%s", int(timeout.Seconds()), output), IsError: true}
	default:
		return Result{Content: fmt.Sprintf("exit code: %d\n%s", run.exitCode, output), IsError: run.exitCode != 0}
	}
}

func execute(ctx context.Context, workspace string, request bashRequest) bashRun {
	ctx, cancel := context.WithTimeout(ctx, request.timeout)
	defer cancel()
	command := exec.CommandContext(ctx, "bash", "-c", request.command)
	command.Dir = workspace
	command.Env = scrubEnv(os.Environ())
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = pipeWaitDelay
	output, err := command.CombinedOutput()
	timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
	var exitErr *exec.ExitError
	if err == nil || errors.As(err, &exitErr) || errors.Is(err, exec.ErrWaitDelay) || timedOut {
		return bashRun{output: output, exitCode: command.ProcessState.ExitCode(), timedOut: timedOut}
	}
	return bashRun{output: output, err: err}
}

func spillOutput(workspace string, output []byte) string {
	id := make([]byte, spillIDBytes)
	if _, err := rand.Read(id); err != nil {
		return "not saved: " + err.Error()
	}
	path := filepath.Join(OutputsDir, hex.EncodeToString(id)+".log")
	if err := os.WriteFile(filepath.Join(workspace, path), output, 0o644); err != nil {
		return "not saved: " + err.Error()
	}
	return path
}

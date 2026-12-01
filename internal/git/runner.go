package git

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// CommandContext gives Git time to roll back its lock files when interrupted.
func CommandContext(ctx context.Context, args ...string) *exec.Cmd {
	// Background diff and status only need to read the index.
	if len(args) > 0 && (args[0] == "diff" || args[0] == "status") {
		args = append([]string{"--no-optional-locks"}, args...)
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	if runtime.GOOS != "windows" {
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

// realRunner executes system commands
type realRunner struct {
	debug  bool
	logger *zap.Logger
}

// NewRunnerWithLogger creates a new git command runner with logger
func NewRunnerWithLogger(debug bool, logger *zap.Logger) Runner {
	return &realRunner{
		debug:  debug,
		logger: logger,
	}
}

func (r *realRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	var cmd *exec.Cmd
	if name == "git" {
		cmd = CommandContext(ctx, args...)
	} else {
		cmd = exec.CommandContext(ctx, name, args...)
	}
	if r.debug && r.logger != nil {
		r.logger.Debug("Running command",
			zap.String("command", name),
			zap.Strings("args", args))
	}
	output, err := cmd.CombinedOutput()
	if r.debug && r.logger != nil {
		r.logger.Debug("Command output",
			zap.Int("output_length", len(output)),
			zap.Error(err),
			zap.String("output", func() string {
				if len(output) > 0 && len(output) < 1000 {
					return string(output)
				}
				return fmt.Sprintf("<%d bytes>", len(output))
			}()))
	}
	return string(output), err
}

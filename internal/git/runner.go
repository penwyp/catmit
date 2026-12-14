package git

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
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

// RunGit checks locks before starting a write so a recovery never replays
// commit hooks, creates a second tag, or pushes twice.
func RunGit(ctx context.Context, stdout, stderr io.Writer, args ...string) error {
	targets := lockTargets(ctx, args)
	for _, target := range targets {
		if err := recoverLock(ctx, target, 0); err != nil {
			return err
		}
	}
	if len(targets) > 0 {
		args = append([]string{"-c", "core.lockfilePid=true"}, args...)
	}
	cmd := CommandContext(ctx, args...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if err != nil && cmd.ProcessState != nil && !cmd.ProcessState.Exited() {
		for _, target := range targets {
			if cleanupErr := recoverLock(ctx, target, cmd.Process.Pid); cleanupErr != nil {
				fmt.Fprintf(os.Stderr, "catmit: %v\n", cleanupErr)
			}
		}
	}
	return err
}

func CombinedOutput(ctx context.Context, args ...string) ([]byte, error) {
	var buf bytes.Buffer
	err := RunGit(ctx, &buf, &buf, args...)
	return buf.Bytes(), err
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
	if r.debug && r.logger != nil {
		r.logger.Debug("Running command",
			zap.String("command", name),
			zap.Strings("args", args))
	}
	var output []byte
	var err error
	if name == "git" {
		output, err = CombinedOutput(ctx, args...)
		if err != nil && bytes.Contains(output, []byte(".lock")) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
		}
	} else {
		output, err = exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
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

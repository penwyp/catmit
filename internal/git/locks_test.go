package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGitWriteLocks(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	t.Setenv("GIT_WORK_TREE", repo)
	run := func(args ...string) {
		t.Helper()
		out, err := exec.Command("git", args...).CombinedOutput()
		require.NoError(t, err, "%s", out)
	}
	run("init", "-q", "-b", "main")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.invalid")
	require.NoError(t, os.WriteFile(filepath.Join(repo, "file"), []byte("test"), 0600))

	ctx := context.Background()
	runner := NewRunnerWithLogger(false, nil)
	index := filepath.Join(repo, ".git", "index")
	require.NoError(t, os.WriteFile(index+".lock", nil, 0600))
	_, err := runner.Run(ctx, "git", "add", "-A")
	require.ErrorContains(t, err, "index.lock")
	require.FileExists(t, index+".lock")
	require.NoError(t, os.WriteFile(index+"~pid.lock", []byte(fmt.Sprintf("pid %d\n", os.Getpid())), 0600))
	_, err = runner.Run(ctx, "git", "add", "-A")
	require.ErrorContains(t, err, fmt.Sprint(os.Getpid()))
	require.FileExists(t, index+".lock")

	// A reaped child provides a real dead PID without assuming a PID range.
	child := exec.Command("true")
	require.NoError(t, child.Run())
	for _, tc := range []struct {
		target string
		args   []string
	}{
		{"index", []string{"add", "-A"}},
		{"refs/heads/main", []string{"commit", "-m", "initial"}},
		{"refs/tags/v1.0.0", []string{"tag", "-a", "v1.0.0", "-m", "release"}},
	} {
		base := filepath.Join(repo, ".git", tc.target)
		require.NoError(t, os.WriteFile(base+".lock", nil, 0600))
		require.NoError(t, os.WriteFile(base+"~pid.lock", []byte(fmt.Sprintf("pid %d\n", child.Process.Pid)), 0600))
		out, err := runner.Run(ctx, "git", tc.args...)
		require.NoError(t, err, "%s", out)
		require.NoFileExists(t, base+".lock")
		require.NoFileExists(t, base+"~pid.lock")
	}
	run("rev-parse", "--verify", "refs/tags/v1.0.0")
}

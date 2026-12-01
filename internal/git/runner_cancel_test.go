package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCommandContextCancelReleasesIndexLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX signals and a shell filter")
	}
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	repo := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
	}
	runGit("init", "--quiet")
	runGit("config", "filter.pause.clean", `
		touch .git/filter-ready
		attempt=0
		while test ! -e .git/filter-release && test "$attempt" -lt 200; do
			sleep 0.05
			attempt=$((attempt + 1))
		done
		cat
		touch .git/filter-done
	`)
	require.NoError(t, os.WriteFile(filepath.Join(repo, ".gitattributes"), []byte("file.txt filter=pause\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repo, "file.txt"), []byte("content\n"), 0o644))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := CommandContext(ctx, "add", "-A")
	cmd.Dir = repo
	require.NoError(t, cmd.Start())
	var waitErr error
	exited := make(chan struct{})
	go func() {
		waitErr = cmd.Wait()
		close(exited)
	}()
	ready := filepath.Join(repo, ".git", "filter-ready")
	t.Cleanup(func() {
		require.NoError(t, os.WriteFile(filepath.Join(repo, ".git", "filter-release"), nil, 0o644))
		<-exited
		if _, err := os.Stat(ready); err == nil {
			require.Eventually(t, func() bool {
				_, err := os.Stat(filepath.Join(repo, ".git", "filter-done"))
				return err == nil
			}, 5*time.Second, 20*time.Millisecond)
		}
	})

	lock := filepath.Join(repo, ".git", "index.lock")
	require.Eventually(t, func() bool {
		_, err := os.Stat(ready)
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	require.FileExists(t, lock)
	cancel()
	<-exited
	require.Error(t, waitErr)
	require.NoFileExists(t, lock)
}

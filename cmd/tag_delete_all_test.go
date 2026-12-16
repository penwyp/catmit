package cmd

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTagDeleteAll(t *testing.T) {
	dir := t.TempDir()
	repo := filepath.Join(dir, "local")
	remote := filepath.Join(dir, "remote")
	git := func(args ...string) string {
		c := exec.Command("git", args...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	git("init", "--bare", remote)
	git("init", "-b", "main", repo)
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	t.Setenv("GIT_WORK_TREE", repo)
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.com")
	git("commit", "--allow-empty", "-m", "init")
	git("tag", "main")
	git("tag", "-a", "legacy/test", "-m", "test")
	git("remote", "add", "target", remote)
	git("push", "target", "refs/heads/main", "--tags")
	git("config", "remote.target.fetch", "+refs/tags/*:refs/tags/*")
	run := func(args ...string) (string, error) {
		cmd := newTagCommand()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"delete-all", "--remote", "target"}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	_, err := run()
	require.ErrorContains(t, err, "--force")
	out, err := run("--dry-run")
	require.NoError(t, err)
	require.Contains(t, out, "2 remote tags")
	require.Contains(t, out, "refs/tags/legacy/test")
	require.NotEmpty(t, git("ls-remote", "--tags", "target"))
	_, err = run("--force", "--jobs", "2")
	require.NoError(t, err)
	require.Empty(t, git("ls-remote", "--tags", "target"))
	require.Contains(t, git("ls-remote", "--heads", "target"), "refs/heads/main")
	require.ElementsMatch(t, []string{"main", "legacy/test"}, strings.Fields(git("tag")))
	_, err = run("--force")
	require.NoError(t, err)
}

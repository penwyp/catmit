package e2e

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommitScope(t *testing.T) {
	bin := buildBinary(t)
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return strings.TrimSuffix(string(out), "\n")
	}
	run := func(dir, url string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(bin, append([]string{"--push=false"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CATMIT_LLM_API_KEY=dummy", "CATMIT_LLM_API_URL="+url)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	write := func(dir, name, content string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0644))
	}

	t.Run("partial staging and untracked files", func(t *testing.T) {
		dir := initGitRepo(t)
		write(dir, "README.md", "staged-version")
		git(dir, "add", "README.md")
		write(dir, "README.md", "private-unstaged-version")
		write(dir, "private.txt", "untracked-content")
		write(dir, "other.txt", "tracked")
		git(dir, "add", "other.txt")
		git(dir, "commit", "-m", "chore: add other file", "--", "other.txt")
		write(dir, "other.txt", "private-other")
		before := git(dir, "status", "--porcelain")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil || !strings.Contains(string(body), "staged-version") || !strings.Contains(string(body), "fix README wording") {
				t.Errorf("missing staged content or seed: %s (%v)", body, err)
			}
			for _, excluded := range []string{"private-", "private.txt", "untracked-content", "other.txt", "ther.txt"} {
				if strings.Contains(string(body), excluded) {
					t.Errorf("unexpected worktree data in prompt: %s", excluded)
				}
			}
			_, _ = io.WriteString(w, "data:{\"choices\":[{\"delta\":{\"content\":\"docs: update readme\"}}]}\n\ndata: [DONE]")
		}))
		defer server.Close()
		out, err := run(dir, server.URL, "--dry-run", "fix", "README", "wording")
		require.NoError(t, err, out)
		require.Equal(t, "docs: update readme\n", out)
		require.Equal(t, before, git(dir, "status", "--porcelain"))
		out, err = run(dir, server.URL, "-y", "fix", "README", "wording")
		require.NoError(t, err, out)
		require.Equal(t, "staged-version", git(dir, "show", "HEAD:README.md"))
		require.Equal(t, "tracked", git(dir, "show", "HEAD:other.txt"))
		require.Equal(t, " M README.md\n M other.txt\n?? private.txt", git(dir, "status", "--porcelain"))
	})

	t.Run("first commit and disabled auto staging", func(t *testing.T) {
		dir := t.TempDir()
		git(dir, "init")
		git(dir, "config", "user.name", "Tester")
		git(dir, "config", "user.email", "test@example.invalid")
		write(dir, "new.txt", "initial content")
		out, err := run(dir, "http://127.0.0.1:1", "-y", "--stage-all=false")
		require.Error(t, err)
		require.Contains(t, out, "git add")
		require.Equal(t, "?? new.txt", git(dir, "status", "--porcelain"))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"feat: add initial file"}}]}`)
		}))
		defer server.Close()
		out, err = run(dir, server.URL, "-y")
		require.NoError(t, err, out)
		require.Equal(t, "initial content", git(dir, "show", "HEAD:new.txt"))
	})

	t.Run("index changes during generation", func(t *testing.T) {
		dir := initGitRepo(t)
		write(dir, "README.md", "change")
		write(dir, "extra.txt", "untracked")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := exec.Command("git", "-C", dir, "add", "README.md").Run(); err != nil {
				t.Error(err)
			}
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"docs: change readme"}}]}`)
		}))
		defer server.Close()
		out, err := run(dir, server.URL, "-y")
		require.Error(t, err)
		require.Contains(t, out, "rerun catmit")
		require.Equal(t, "M  README.md\n?? extra.txt", git(dir, "status", "--porcelain"))
		require.Equal(t, "chore: init", git(dir, "log", "-1", "--pretty=%s"))
	})

	t.Run("late untracked files and symlinks", func(t *testing.T) {
		dir := initGitRepo(t)
		secret := filepath.Join(t.TempDir(), "outside.txt")
		require.NoError(t, os.WriteFile(secret, []byte("outside-content"), 0600))
		require.NoError(t, os.Symlink(secret, filepath.Join(dir, "link")))
		write(dir, "a.txt", "expected-content")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil || strings.Contains(string(body), "outside-content") || !strings.Contains(string(body), "expected-content") {
				t.Errorf("unexpected link or file content in prompt: %s (%v)", body, err)
			}
			if err := os.WriteFile(filepath.Join(dir, "late.txt"), []byte("late"), 0644); err != nil {
				t.Error(err)
			}
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"feat: add file"}}]}`)
		}))
		defer server.Close()
		out, err := run(dir, server.URL, "-y")
		require.Error(t, err)
		require.Contains(t, out, "rerun catmit")
		require.Empty(t, git(dir, "diff", "--cached"))
		require.Equal(t, "chore: init", git(dir, "log", "-1", "--pretty=%s"))
	})

	t.Run("incomplete response never commits", func(t *testing.T) {
		dir := initGitRepo(t)
		write(dir, "README.md", "changed")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"docs: change readme"}}]}

data: {"error":{"message":"disconnected"}}
`)
		}))
		defer server.Close()
		out, err := run(dir, server.URL, "-y")
		require.Error(t, err)
		require.Contains(t, out, "error during streaming")
		require.Equal(t, " M README.md", git(dir, "status", "--porcelain"))
	})

	t.Run("excluded staged file does not expand scope", func(t *testing.T) {
		dir := initGitRepo(t)
		write(dir, "go.sum", "ignored")
		git(dir, "add", "go.sum")
		write(dir, "extra.txt", "private")
		out, err := run(dir, "http://127.0.0.1:1", "-y")
		require.Error(t, err)
		require.Contains(t, out, "excluded from analysis")
		require.Equal(t, "A  go.sum\n?? extra.txt", git(dir, "status", "--porcelain"))
	})
}

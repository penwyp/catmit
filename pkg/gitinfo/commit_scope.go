package gitinfo

import (
	"bytes"
	"context"
	"strings"

	"github.com/penwyp/catmit/internal/errors"
)

// CommitScope keeps the prompt and the eventual commit on the same side of
// the index. An ignored staged path must never trigger a worktree fallback.
type CommitScope struct {
	*Collector
	index    []byte
	worktree []byte
}

func (c *Collector) readIndexDiff(ctx context.Context) ([]byte, error) {
	// Include object IDs and modes, even for files excluded from prompts.
	// Bypass the cache so changes during generation/review are visible.
	raw, err := c.runner.Run(ctx, "git", "diff", "--cached", "--raw", "--no-abbrev", "--no-renames", "--no-ext-diff")
	if err != nil {
		return nil, errors.Wrap(errors.ErrTypeGit, "failed to inspect staged changes", err)
	}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		header, _, _ := bytes.Cut(line, []byte("\t"))
		if bytes.HasSuffix(header, []byte(" U")) {
			return nil, errors.New(errors.ErrTypeGit, "resolve merge conflicts before running catmit")
		}
	}
	return raw, nil
}

func (c *Collector) ForCommit(ctx context.Context, allowStageAll bool) (*CommitScope, error) {
	index, err := c.readIndexDiff(ctx)
	if err != nil {
		return nil, err
	}
	if len(index) == 0 && !allowStageAll {
		return nil, errors.Wrap(errors.ErrTypeGit, "no staged changes, run git add first or enable --stage-all", ErrNoDiff)
	}
	scope := &CommitScope{Collector: c, index: index}
	if scope.AutoStage() {
		scope.worktree, err = scope.worktreeStatus(ctx)
		if err != nil {
			return nil, err
		}
	}
	return scope, nil
}

func (s *CommitScope) AutoStage() bool { return len(s.index) == 0 }

// Include individual untracked paths so a file created inside an already
// untracked directory cannot silently join git add -A during review.
func (s *CommitScope) worktreeStatus(ctx context.Context) ([]byte, error) {
	status, err := s.runner.Run(ctx, "git", "status", "--porcelain", "-z", "--untracked-files=all")
	if err != nil {
		return nil, errors.Wrap(errors.ErrTypeGit, "failed to inspect working tree", err)
	}
	return status, nil
}

func (s *CommitScope) CheckIndex(ctx context.Context) error {
	current, err := s.readIndexDiff(ctx)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, s.index) {
		return errors.New(errors.ErrTypeGit, "the Git index changed during review, check git status and rerun catmit")
	}
	if s.AutoStage() {
		status, err := s.worktreeStatus(ctx)
		if err != nil {
			return err
		}
		if !bytes.Equal(status, s.worktree) {
			return errors.New(errors.ErrTypeGit, "working tree paths changed during review, check git status and rerun catmit")
		}
	}
	return nil
}

func (s *CommitScope) ComprehensiveDiff(ctx context.Context) (string, error) {
	if s.AutoStage() {
		return s.Collector.ComprehensiveDiff(ctx)
	}
	diff, err := s.StagedDiff(ctx)
	if err != nil {
		return "", err
	}
	diff = filterDiffByIgnoredFiles(diff)
	if strings.TrimSpace(diff) == "" {
		return "", errors.Wrap(errors.ErrTypeGit, "all staged files are excluded from analysis", ErrNoDiff)
	}
	return diff, nil
}

func (s *CommitScope) FileStatusSummary(ctx context.Context) (*FileStatusSummary, error) {
	summary, err := s.Collector.FileStatusSummary(ctx)
	if err != nil || s.AutoStage() {
		return summary, err
	}
	staged := summary.Files[:0]
	for _, file := range summary.Files {
		if file.IndexStatus == ' ' || file.IndexStatus == '?' || file.IndexStatus == '!' {
			continue
		}
		file.WorkStatus = ' '
		staged = append(staged, file)
	}
	summary.Files = staged
	return summary, nil
}

func (s *CommitScope) ChangedFiles(ctx context.Context) ([]string, error) {
	summary, err := s.FileStatusSummary(ctx)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(summary.Files))
	for _, file := range summary.Files {
		files = append(files, file.Path)
	}
	return files, nil
}

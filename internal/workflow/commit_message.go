package workflow

import (
	"context"
	"strings"
	"time"

	"github.com/penwyp/catmit/internal/app"
	"github.com/penwyp/catmit/internal/errors"
	tagging "github.com/penwyp/catmit/internal/tag"
	"github.com/penwyp/catmit/pkg/gitinfo"
	"go.uber.org/zap"
)

type CommitMessageOptions struct {
	Language string
	Timeout  int
	SeedText string
	Debug    bool
}

func GenerateCommitMessage(ctx context.Context, deps *app.Dependencies, opts CommitMessageOptions) (string, error) {
	scope, err := deps.GetCollector().ForCommit(ctx, true)
	if err != nil {
		return "", err
	}
	return generateForScope(ctx, deps, scope, opts)
}

func generateForScope(ctx context.Context, deps *app.Dependencies, col *gitinfo.CommitScope, opts CommitMessageOptions) (string, error) {
	diffText, err := col.ComprehensiveDiff(ctx)
	if err != nil {
		if errors.Is(err, gitinfo.ErrNoDiff) {
			if opts.Debug && deps.Logger != nil {
				deps.Logger.Debug("No staged, unstaged, or untracked changes detected")
			}
			return "", err
		}
		return "", errors.Wrap(errors.ErrTypeGit, "failed to collect git diff", err)
	}

	commits, err := col.RecentCommits(ctx, 10)
	if err != nil {
		return "", errors.Wrap(errors.ErrTypeGit, "failed to process diff", err)
	}

	builder := deps.GetPromptBuilder(opts.Language)
	systemPrompt := builder.BuildSystemPrompt()

	userPrompt, err := builder.BuildUserPromptWithBudget(ctx, col, opts.SeedText)
	if err != nil {
		if opts.Debug && deps.Logger != nil {
			deps.Logger.Debug("Smart prompt building failed, falling back to traditional method", zap.Error(err))
		}
		branch, _ := col.BranchName(ctx)
		files, _ := col.ChangedFiles(ctx)
		userPrompt = builder.BuildUserPrompt(opts.SeedText, diffText, commits, branch, files)
	}

	client := deps.GetClient()
	apiCtx, apiCancel := context.WithTimeout(ctx, time.Duration(opts.Timeout)*time.Second)
	defer apiCancel()

	contentChan, errChan := client.GetCommitMessageStream(apiCtx, systemPrompt, userPrompt)

	return readCommitStream(apiCtx, contentChan, errChan)
}

func readCommitStream(ctx context.Context, contentChan <-chan string, errChan <-chan error) (string, error) {
	// Providers may close content while a buffered error is still pending.
	// Never validate or commit a partial response in that case.
	var fullMessage strings.Builder
	for contentChan != nil || errChan != nil {
		select {
		case content, ok := <-contentChan:
			if !ok {
				contentChan = nil
				continue
			}
			fullMessage.WriteString(content)
		case err, ok := <-errChan:
			if !ok {
				errChan = nil
				continue
			}
			if err != nil {
				if errors.Is(err, errors.ErrLLMTimeout) || errors.Is(err, context.DeadlineExceeded) {
					return "", errors.Wrap(errors.ErrTypeTimeout, "failed to get commit message from LLM", err)
				}
				return "", errors.Wrap(errors.ErrTypeLLM, "failed to get commit message from LLM", err)
			}
		case <-ctx.Done():
			// Give the cancelled provider a bounded window to flush partial history
			// before the CLI exits. Never accept its partial message.
			if errChan != nil {
				select {
				case <-errChan: //nolint:errcheck // Cancellation takes precedence over provider errors.
				case <-time.After(500 * time.Millisecond):
				}
			}
			return "", errors.Wrap(errors.ErrTypeTimeout, "API timeout", ctx.Err())
		}
	}
	if err := ctx.Err(); err != nil {
		return "", errors.Wrap(errors.ErrTypeTimeout, "API timeout", err)
	}
	raw := strings.TrimSpace(fullMessage.String())
	if err := tagging.ValidateConventionalCommit(raw); err != nil {
		repaired, repairErr := tagging.TryRepairCommitMessage(raw)
		if repairErr != nil {
			return "", errors.Wrap(errors.ErrTypeLLM, "LLM output does not match Conventional Commits format; retry or provide a seed message", err)
		}
		return repaired, nil
	}
	return raw, nil
}

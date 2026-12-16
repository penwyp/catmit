package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/penwyp/catmit/internal/git"
	"github.com/spf13/cobra"
)

func newTagDeleteAllCommand() *cobra.Command {
	var remote string
	var force, dryRun bool
	var jobs, timeout int
	cmd := &cobra.Command{
		Use:           "delete-all",
		Short:         "Delete all tags on one remote, leaving local tags and branches intact",
		Example:       "  catmit tag delete-all --dry-run\n  catmit tag delete-all --force --remote origin --jobs 4",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !force && !dryRun {
				return errors.New("deleting all remote tags requires --force; preview with --dry-run")
			}
			if jobs < 1 || timeout < 1 || strings.TrimSpace(remote) == "" || strings.HasPrefix(remote, "-") {
				return errors.New("provide a valid remote and positive --jobs and --timeout")
			}
			return deleteRemoteTags(cmd, remote, dryRun, jobs, time.Duration(timeout)*time.Second)
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&remote, "remote", "r", "origin", "configured remote to clear")
	flags.BoolVarP(&force, "force", "f", false, "delete all remote tags without prompting")
	flags.BoolVar(&dryRun, "dry-run", false, "list tags without deleting them")
	flags.IntVarP(&jobs, "jobs", "j", 4, "maximum concurrent Git pushes")
	flags.IntVarP(&timeout, "timeout", "t", 30, "timeout per Git operation in seconds")
	return cmd
}

func deleteRemoteTags(cmd *cobra.Command, remote string, dryRun bool, jobs int, timeout time.Duration) error {
	var url string
	run := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
		defer cancel()
		var stdout, stderr bytes.Buffer
		if err := git.RunGit(ctx, &stdout, &stderr, args...); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			msg := strings.TrimSpace(stderr.String())
			if url != "" {
				msg = strings.ReplaceAll(msg, url, remote)
			}
			return "", fmt.Errorf("git: %w: %s", err, msg)
		}
		return strings.TrimSuffix(stdout.String(), "\n"), nil
	}
	// Inspect the push destination even when the fetch URL differs.
	var err error
	url, err = run("remote", "get-url", "--push", "--all", remote)
	if err != nil {
		return err
	}
	if url == "" || strings.Contains(url, "\n") {
		return fmt.Errorf("expected one push URL for %s", remote)
	}
	list := func() ([]string, error) {
		output, err := run("ls-remote", "--tags", "--refs", "--", url)
		if err != nil {
			return nil, err
		}
		var refs []string
		for _, line := range strings.Split(output, "\n") {
			_, ref, ok := strings.Cut(line, "\t")
			if ok && strings.HasPrefix(ref, "refs/tags/") {
				refs = append(refs, ref)
			}
		}
		return refs, nil
	}
	refs, err := list()
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "%s: %d remote tags\n", remote, len(refs))
	if dryRun || len(refs) == 0 {
		for _, ref := range refs {
			fmt.Fprintln(out, ref)
		}
		return nil
	}

	// Balance small sets across workers and bound the size of each Git command.
	size := min(100, 1+(len(refs)-1)/jobs)
	sem := make(chan struct{}, min(jobs, len(refs)))
	batches := slices.Collect(slices.Chunk(refs, size))
	failures := make([]error, len(batches))
	pushRemote := fmt.Sprintf("catmit-delete-%016x", rand.Uint64())
	var wg sync.WaitGroup
	for i, batch := range batches {
		if cmd.Context().Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			// Use a transient remote without fetch mappings so Git cannot
			// delete local tags while updating tracking refs after a push.
			args := []string{"-c", "remote." + pushRemote + ".url=" + url, "push", "--no-follow-tags", "--delete", "--", pushRemote}
			_, failures[i] = run(append(args, batch...)...)
		}()
	}
	wg.Wait()
	if err := cmd.Context().Err(); err != nil {
		return err
	}
	remaining, err := list()
	if err != nil {
		return errors.Join(errors.Join(failures...), fmt.Errorf("cannot verify %s: %w", remote, err))
	}
	if len(remaining) > 0 {
		return errors.Join(errors.Join(failures...), fmt.Errorf("%d tags remain on %s:\n%s", len(remaining), remote, strings.Join(remaining, "\n")))
	}
	fmt.Fprintf(out, "Verified no tags remain on %s\n", remote)
	return errors.Join(failures...)
}

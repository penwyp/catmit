package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Resolve only the local files this operation can write. Never derive a path
// to remove from stderr (which can include remote and hook output).
func lockTargets(ctx context.Context, args []string) []string {
	if len(args) == 0 {
		return nil
	}
	var local, shared []string
	switch args[0] {
	case "add", "commit", "checkout":
		if _, custom := os.LookupEnv("GIT_INDEX_FILE"); !custom {
			local = append(local, "index")
		}
		if args[0] != "add" {
			local = append(local, "HEAD")
		}
		if args[0] == "commit" {
			ref, err := CommandContext(ctx, "symbolic-ref", "-q", "HEAD").Output()
			if err == nil && strings.HasPrefix(string(ref), "refs/heads/") {
				shared = append(shared, strings.TrimSuffix(string(ref), "\n"))
			}
		}
	case "tag":
		if len(args) < 3 || args[1] != "-a" {
			return nil
		}
		shared = append(shared, "refs/tags/"+args[2])
	case "fetch":
		local = append(local, "FETCH_HEAD")
		for _, arg := range args[1:] {
			if arg == "--unshallow" {
				shared = append(shared, "shallow")
			}
			if !strings.HasPrefix(arg, "+refs/heads/") {
				continue
			}
			if _, dst, ok := strings.Cut(arg, ":"); ok && strings.HasPrefix(dst, "refs/remotes/") {
				shared = append(shared, dst)
			}
		}
	case "push":
		if len(args) != 3 || strings.HasPrefix(args[2], "refs/tags/") {
			return nil
		}
		shared = append(shared, "refs/remotes/"+args[1]+"/"+args[2])
	default:
		return nil
	}

	out, err := CommandContext(ctx, "rev-parse", "--path-format=absolute", "--absolute-git-dir", "--git-common-dir").Output()
	dirs := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if err != nil || len(dirs) != 2 || !filepath.IsAbs(dirs[0]) || !filepath.IsAbs(dirs[1]) {
		return nil // Let Git report invalid repositories or unsupported options.
	}
	var targets []string
	for _, name := range local {
		targets = append(targets, filepath.Join(dirs[0], name))
	}
	for _, name := range shared {
		if filepath.Clean(name) != name || strings.ContainsAny(name, "\r\n") {
			continue
		}
		path := filepath.Join(dirs[1], name)
		// Do not follow a symlinked ref directory outside the common Git dir.
		if _, err := os.Lstat(path + ".lock"); err == nil {
			parent, err := filepath.EvalSymlinks(filepath.Dir(path))
			root, rootErr := filepath.EvalSymlinks(dirs[1])
			if err != nil || rootErr != nil || parent != filepath.Join(root, filepath.Dir(name)) {
				continue
			}
		}
		targets = append(targets, path)
	}
	return targets
}

// Git versions supporting core.lockfilePid write "pid N" to <target>~pid.lock.
// After cancellation only clean locks attributed to the child we just reaped.
func recoverLock(ctx context.Context, target string, childPID int) error {
	path, marker := target+".lock", target+"~pid.lock"
	lock, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !lock.Mode().IsRegular() {
		return fmt.Errorf("Git lock %q is not a regular file; inspect it before retrying", path)
	}
	info, err := os.Lstat(marker)
	switch {
	case os.IsNotExist(err):
		if childPID != 0 {
			return fmt.Errorf("Git lock %q remains after interruption without an owner PID; retry after 5 minutes", path)
		}
		if time.Since(lock.ModTime()) < 5*time.Minute {
			return fmt.Errorf("Git lock %q is recent and has no owner PID; wait for Git to finish and retry after 5 minutes", path)
		}
		if err := checkGitProcesses(ctx); err != nil {
			return fmt.Errorf("Git lock %q kept: %w; check active Git operations before retrying", path, err)
		}
	case err != nil:
		return err
	default:
		if !info.Mode().IsRegular() || info.Size() > 32 {
			return fmt.Errorf("cannot verify owner of Git lock %q; inspect %q", path, marker)
		}
		data, err := os.ReadFile(marker)
		if err != nil {
			return err
		}
		pid, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(string(data), "pid "), "\n"), 10, 32)
		if err != nil || pid <= 0 || string(data) != fmt.Sprintf("pid %d\n", pid) {
			return fmt.Errorf("cannot verify owner of Git lock %q; inspect %q", path, marker)
		}
		if childPID != 0 && int(pid) != childPID {
			return nil
		}
		if syscall.Kill(int(pid), 0) != syscall.ESRCH {
			return fmt.Errorf("Git lock %q may still be held by PID %d; wait for it to finish and retry", path, pid)
		}
	}
	if childPID == 0 {
		// An orphaned marker can outlive its lock. Check for a new writer
		// where possible. Without a PID this check is mandatory.
		if _, err := exec.LookPath("lsof"); info == nil || err == nil {
			if err := checkOpenFiles(ctx, path); err != nil {
				return fmt.Errorf("Git lock %q kept: %w; check active Git operations before retrying", path, err)
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	// Serialize competing catmit cleanups on the existing inode. Closing
	// the descriptor releases the advisory lock, even on process death.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("Git lock %q kept: cannot obtain exclusive access: %w", path, err)
	}
	// Recheck both files after probing. Remove the marker first, while the
	// main lock still prevents a new Git writer from acquiring the path.
	if !unchanged(path, lock) || !unchanged(marker, info) {
		return fmt.Errorf("Git lock %q changed during inspection; retry when Git is idle", path)
	}
	if info != nil {
		if err := os.Remove(marker); err != nil {
			return err
		}
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "catmit: removed stale Git lock %q\n", path)
	return nil
}

func unchanged(path string, before os.FileInfo) bool {
	after, err := os.Lstat(path)
	if before == nil {
		return os.IsNotExist(err)
	}
	return err == nil && os.SameFile(before, after) && before.ModTime() == after.ModTime() && before.Size() == after.Size()
}

// A Git process can close the descriptor but retain the lock during hooks.
// For older Git, require both an idle Git process list and no open descriptor.
func checkGitProcesses(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	procs, err := exec.CommandContext(ctx, "ps", "-A", "-o", "comm=").Output()
	if err != nil || len(procs) == 0 {
		return errors.New("could not check Git processes with ps")
	}
	for _, line := range strings.Split(string(procs), "\n") {
		name := filepath.Base(strings.TrimSpace(line))
		if name == "git" || strings.HasPrefix(name, "git-") {
			return errors.New("another Git process is running")
		}
	}
	return nil
}

func checkOpenFiles(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "lsof", "-nP", "-Fp", "--", path).CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && len(out) == 0 {
		return nil
	}
	if err == nil {
		return errors.New("file is open")
	}
	return errors.New("could not verify open files with lsof")
}

package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// AutoFetch fetches every remote of repo in the background, the way an
// editor's auto-fetch does, so ahead / behind and the branch lists stay
// current without asking.
//
// It is cheap when there is nothing to do: a repository without remotes
// is skipped, and so is one fetched less than minAge ago — by anyone:
// git stamps FETCH_HEAD on every fetch and pull, from tuiple, an IDE or
// the shell alike.
//
// It never asks for anything. The fetch runs in a session of its own,
// without a terminal, so an SSH key that needs a passphrase or an HTTPS
// remote that needs a password makes it fail quietly instead of prompting
// over the TUI. fetched reports whether a fetch actually ran.
func AutoFetch(repo string, minAge time.Duration) (fetched bool, err error) {
	if names, _ := RemoteNames(repo); len(names) == 0 {
		return false, nil
	}
	if at, ok := lastFetch(repo); ok && time.Since(at) < minAge {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "fetch", "--all", "--prune", "--quiet")
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true", "SSH_ASKPASS_REQUIRE=never")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return true, errors.New(msg)
		}
		return true, err
	}
	return true, nil
}

// lastFetch is when the repository was last fetched from, per FETCH_HEAD
// in its (common, for a worktree) git directory.
func lastFetch(repo string) (time.Time, bool) {
	dir, err := run(repo, "rev-parse", "--git-common-dir")
	if err != nil {
		return time.Time{}, false
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(repo, dir)
	}
	info, err := os.Stat(filepath.Join(dir, "FETCH_HEAD"))
	if err != nil {
		return time.Time{}, false
	}
	return info.ModTime(), true
}

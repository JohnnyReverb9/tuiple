package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/components/git"
	"github.com/JohnnyReverb9/tuiple/config"
)

// Auto-fetch. Every few minutes (git.auto_fetch_minutes) the remotes of
// the repository on screen are fetched in the background, so the ↓N
// behind count and the branch lists show what others pushed without a
// manual F. It stays out of the way: nothing on the task board, no
// notification, silent failure (an SSH key behind a passphrase, no
// network) — a manual fetch or pull still reports properly.

// autoFetchIdle is how long without a key or a click counts as away.
const autoFetchIdle = 30 * time.Minute

type autoFetchDoneMsg struct {
	root    string
	fetched bool
	err     error
}

// autoFetchCmd starts a background fetch when one is due, nil otherwise.
func (m *Model) autoFetchCmd() tea.Cmd {
	c := config.Get().Git
	root := m.gitRoot
	if !c.Enabled || c.AutoFetchMinutes <= 0 || root == "" || m.autoFetching {
		return nil
	}
	every := time.Duration(c.AutoFetchMinutes) * time.Minute
	if time.Since(m.autoFetchAt[root]) < every || time.Since(m.lastInput) > autoFetchIdle {
		return nil
	}
	// A push, pull or fetch of the user's own is under way: it would
	// fight the auto-fetch over the same refs.
	if len(m.tasks.Running()) > 0 {
		return nil
	}
	if m.autoFetchAt == nil {
		m.autoFetchAt = map[string]time.Time{}
	}
	// Stamped at the start, so a failing fetch is retried on schedule,
	// not every second.
	m.autoFetchAt[root] = time.Now()
	m.autoFetching = true
	return func() tea.Msg {
		fetched, err := git.AutoFetch(root, every)
		return autoFetchDoneMsg{root: root, fetched: fetched, err: err}
	}
}

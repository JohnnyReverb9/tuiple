package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// quitGrace is how long quitting waits for stopped tasks to clean up
// after themselves before leaving anyway.
const quitGrace = 5 * time.Second

type quitNowMsg struct{}

// quit leaves tuiple, saving what the next run and the shell wrapper
// want to know.
func (m Model) quit() (Model, tea.Cmd) {
	if m.watcher != nil {
		m.watcher.Close()
		m.watcher = nil
	}
	if m.terminal.term != nil {
		m.terminal.term.Close()
	}
	CleanupPendingDeletes()
	m.writeExitCwd()
	m.saveSession()
	return m, tea.Quit
}

// stopAndQuit stops the background tasks that can be stopped and quits
// once they have: a copy cut off mid-file removes its half of the file,
// which takes a moment the process has to be there for.
func (m Model) stopAndQuit() (Model, tea.Cmd) {
	for _, t := range m.tasks.Running() {
		m.tasks.Cancel(t.ID)
	}
	if !m.stopping() {
		return m.quit()
	}
	m.quitting = true
	m.statusMsg = "Stopping…"
	return m, tea.Tick(quitGrace, func(time.Time) tea.Msg { return quitNowMsg{} })
}

// stopping reports whether a task that can be stopped has not ended yet.
func (m Model) stopping() bool {
	for _, t := range m.tasks.Running() {
		if t.Cancellable {
			return true
		}
	}
	return false
}

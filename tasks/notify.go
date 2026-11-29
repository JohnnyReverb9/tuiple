package tasks

import (
	"os/exec"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// NotifyAfter is how long a task must run before its end is announced
// with a system notification: anything shorter, you were still looking.
const NotifyAfter = 10 * time.Second

// Notify posts a system notification about a finished task — Notification
// Center on macOS, notify-send where it exists elsewhere. It runs in the
// background and fails silently: a missing notifier is not an error.
func Notify(t Task) tea.Cmd {
	if t.Elapsed() < NotifyAfter {
		return nil
	}
	title := "tuiple: " + t.Title
	body := "done"
	switch t.State {
	case Failed:
		body = "failed — " + t.Summary
	case Cancelled:
		body = "stopped"
	default:
		if t.Summary != "" {
			body = t.Summary
		}
	}
	return func() tea.Msg {
		switch runtime.GOOS {
		case "darwin":
			script := "display notification " + appleQuote(body) + " with title " + appleQuote(title)
			_ = exec.Command("osascript", "-e", script).Run()
		default:
			if path, err := exec.LookPath("notify-send"); err == nil {
				_ = exec.Command(path, title, body).Run()
			}
		}
		return nil
	}
}

// appleQuote makes s an AppleScript string literal.
func appleQuote(s string) string {
	out := []rune{'"'}
	for _, r := range s {
		if r == '"' || r == '\\' {
			out = append(out, '\\')
		}
		out = append(out, r)
	}
	return string(append(out, '"'))
}

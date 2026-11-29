// Package watch tells the app the moment a directory it shows changes —
// a file added, removed or renamed — instead of it noticing on the next
// once-a-second poll. macOS uses kqueue, Linux inotify; elsewhere New
// fails and the app keeps polling.
package watch

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Watcher watches a set of directories.
type Watcher interface {
	// Watch replaces the watched set.
	Watch(dirs []string)
	// Events delivers the path of a directory that changed.
	Events() <-chan string
	Close()
}

// ChangedMsg says that dirs changed on disk.
type ChangedMsg struct{ Dirs []string }

// settle is how long a burst of changes is gathered into one message:
// an unpacked archive or a git checkout touches hundreds of entries.
const settle = 150 * time.Millisecond

// Next waits for the next change and returns it as a message, folding a
// burst of events into one.
func Next(w Watcher) tea.Cmd {
	if w == nil {
		return nil
	}
	return func() tea.Msg {
		first, ok := <-w.Events()
		if !ok {
			return nil
		}
		dirs := map[string]bool{first: true}
		timer := time.NewTimer(settle)
		defer timer.Stop()
		for {
			select {
			case d, ok := <-w.Events():
				if !ok {
					return changed(dirs)
				}
				dirs[d] = true
			case <-timer.C:
				return changed(dirs)
			}
		}
	}
}

func changed(set map[string]bool) ChangedMsg {
	msg := ChangedMsg{}
	for d := range set {
		msg.Dirs = append(msg.Dirs, d)
	}
	return msg
}

package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/components/filelist"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/tasks"
)

// The Trash. With deletion set to use it, the sidebar lists it; inside,
// P puts the marked items back where they were trashed from (Finder's
// record of that, read from the Trash's .DS_Store), and X empties it.

// inTrash reports whether the list shows a Trash folder.
func (m Model) inTrash() bool {
	return m.currentPath == filesystem.TrashDir() ||
		strings.HasPrefix(filepath.Base(m.currentPath), ".Trash")
}

// trashShown reports whether the sidebar should list the Trash.
func trashShown() bool { return config.Get().Delete.Mode == config.DeleteTrash }

// putBack moves the marked Trash items (or the one under the cursor) back
// to where they came from. Undo sends them back to the Trash.
//
// Where macOS keeps the Trash closed to the terminal, neither the record
// of origins nor the items themselves can be touched; Finder then gets
// the item selected, where ⌘⌫ puts it back.
func (m Model) putBack() (tea.Model, tea.Cmd) {
	if !m.inTrash() {
		m.statusMsg = "Put back works inside the Trash"
		return m, nil
	}
	// Items of one listing may sit in different Trash folders (the disk's,
	// iCloud Drive's), each with its own record.
	origins := map[string]map[string]string{}
	originOf := func(path string) (string, bool) {
		dir := filepath.Dir(path)
		if _, ok := origins[dir]; !ok {
			o, err := filesystem.ReadTrashOrigins(dir)
			if err != nil {
				o = map[string]string{}
			}
			origins[dir] = o
		}
		p, ok := origins[dir][filepath.Base(path)]
		return p, ok
	}
	var done []HistoryItem
	var unknown []string
	var guarded string
	for _, e := range m.filelist.SelectedEntries() {
		orig, ok := originOf(e.Path)
		if !ok {
			if _, err := os.ReadFile(filepath.Join(filepath.Dir(e.Path), ".DS_Store")); errors.Is(err, os.ErrPermission) && guarded == "" {
				guarded = e.Path
			} else {
				unknown = append(unknown, e.Name)
			}
			continue
		}
		dst := orig
		if _, err := os.Lstat(dst); err == nil {
			dst = uniqueDst(dst, e.IsDir) // something new took the name meanwhile
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			m.statusMsg = "Put back: " + err.Error()
			break
		}
		if err := filesystem.Move(e.Path, dst); err != nil {
			if errors.Is(err, os.ErrPermission) && guarded == "" {
				guarded = e.Path
				continue
			}
			m.statusMsg = "Put back: " + err.Error()
			break
		}
		done = append(done, HistoryItem{Src: e.Path, Dst: dst, IsDir: e.IsDir})
	}
	if len(done) > 0 {
		PushHistory(HistoryEvent{Op: OpMove, Items: done})
		filesystem.ForgetTrashCount()
		if len(done) == 1 {
			m.statusMsg = "Put back to " + filesystem.ShortenPath(done[0].Dst)
		} else {
			m.statusMsg = fmt.Sprintf("Put back %d items", len(done))
		}
	}
	if len(unknown) > 0 {
		m.statusMsg = fmt.Sprintf("No record of where %s came from — it was not trashed by Finder", unknown[0])
		if len(unknown) > 1 {
			m.statusMsg = fmt.Sprintf("No record of where %d items came from", len(unknown))
		}
	}
	if guarded != "" {
		if err := filesystem.RevealInFinder(guarded); err != nil {
			m.statusMsg = "Put back needs Full Disk Access for the terminal (System Settings → Privacy & Security)"
		} else {
			m.statusMsg = "macOS keeps the Trash closed to the terminal — selected in Finder, press ⌘⌫ there (or give the terminal Full Disk Access)"
		}
	}
	m.filelist, _ = m.filelist.Update(filelist.ClearSelectionMsg{})
	return m, m.listCmd(filelist.RefreshListMsg{})
}

// emptyTrashTask empties the Trash through Finder, which also clears the
// Trashes of other disks and does it the way Finder would.
func emptyTrashTask() tea.Cmd {
	return tasks.Run("Empty Trash",
		func(report tasks.Report) (string, error) {
			report(-1, "emptying…")
			out, err := exec.Command("osascript", "-e", `tell application "Finder" to empty trash`).CombinedOutput()
			if err != nil {
				return "", fmt.Errorf("%s", strings.TrimSpace(string(out)))
			}
			filesystem.ForgetTrashCount()
			return "the Trash is empty", nil
		},
		func(string, error) tea.Msg { return filelist.RefreshListMsg{} })
}

// trashCount is how many items are in the Trash, for the sidebar badge
// ("" while unknown or when it is empty).
func trashCount() string {
	n, ok := filesystem.TrashCount()
	if !ok || n == 0 {
		return ""
	}
	return fmt.Sprint(n)
}

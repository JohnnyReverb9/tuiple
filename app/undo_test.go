package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/clipboard"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/tasks"
)

// undoDir gives a test an empty history, a Trash of its own and a
// directory to work in.
func undoDir(t *testing.T, mode config.DeleteMode) string {
	t.Helper()
	tempConfig(t, func(c *config.Config) {
		c.Delete.Mode = mode
		c.Delete.TimerSeconds = 600
	})
	t.Setenv("HOME", t.TempDir())
	undoStack, redoStack = nil, nil
	t.Cleanup(func() {
		undoStack, redoStack = nil, nil
		CleanupPendingDeletes()
	})
	return t.TempDir()
}

func write(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func wantFile(t *testing.T, path, content string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("%s: %v", filepath.Base(path), err)
	} else if string(got) != content {
		t.Errorf("%s = %q, want %q", filepath.Base(path), got, content)
	}
}

func wantGone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s is still there", filepath.Base(path))
	}
}

func must(t *testing.T, f func() (string, error)) string {
	t.Helper()
	status, err := f()
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func trashed(t *testing.T) []string {
	t.Helper()
	entries, _ := os.ReadDir(filesystem.TrashDir())
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// A new file is empty when it is created and an hour's work when u is
// pressed: undo must not erase the work, and redo must return it.
func TestUndoCreateKeepsWhatWasWritten(t *testing.T) {
	for _, mode := range []config.DeleteMode{config.DeleteTimer, config.DeleteTrash, config.DeletePermanent} {
		t.Run(string(mode), func(t *testing.T) {
			f := filepath.Join(undoDir(t, mode), "notes.txt")
			if err := filesystem.CreateFile(f); err != nil {
				t.Fatal(err)
			}
			PushHistory(HistoryEvent{Op: OpCreateFile, Items: []HistoryItem{{Dst: f}}})
			write(t, f, "an hour of work")

			if s := must(t, Undo); !strings.Contains(s, "Trash") {
				t.Errorf("status %q does not say where the file went", s)
			}
			wantGone(t, f)
			wantFile(t, filepath.Join(filesystem.TrashDir(), "notes.txt"), "an hour of work")
			must(t, Redo)
			wantFile(t, f, "an hour of work")
		})
	}
}

func TestUndoCreateOfAnEmptyFileLeavesNoTrash(t *testing.T) {
	dir := undoDir(t, config.DeleteTrash)
	f, d := write(t, filepath.Join(dir, "a.txt"), ""), filepath.Join(dir, "folder")
	if err := filesystem.CreateDir(d); err != nil {
		t.Fatal(err)
	}
	PushHistory(HistoryEvent{Op: OpCreateFile, Items: []HistoryItem{{Dst: f}}})
	PushHistory(HistoryEvent{Op: OpCreateDir, Items: []HistoryItem{{Dst: d, IsDir: true}}})
	must(t, Undo)
	must(t, Undo)
	wantGone(t, f)
	wantGone(t, d)
	if got := trashed(t); len(got) != 0 {
		t.Errorf("in the Trash: %v, want nothing", got)
	}
	must(t, Redo)
	must(t, Redo)
	wantFile(t, f, "")
	if !filesystem.IsDir(d) {
		t.Error("redo did not bring the folder back")
	}
}

func TestUndoCopyAndFolderKeepEdits(t *testing.T) {
	dir := undoDir(t, config.DeleteTimer)
	src := write(t, filepath.Join(dir, "src.txt"), "original")
	dst := write(t, filepath.Join(dir, "copy.txt"), "original, edited")
	folder := filepath.Join(dir, "folder")
	write(t, filepath.Join(folder, "in.txt"), "inside")
	PushHistory(HistoryEvent{Op: OpCopy, Items: []HistoryItem{{Src: src, Dst: dst}}})
	PushHistory(HistoryEvent{Op: OpCreateDir, Items: []HistoryItem{{Dst: folder, IsDir: true}}})
	must(t, Undo)
	must(t, Undo)
	wantGone(t, dst)
	wantGone(t, folder)
	must(t, Redo)
	must(t, Redo)
	wantFile(t, dst, "original, edited")
	wantFile(t, filepath.Join(folder, "in.txt"), "inside")

	// With the Trash emptied in between, a copy is made again...
	must(t, Undo) // the folder
	must(t, Undo) // the copy
	os.RemoveAll(filesystem.TrashDir())
	must(t, Redo)
	wantFile(t, dst, "original")
	// ...but an empty folder must not pass for the one that was lost.
	if s, err := Redo(); err == nil {
		t.Errorf("redo of an erased folder reported %q", s)
	}
}

func TestUndoDeleteDoesNotOverwriteANewFile(t *testing.T) {
	for _, mode := range []config.DeleteMode{config.DeleteTimer, config.DeleteTrash} {
		t.Run(string(mode), func(t *testing.T) {
			f := write(t, filepath.Join(undoDir(t, mode), "a.txt"), "old")
			// The Trash without Finder, which would put it in the real one.
			del := SoftDeletePath
			if mode == config.DeleteTrash {
				del = filesystem.Discard
			}
			dst, err := del(f)
			if err != nil {
				t.Fatal(err)
			}
			PushHistory(HistoryEvent{Op: OpDelete, Items: []HistoryItem{{Src: f, Dst: dst}}})
			write(t, f, "new")

			if s := must(t, Undo); !strings.Contains(s, "a_1.txt") {
				t.Errorf("status %q does not name the restored file", s)
			}
			wantFile(t, f, "new")
			wantFile(t, filepath.Join(filepath.Dir(f), "a_1.txt"), "old")
			if n := ActiveDeletesCount(); n != 0 {
				t.Errorf("%d deletes still pending after undo", n)
			}
		})
	}
}

// One file of a batch being beyond recovery must not take the rest along.
func TestUndoDeleteRestoresWhatItCan(t *testing.T) {
	dir := undoDir(t, config.DeleteTimer)
	var items []HistoryItem
	for _, name := range []string{"a", "b", "c"} {
		f := write(t, filepath.Join(dir, name), name)
		dst, err := SoftDeletePath(f)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, HistoryItem{Src: f, Dst: dst})
	}
	PushHistory(HistoryEvent{Op: OpDelete, Items: items})
	os.Remove(items[0].Dst)
	if _, err := Undo(); err == nil {
		t.Error("undo did not mention the file it could not restore")
	}
	wantFile(t, items[1].Src, "b")
	wantFile(t, items[2].Src, "c")
	if len(redoStack) != 1 || len(redoStack[0].Items) != 2 {
		t.Errorf("redo = %+v, want the two restored files", redoStack)
	}
}

func TestUndoRenameDoesNotOverwrite(t *testing.T) {
	dir := undoDir(t, config.DeleteTimer)
	a, b := filepath.Join(dir, "a.txt"), write(t, filepath.Join(dir, "b.txt"), "renamed")
	PushHistory(HistoryEvent{Op: OpRename, Items: []HistoryItem{{Src: a, Dst: b}}})
	write(t, a, "new")
	must(t, Undo)
	wantFile(t, a, "new")
	wantFile(t, filepath.Join(dir, "a_1.txt"), "renamed")

	// Redo has no free name to fall back on: it refuses and can be retried.
	write(t, b, "also new")
	if _, err := Redo(); err == nil {
		t.Error("redo replaced a file")
	}
	wantFile(t, b, "also new")
	os.Remove(b)
	must(t, Redo)
	wantFile(t, b, "renamed")
}

func TestRenameToATakenNameIsRefused(t *testing.T) {
	root := project(t)
	m := newTestModel(t, root)
	rename := func(from, to string) Model {
		m.dialogMode = DialogRename
		m.opEntries = []filesystem.FileEntry{{Name: from, Path: filepath.Join(root, from)}}
		m.textInput.SetValue(to)
		next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		return settle(t, next.(Model), cmd)
	}
	write(t, filepath.Join(root, "beta.txt"), "beta")
	if got := rename("alpha.txt", "beta.txt"); !strings.Contains(got.statusMsg, "exist") {
		t.Errorf("status = %q", got.statusMsg)
	}
	wantFile(t, filepath.Join(root, "alpha.txt"), "x")
	wantFile(t, filepath.Join(root, "beta.txt"), "beta")

	// A change of case alone is not a collision, there and back.
	rename("alpha.txt", "Alpha.txt")
	must(t, Undo)
	entries, _ := os.ReadDir(root)
	if entries[0].Name() != "alpha.txt" {
		t.Errorf("after undo the file is called %s", entries[0].Name())
	}
}

func paste(t *testing.T, dir, src string, op clipboard.OpType) Model {
	t.Helper()
	m := New(dir)
	entry := filesystem.FileEntry{Name: filepath.Base(src), Path: src, IsDir: filesystem.IsDir(src)}
	next, cmd := m.handlePaste([]clipboard.Item{{Entry: entry}}, op)
	return settle(t, next.(Model), cmd)
}

func TestUndoOfAnOverwritingPasteReturnsTheOldFile(t *testing.T) {
	for _, op := range []clipboard.OpType{clipboard.OpCopy, clipboard.OpCut} {
		dir := undoDir(t, config.DeleteTimer)
		_ = config.Update(func(c *config.Config) { c.Files.PasteConflict = config.PasteOverwrite })
		src, dst := write(t, filepath.Join(t.TempDir(), "n.txt"), "new"), write(t, filepath.Join(dir, "n.txt"), "old")
		paste(t, dir, src, op)
		wantFile(t, dst, "new")
		must(t, Undo)
		wantFile(t, dst, "old")
		wantFile(t, src, "new")
		must(t, Redo)
		wantFile(t, dst, "new")
		must(t, Undo)
		wantFile(t, dst, "old")
	}
}

func TestOverwritingPasteOntoItself(t *testing.T) {
	dir := undoDir(t, config.DeleteTimer)
	_ = config.Update(func(c *config.Config) { c.Files.PasteConflict = config.PasteOverwrite })
	f := write(t, filepath.Join(dir, "n.txt"), "only copy")
	paste(t, dir, f, clipboard.OpCut)
	wantFile(t, f, "only copy")
	paste(t, dir, f, clipboard.OpCopy)
	wantFile(t, f, "only copy")
	wantFile(t, filepath.Join(dir, "n_1.txt"), "only copy")

	// foo/foo pasted beside foo: replacing foo would take the source along.
	inner := filepath.Join(dir, "foo", "foo")
	write(t, filepath.Join(inner, "deep.txt"), "deep")
	paste(t, dir, inner, clipboard.OpCopy)
	wantFile(t, filepath.Join(inner, "deep.txt"), "deep")
}

// Closing the terminal kills tuiple before the countdown ends. The next
// start finishes the job — and touches nothing it has no business with.
func TestResumePendingDeletes(t *testing.T) {
	dir := undoDir(t, config.DeleteTimer)
	overdue, err := SoftDeletePath(write(t, filepath.Join(dir, "overdue"), "x"))
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := SoftDeletePath(write(t, filepath.Join(dir, "waiting"), "x"))
	if err != nil {
		t.Fatal(err)
	}
	// "Killed": the timers are gone, only the records remain.
	pendingDeletesMu.Lock()
	for _, pd := range pendingDeletes {
		pd.timer.Stop()
	}
	pendingDeletes = map[string]pendingDelete{}
	pendingDeletesMu.Unlock()
	recordPendingDelete(overdue, time.Now().Add(-time.Minute))

	precious := write(t, filepath.Join(dir, "precious"), "x")
	forged, _ := json.Marshal(pendingRecord{Path: precious})
	write(t, filepath.Join(pendingDir(), "forged.json"), string(forged))

	ResumePendingDeletes()
	wantGone(t, overdue)
	wantGone(t, pendingRecordPath(overdue))
	wantFile(t, waiting, "x")
	wantFile(t, precious, "x")
	if ActiveDeletesCount() != 0 {
		t.Error("another run's delete is counted as this run's")
	}
	cancelSoftDelete(waiting)
	wantGone(t, pendingRecordPath(waiting))
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestQuitAsksWhileTasksRun(t *testing.T) {
	m := newTestModel(t, project(t))
	q := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}
	y := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")}
	n := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}

	cleaned := false
	started := tasks.RunCancellable("Copy big",
		func(ctx context.Context, _ tasks.Report) (string, error) {
			<-ctx.Done()
			cleaned = true
			return "", ctx.Err()
		}, nil)()
	next, _ := m.Update(started)
	next, cmd := next.Update(q)
	if isQuit(cmd) || next.(Model).dialogMode != DialogQuit {
		t.Fatal("q quit over a running task without asking")
	}
	if v := next.(Model).renderPrompt(); !strings.Contains(v, "Copy big is still running") {
		t.Errorf("prompt = %q", v)
	}
	next, _ = next.Update(n)
	if next.(Model).dialogMode != DialogNone {
		t.Fatal("n did not close the question")
	}
	next, _ = next.Update(q)
	next, _ = next.Update(y)
	if !next.(Model).quitting {
		t.Fatal("y did not start quitting")
	}
	next, cmd = next.Update(tasks.Next(started)())
	if !cleaned || cmd == nil {
		t.Fatal("the task was not given time to clean up")
	}
	if _, cmd = next.Update(quitNowMsg{}); !isQuit(cmd) {
		t.Error("tuiple did not quit after the task ended")
	}

	if _, cmd := newTestModel(t, project(t)).Update(q); !isQuit(cmd) {
		t.Error("q with nothing running should quit at once")
	}
}

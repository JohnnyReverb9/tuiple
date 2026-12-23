package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// Undo and redo.
//
// The rule both follow: neither may destroy anything. A file that undo
// takes away goes to the Trash unless it is empty, and a name that
// something else has taken meanwhile is never written over — undo puts
// the file next to it under a free name, redo refuses.

// outcome is how undoing or redoing an event went. An event of several
// items may go through in part: done is what did, left is what did not
// but may on another try. Items that can never succeed are in neither.
type outcome struct {
	done, left []HistoryItem
	note       string // what the user should know beyond "undone"
	err        error
}

// fail records an error, keeping the first: later ones tend to be its
// consequences.
func (o *outcome) fail(err error) {
	if o.err == nil {
		o.err = err
	}
}

// Undo reverses the latest action and describes what it did.
func Undo() (string, error) {
	if len(undoStack) == 0 {
		return "Nothing to undo", nil
	}
	ev := undoStack[len(undoStack)-1]
	undoStack = undoStack[:len(undoStack)-1]

	out := revertEvent(ev)
	// What macOS merely refused is worth keeping: the file is still in
	// the Trash, and the same u will work after Put Back or after the
	// terminal is granted Full Disk Access. What can never succeed — a
	// purged countdown, a file deleted for good — is dropped rather than
	// blocking every older action behind it.
	undoStack = pushPart(undoStack, ev, out.left)
	redoStack = pushPart(redoStack, ev, out.done)
	// The audit log gets the reversal too, so a later "where did that
	// file go" finds its true final location.
	auditPart(ev, out.done, AuditSourceUndo)
	if out.err != nil {
		return "", fmt.Errorf("undo failed: %w", out.err)
	}
	return describe("Undid", ev.Op, out.note), nil
}

// Redo carries out the latest undone action again.
func Redo() (string, error) {
	if len(redoStack) == 0 {
		return "Nothing to redo", nil
	}
	ev := redoStack[len(redoStack)-1]
	redoStack = redoStack[:len(redoStack)-1]

	out := applyEvent(ev)
	redoStack = pushPart(redoStack, ev, out.left)
	undoStack = pushPart(undoStack, ev, out.done)
	auditPart(ev, out.done, AuditSourceRedo)
	if out.err != nil {
		return "", fmt.Errorf("redo failed: %w", out.err)
	}
	return describe("Redid", ev.Op, out.note), nil
}

func describe(verb string, op OpType, note string) string {
	s := fmt.Sprintf("%s %s", verb, op)
	if note != "" {
		s += " — " + note
	}
	return s
}

func pushPart(stack []HistoryEvent, ev HistoryEvent, items []HistoryItem) []HistoryEvent {
	if len(items) == 0 {
		return stack
	}
	ev.Items = items
	return append(stack, ev)
}

func auditPart(ev HistoryEvent, items []HistoryItem, source AuditSource) {
	if len(items) == 0 {
		return
	}
	ev.Items, ev.When = items, time.Now()
	AppendAudit(ev, source)
}

// ── Undo ───────────────────────────────────────────────────────────────

func revertEvent(ev HistoryEvent) outcome {
	switch ev.Op {
	case OpRename, OpMove:
		return revertMoves(ev.Items)
	case OpCreateFile, OpCreateDir, OpCopy:
		return revertCreated(ev.Items)
	case OpDelete:
		return revertDeletes(ev.Items)
	}
	return outcome{}
}

// revertMoves moves every item back to where it came from.
func revertMoves(items []HistoryItem) (out outcome) {
	// Names this batch is about to vacate are not taken, and names it is
	// about to use are.
	leaving, claimed := map[string]bool{}, map[string]bool{}
	for _, it := range items {
		leaving[it.Dst] = true
	}
	back := make([]HistoryItem, len(items))
	steps := make([]renameStep, len(items))
	for i, it := range items {
		self, _ := os.Lstat(it.Dst)
		dst := uniqueName(it.Src, it.IsDir, func(p string) bool {
			if claimed[p] {
				return true
			}
			there, err := os.Lstat(p)
			return !os.IsNotExist(err) && !leaving[p] &&
				!(err == nil && self != nil && os.SameFile(self, there))
		})
		claimed[dst] = true
		if dst != it.Src {
			out.note = tookName(it.Src, dst)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			out.fail(err)
			return out
		}
		back[i] = it
		back[i].Src = dst
		steps[i] = renameStep{src: it.Dst, dst: dst}
	}
	n, err := moveAll(steps)
	if err != nil {
		out.fail(err)
	}
	out.done = back[:n]
	for _, it := range out.done {
		out.putBackReplaced(it)
	}
	return out
}

// revertCreated takes away what was created or copied.
func revertCreated(items []HistoryItem) (out outcome) {
	trashed := 0
	for _, it := range items {
		where, err := takeAway(it.Dst)
		if err != nil {
			out.fail(err)
			continue
		}
		it.Trashed = where
		if where != "" {
			trashed++
		}
		out.done = append(out.done, it)
		out.putBackReplaced(it)
	}
	if trashed > 0 && out.note == "" {
		out.note = "moved to the Trash"
	}
	return out
}

// takeAway removes a file that undo no longer wants there. Only an empty
// file or folder is really removed; anything with content — written into
// a new file since, unpacked from an archive, copied — goes to the
// Trash, and its place there is returned.
func takeAway(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() || (info.Mode().IsRegular() && info.Size() == 0) {
		// Removing a folder this way fails unless it is empty.
		if os.Remove(path) == nil {
			return "", nil
		}
	}
	return filesystem.Discard(path)
}

// putBackReplaced returns the file an overwriting paste had replaced.
func (o *outcome) putBackReplaced(it HistoryItem) {
	if it.Replaced == "" {
		return
	}
	if err := filesystem.RestoreFromTrash(it.Replaced, it.Dst); err != nil {
		o.note = "the replaced " + filepath.Base(it.Dst) + " is still in the Trash"
	}
}

// revertDeletes puts deleted files back. One that cannot be does not
// keep the others from returning.
func revertDeletes(items []HistoryItem) (out outcome) {
	for i, it := range items {
		dst, err := restoreDeleted(it)
		if errors.Is(err, filesystem.ErrRestoreBlocked) {
			// macOS will refuse the rest the same way; asking for each
			// would open a Finder window apiece.
			out.fail(fmt.Errorf("could not restore %s: %w", filepath.Base(it.Src), err))
			out.left = append(out.left, items[i:]...)
			return out
		}
		if err != nil {
			out.fail(err)
			continue
		}
		if dst != it.Src {
			out.note = tookName(it.Src, dst)
			it.Src = dst
		}
		out.done = append(out.done, it)
	}
	return out
}

// restoreDeleted brings one deleted file back and returns where to: its
// old path, or a free name beside it when something new is there. The
// route depends on where the delete put it: the macOS Trash may need
// Finder's cooperation, a timer-mode sibling is a plain rename, and
// after a permanent delete there is nothing to restore.
func restoreDeleted(it HistoryItem) (string, error) {
	if it.Dst == "" {
		return "", fmt.Errorf("%s was deleted permanently", filepath.Base(it.Src))
	}
	restore := filesystem.MoveNew
	inTrash := filesystem.InTrash(it.Dst)
	if inTrash {
		restore = filesystem.RestoreFromTrash
		defer filesystem.ForgetTrashCount()
	} else if _, err := os.Lstat(it.Dst); os.IsNotExist(err) {
		return "", fmt.Errorf("%s: already permanently deleted", filepath.Base(it.Src))
	}
	if err := os.MkdirAll(filepath.Dir(it.Src), 0o755); err != nil {
		return "", err
	}
	dst := it.Src
	err := restore(it.Dst, dst)
	if errors.Is(err, os.ErrExist) {
		dst = uniqueDst(it.Src, it.IsDir)
		err = restore(it.Dst, dst)
	}
	if err != nil {
		return "", err
	}
	if !inTrash {
		cancelSoftDelete(it.Dst)
	}
	return dst, nil
}

func tookName(wanted, got string) string {
	return fmt.Sprintf("%s is taken, put back as %s", filepath.Base(wanted), filepath.Base(got))
}

// ── Redo ───────────────────────────────────────────────────────────────

func applyEvent(ev HistoryEvent) outcome {
	switch ev.Op {
	case OpRename, OpMove:
		return applyMoves(ev.Items)
	case OpDelete:
		return applyDeletes(ev.Items)
	}
	return applyCreated(ev.Op, ev.Items)
}

func applyMoves(items []HistoryItem) (out outcome) {
	items = append([]HistoryItem(nil), items...)
	steps := make([]renameStep, len(items))
	for i := range items {
		if err := items[i].replaceAgain(); err != nil {
			out.fail(err)
			out.left = items
			for _, it := range items[:i] {
				out.putBackReplaced(it)
			}
			return out
		}
		steps[i] = renameStep{src: items[i].Src, dst: items[i].Dst}
	}
	n, err := moveAll(steps)
	out.done = items[:n]
	if err != nil {
		out.fail(err)
		for _, it := range items[n:] {
			out.putBackReplaced(it)
		}
		if errors.Is(err, os.ErrExist) {
			out.left = items[n:]
		}
	}
	return out
}

func applyDeletes(items []HistoryItem) (out outcome) {
	for i, it := range items {
		dst, err := DeleteEntry(it.Src, it.IsDir)
		if err != nil {
			out.fail(err)
			if !os.IsNotExist(err) {
				out.left = append(out.left, items[i:]...)
				return out
			}
			continue
		}
		it.Dst = dst
		out.done = append(out.done, it)
	}
	return out
}

func applyCreated(op OpType, items []HistoryItem) (out outcome) {
	for _, it := range items {
		err := it.replaceAgain()
		if err == nil {
			if err = it.createAgain(op); err != nil {
				out.putBackReplaced(it)
			}
		}
		if err == nil {
			out.done = append(out.done, it)
			continue
		}
		out.fail(err)
		if errors.Is(err, os.ErrExist) || errors.Is(err, filesystem.ErrRestoreBlocked) {
			out.left = append(out.left, it)
		}
	}
	return out
}

// replaceAgain clears the way for an item that had overwritten a file:
// undo brought that file back, so it goes to the Trash once more.
func (it *HistoryItem) replaceAgain() error {
	if it.Replaced == "" || !pathExists(it.Dst) {
		return nil
	}
	where, err := filesystem.Discard(it.Dst)
	if err != nil {
		return err
	}
	it.Replaced = where
	return nil
}

// createAgain brings a created or copied item back: from the Trash when
// undo put it there, made anew when there was nothing in it.
func (it *HistoryItem) createAgain(op OpType) error {
	if it.Trashed != "" {
		err := filesystem.RestoreFromTrash(it.Trashed, it.Dst)
		if err == nil {
			it.Trashed = ""
			filesystem.ForgetTrashCount()
			return nil
		}
		// Emptied from the Trash since: a copy can be made again, but an
		// empty file would only pretend to be the one that was lost.
		if op != OpCopy || !errors.Is(err, os.ErrNotExist) {
			return err
		}
		it.Trashed = ""
	}
	switch op {
	case OpCreateFile:
		return filesystem.CreateFile(it.Dst)
	case OpCreateDir:
		return filesystem.CreateDir(it.Dst)
	}
	if pathExists(it.Dst) {
		return fmt.Errorf("%s: %w", filepath.Base(it.Dst), os.ErrExist)
	}
	return filesystem.CopyTree(context.Background(), it.Src, it.Dst, nil)
}

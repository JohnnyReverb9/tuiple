package app

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
)

type OpType string

const (
	OpRename     OpType = "rename"
	OpCreateFile OpType = "create_file"
	OpCreateDir  OpType = "create_dir"
	OpCopy       OpType = "copy"
	OpMove       OpType = "move"
	OpDelete     OpType = "delete"
)

type HistoryItem struct {
	Src   string
	Dst   string
	IsDir bool
	// Trashed is where undo put a created or copied file that had
	// something in it; redo brings it back from there.
	Trashed string `json:",omitempty"`
	// Replaced is where the file that Dst overwrote went (the paste
	// policy "overwrite"); undo puts it back.
	Replaced string `json:",omitempty"`
}

type HistoryEvent struct {
	Op    OpType
	Items []HistoryItem
	When  time.Time // when the action was recorded (PushHistory sets this)
}

var (
	undoStack []HistoryEvent
	redoStack []HistoryEvent

	pendingDeletesMu sync.Mutex
	pendingDeletes   = make(map[string]pendingDelete)
)

type pendingDelete struct {
	timer     *time.Timer
	expiresAt time.Time
}

func ActiveDeletesCount() int {
	pendingDeletesMu.Lock()
	defer pendingDeletesMu.Unlock()
	return len(pendingDeletes)
}

func NextDeleteRemaining() time.Duration {
	pendingDeletesMu.Lock()
	defer pendingDeletesMu.Unlock()

	if len(pendingDeletes) == 0 {
		return 0
	}

	var oldest time.Time
	first := true
	for _, p := range pendingDeletes {
		if first || p.expiresAt.Before(oldest) {
			oldest = p.expiresAt
			first = false
		}
	}

	rem := time.Until(oldest)
	if rem < 0 {
		return 0
	}
	return rem
}

// DeleteEntry removes a path using the delete mode from the settings and
// returns where it went, which is what undo needs to put it back:
//
//   - timer:     a hidden sibling, purged after the configured countdown
//   - trash:     the macOS Trash
//   - permanent: nowhere — the empty destination is how the history
//     popup knows the action can no longer be reverted
func DeleteEntry(src string, isDir bool) (string, error) {
	switch config.Get().Delete.Mode {
	case config.DeleteTrash:
		return filesystem.MoveToTrash(src)
	case config.DeletePermanent:
		if err := filesystem.Remove(src, isDir); err != nil {
			return "", err
		}
		return "", nil
	default:
		return SoftDeletePath(src)
	}
}

// SoftDeletePath implements the timer mode: the file is moved out of
// sight next to itself and purged once the countdown expires.
func SoftDeletePath(src string) (string, error) {
	dir := filepath.Dir(src)
	now := time.Now()
	trashPath := filepath.Join(dir, filesystem.SoftDeleteName(filepath.Base(src), now))

	// Read the countdown once, here: a setting changed while a delete is
	// pending must not retroactively move the deadline the status bar is
	// already counting down.
	countdown := time.Duration(config.Get().Delete.TimerSeconds) * time.Second

	// Recorded before the move, so there is no moment at which a crash
	// would leave a hidden file nobody knows about.
	recordPendingDelete(trashPath, now.Add(countdown))
	if err := filesystem.Move(src, trashPath); err != nil {
		forgetPendingDelete(trashPath)
		return "", err
	}

	pendingDeletesMu.Lock()
	timer := time.AfterFunc(countdown, func() {
		purgeSoftDelete(trashPath)
		pendingDeletesMu.Lock()
		delete(pendingDeletes, trashPath)
		pendingDeletesMu.Unlock()
	})
	pendingDeletes[trashPath] = pendingDelete{
		timer:     timer,
		expiresAt: now.Add(countdown),
	}
	pendingDeletesMu.Unlock()

	return trashPath, nil
}

func cancelSoftDelete(trashPath string) {
	pendingDeletesMu.Lock()
	defer pendingDeletesMu.Unlock()
	if pd, ok := pendingDeletes[trashPath]; ok {
		pd.timer.Stop()
		delete(pendingDeletes, trashPath)
	}
	forgetPendingDelete(trashPath)
}

func CleanupPendingDeletes() {
	pendingDeletesMu.Lock()
	defer pendingDeletesMu.Unlock()
	for trashPath, pd := range pendingDeletes {
		pd.timer.Stop()
		purgeSoftDelete(trashPath)
	}
	pendingDeletes = make(map[string]pendingDelete)
}

// maxUndoStack bounds the in-memory undo stack so a very long session
// (tuiple used as a primary file manager all day) can't drift into
// pathological memory use. Excess entries are dropped from the bottom
// (oldest) so the most recent N actions are always undoable. The audit
// log keeps the long-term record.
const maxUndoStack = 500

func PushHistory(ev HistoryEvent) {
	if ev.When.IsZero() {
		ev.When = time.Now()
	}
	undoStack = append(undoStack, ev)
	if len(undoStack) > maxUndoStack {
		// Drop the oldest entries; keep the most recent maxUndoStack.
		undoStack = append(undoStack[:0], undoStack[len(undoStack)-maxUndoStack:]...)
	}
	// Clear redo stack on new action
	redoStack = nil
	AppendAudit(ev, AuditSourceUser)
}

// HistorySnapshot returns copies of the undo and redo stacks for read-only
// viewing (e.g. by the history popup). The returned slices are safe to
// hold onto — they are not aliased to the live stacks.
func HistorySnapshot() (undo, redo []HistoryEvent) {
	undo = make([]HistoryEvent, len(undoStack))
	copy(undo, undoStack)
	redo = make([]HistoryEvent, len(redoStack))
	copy(redo, redoStack)
	return undo, redo
}

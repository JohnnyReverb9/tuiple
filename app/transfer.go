package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/clipboard"
	"github.com/JohnnyReverb9/tuiple/components/filelist"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/tasks"
)

// Paste, duplicate and archive run as background tasks: a big copy shows
// its progress in the status bar, can be stopped from the tasks panel
// (&), and never freezes the window. What is decided up front — where
// each item goes, what to do about a name that is taken — is decided
// here, at once; only the copying happens in the background.

// transferStep is one item of a paste or duplicate.
type transferStep struct {
	src, dst  string
	isDir     bool
	overwrite bool // move what is at dst to the Trash first (the "overwrite" paste policy)
}

// transferDoneMsg reports how a paste or duplicate ended.
type transferDoneMsg struct {
	op      OpType // OpCopy or OpMove
	dup     bool   // a duplicate rather than a paste
	cut     bool   // the clipboard held a cut
	done    []HistoryItem
	skipped int
	err     error
}

// handlePaste plans a paste into the current directory and runs it.
func (m Model) handlePaste(items []clipboard.Item, op clipboard.OpType) (tea.Model, tea.Cmd) {
	conflict := config.Get().Files.PasteConflict
	var steps []transferStep
	skipped := 0
	for _, item := range items {
		dst := filepath.Join(m.currentPath, item.Entry.Name)
		step := transferStep{src: item.Entry.Path, dst: dst, isDir: item.Entry.IsDir}
		if there, err := os.Lstat(dst); err == nil {
			// Pasting where it was copied from: the name is taken by the
			// very item being pasted, which "overwrite" must not clear
			// away. A cut has nowhere to go, a copy gets a new name.
			policy := conflict
			if self, err := os.Lstat(step.src); err == nil && os.SameFile(self, there) {
				if op == clipboard.OpCut {
					skipped++
					continue
				}
				if policy == config.PasteOverwrite {
					policy = config.PasteRename
				}
			}
			switch policy {
			case config.PasteSkip:
				skipped++
				continue
			case config.PasteOverwrite:
				step.overwrite = true
			default:
				step.dst = uniqueDst(dst, item.Entry.IsDir)
			}
		}
		steps = append(steps, step)
	}
	if len(steps) == 0 {
		m.statusMsg = fmt.Sprintf("Nothing pasted — %d name(s) already taken", skipped)
		return m, nil
	}
	cut := op == clipboard.OpCut
	verb, opType := "Copy", OpCopy
	if cut {
		verb, opType = "Move", OpMove
	}
	title := fmt.Sprintf("%s %s → %s", verb, transferWhat(steps), filepath.Base(m.currentPath))
	return m, runTransfer(title, steps, cut, func(done []HistoryItem, err error) tea.Msg {
		return transferDoneMsg{op: opType, cut: cut, done: done, skipped: skipped, err: err}
	})
}

// duplicate copies entries next to themselves, under the first free
// name. It goes on the undo stack as a copy, which is what it is.
func (m Model) duplicate(entries []filesystem.FileEntry) (tea.Model, tea.Cmd) {
	var steps []transferStep
	for _, e := range entries {
		steps = append(steps, transferStep{src: e.Path, dst: uniqueDst(e.Path, e.IsDir), isDir: e.IsDir})
	}
	if len(steps) == 0 {
		return m, nil
	}
	m.filelist, _ = m.filelist.Update(filelist.ClearSelectionMsg{})
	title := "Duplicate " + transferWhat(steps)
	return m, runTransfer(title, steps, false, func(done []HistoryItem, err error) tea.Msg {
		return transferDoneMsg{op: OpCopy, dup: true, done: done, err: err}
	})
}

// transferWhat names what a transfer works on: the item, or how many.
func transferWhat(steps []transferStep) string {
	if len(steps) == 1 {
		return filepath.Base(steps[0].src)
	}
	return fmt.Sprintf("%d items", len(steps))
}

// runTransfer copies (or, with move, moves) each step in the background.
// Progress is by bytes for copies; a move inside one volume is a rename
// and needs none. Steps finished before a failure or a stop stay done
// and are reported, so undo can take them back.
func runTransfer(title string, steps []transferStep, move bool,
	then func([]HistoryItem, error) tea.Msg) tea.Cmd {
	var done []HistoryItem
	var jobErr error
	return tasks.RunCancellable(title,
		func(ctx context.Context, report tasks.Report) (string, error) {
			var total int64
			if !move {
				report(-1, "counting…")
				for _, s := range steps {
					b, _ := filesystem.TreeSize(s.src)
					total += b
				}
			}
			var written int64
			last := time.Time{}
			progress := func(n int64, current string) {
				written += n
				if time.Since(last) < 100*time.Millisecond {
					return // the board needs a few updates a second, not one per megabyte
				}
				last = time.Now()
				p := -1.0
				if total > 0 {
					p = float64(written) / float64(total)
				}
				report(p, filepath.Base(current))
			}
			for _, s := range steps {
				if err := ctx.Err(); err != nil {
					jobErr = err
					break
				}
				var err error
				var replaced string
				if s.overwrite {
					// To the Trash rather than gone: undo puts it back.
					if replaced, err = filesystem.Discard(s.dst); err != nil {
						jobErr = err
						break
					}
				}
				if move {
					err = filesystem.MoveTree(ctx, s.src, s.dst, progress)
				} else {
					err = filesystem.CopyTree(ctx, s.src, s.dst, progress)
				}
				if err != nil {
					jobErr = err
					if replaced != "" {
						if rerr := filesystem.RestoreFromTrash(replaced, s.dst); rerr != nil {
							jobErr = fmt.Errorf("%w (the replaced %s is in the Trash)", err, filepath.Base(s.dst))
						}
					}
					break
				}
				done = append(done, HistoryItem{Src: s.src, Dst: s.dst, IsDir: s.isDir, Replaced: replaced})
			}
			summary := fmt.Sprintf("%d of %d done", len(done), len(steps))
			if jobErr == nil && total > 0 {
				summary = fmt.Sprintf("%d item(s), %s", len(done), filesystem.FormatSize(total))
			} else if jobErr == nil {
				summary = fmt.Sprintf("%d item(s)", len(done))
			}
			if jobErr != nil && !errors.Is(jobErr, context.Canceled) {
				return summary, fmt.Errorf("%s: %w", summary, jobErr)
			}
			return summary, jobErr
		},
		func(string, error) tea.Msg { return then(done, jobErr) })
}

// finishTransfer records a finished paste or duplicate.
func (m Model) finishTransfer(msg transferDoneMsg) (tea.Model, tea.Cmd) {
	if len(msg.done) > 0 {
		PushHistory(HistoryEvent{Op: msg.op, Items: msg.done})
	}
	stopped := errors.Is(msg.err, context.Canceled)
	if msg.cut && msg.err == nil {
		clipboard.Clear()
	}
	switch {
	case stopped:
		m.statusMsg = fmt.Sprintf("Stopped after %d item(s) — u undoes them", len(msg.done))
	case msg.err != nil:
		m.statusMsg = "Error: " + msg.err.Error()
	case msg.dup && len(msg.done) == 1:
		m.statusMsg = "Duplicated as " + filepath.Base(msg.done[0].Dst)
	case msg.dup:
		m.statusMsg = fmt.Sprintf("Duplicated %d items", len(msg.done))
	case msg.skipped > 0:
		m.statusMsg = fmt.Sprintf("Pasted %d item(s), skipped %d", len(msg.done), msg.skipped)
	default:
		m.statusMsg = "Pasted successfully"
	}
	cmd := m.listCmd(filelist.RefreshListMsg{})
	if msg.dup && len(msg.done) > 0 {
		// Land on the copy: it is what the user is about to rename.
		m.filelist = m.filelist.SelectByName(filepath.Base(msg.done[len(msg.done)-1].Dst))
	}
	return m, cmd
}

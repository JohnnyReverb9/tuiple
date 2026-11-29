package tasks

import "time"

// logLimit is how many lines of output a task keeps.
const logLimit = 200

// keepFinished is how many finished tasks the board remembers.
const keepFinished = 30

// Board is the record of tasks: running ones first in start order, then
// finished ones, newest first.
type Board struct {
	tasks []Task
}

// Apply records a task message on the board.
func (b *Board) Apply(msg any) {
	switch m := msg.(type) {
	case StartedMsg:
		b.tasks = append(b.tasks, m.Task)
	case UpdateMsg:
		if t := b.find(m.ID); t != nil {
			if m.Progress >= 0 {
				t.Progress = m.Progress
			}
			if m.Line != "" {
				t.Line = m.Line
				t.Log = append(t.Log, m.Line)
				if len(t.Log) > logLimit {
					t.Log = t.Log[len(t.Log)-logLimit:]
				}
			}
		}
	case FinishedMsg:
		if t := b.find(m.ID); t != nil {
			t.Ended = time.Now()
			t.Summary = m.Summary
			t.State = Done
			t.Progress = 1
			if m.Err != nil {
				t.State = Failed
				t.Summary = m.Err.Error()
			}
		}
		b.trim()
	}
}

func (b *Board) find(id int) *Task {
	for i := range b.tasks {
		if b.tasks[i].ID == id {
			return &b.tasks[i]
		}
	}
	return nil
}

// trim forgets the oldest finished tasks beyond keepFinished.
func (b *Board) trim() {
	finished := 0
	for i := len(b.tasks) - 1; i >= 0; i-- {
		if b.tasks[i].State != Running {
			finished++
			if finished > keepFinished {
				b.tasks = append(b.tasks[:i], b.tasks[i+1:]...)
			}
		}
	}
}

// Running lists the tasks still going, oldest first.
func (b Board) Running() []Task {
	var out []Task
	for _, t := range b.tasks {
		if t.State == Running {
			out = append(out, t)
		}
	}
	return out
}

// All lists every task: running ones oldest first, then finished ones
// newest first — the order the panel shows them in.
func (b Board) All() []Task {
	out := b.Running()
	for i := len(b.tasks) - 1; i >= 0; i-- {
		if b.tasks[i].State != Running {
			out = append(out, b.tasks[i])
		}
	}
	return out
}

// LastFinished is the most recently ended task, if any.
func (b Board) LastFinished() (Task, bool) {
	var best Task
	found := false
	for _, t := range b.tasks {
		if t.State != Running && (!found || t.Ended.After(best.Ended)) {
			best, found = t, true
		}
	}
	return best, found
}

// Package tasks runs long operations — a git push, a fetch, an archive —
// in the background and keeps a record of them for the status bar and the
// background-tasks panel, the way an IDE shows indexing and pushes in its
// corner.
//
// A job runs on its own goroutine and reports progress over a channel; the
// app turns each report into a message, so the board stays current while
// the job runs and whatever started it (a popup that may since have closed)
// still gets the result.
package tasks

import (
	"context"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// State is where a task is in its life.
type State int

const (
	Running State = iota
	Done
	Failed
	Cancelled
)

// Task is one background operation as the board shows it.
type Task struct {
	ID       int
	Title    string    // "Push to origin"
	State    State     //
	Progress float64   // 0..1, or -1 while unknown
	Line     string    // the latest line of output
	Log      []string  // the tail of the output
	Summary  string    // one line on how it ended
	Started  time.Time //
	Ended    time.Time // zero while running

	// Cancellable tasks can be stopped from the panel; cancel stops them.
	Cancellable bool
	cancel      context.CancelFunc
}

// Elapsed is how long the task has run, or ran.
func (t Task) Elapsed() time.Duration {
	end := t.Ended
	if end.IsZero() {
		end = time.Now()
	}
	return end.Sub(t.Started)
}

// Report is how a job tells the board how far it got. progress is 0..1,
// or negative when unknown; line is a line of output ("" for none).
type Report func(progress float64, line string)

// Job is the work itself. Its summary (or error) is shown when it ends.
type Job func(report Report) (summary string, err error)

// CancellableJob is a job that stops early, cleaning up after itself,
// when ctx is cancelled — the panel's "stop" for copies and archives.
type CancellableJob func(ctx context.Context, report Report) (summary string, err error)

// ErrCancelled is what a cancelled job should return.
var ErrCancelled = context.Canceled

// StartedMsg, UpdateMsg and FinishedMsg carry a task's life to the app.
// StartedMsg and UpdateMsg hold the channel the next event comes on; the
// app hands it back to Next to keep listening.
type (
	StartedMsg struct {
		Task   Task
		events <-chan event
	}
	UpdateMsg struct {
		ID       int
		Progress float64
		Line     string
		events   <-chan event
	}
	FinishedMsg struct {
		ID      int
		Summary string
		Err     error
		// Then is delivered after the task is recorded as finished: the
		// result for whoever started it.
		Then tea.Msg
	}
)

type event struct {
	progress float64
	line     string
	done     bool
	summary  string
	err      error
	then     tea.Msg
}

var lastID atomic.Int64

// Run starts job in the background under title. then, if not nil, turns
// the outcome into the message that the starter of the job receives.
func Run(title string, job Job, then func(summary string, err error) tea.Msg) tea.Cmd {
	return run(title, false, func(_ context.Context, r Report) (string, error) { return job(r) }, then)
}

// RunCancellable is Run for a job that can be stopped from the panel.
func RunCancellable(title string, job CancellableJob, then func(summary string, err error) tea.Msg) tea.Cmd {
	return run(title, true, job, then)
}

func run(title string, cancellable bool, job CancellableJob, then func(string, error) tea.Msg) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithCancel(context.Background())
		id := int(lastID.Add(1))
		ch := make(chan event, 64)
		go func() {
			report := func(progress float64, line string) {
				select {
				case ch <- event{progress: progress, line: line}:
				default: // the app is behind; drop a report rather than stall the job
				}
			}
			summary, err := job(ctx, report)
			cancel()
			done := event{done: true, summary: summary, err: err}
			if then != nil {
				done.then = then(summary, err)
			}
			ch <- done
			close(ch)
		}()
		task := Task{ID: id, Title: title, State: Running, Progress: -1, Started: time.Now(),
			Cancellable: cancellable, cancel: cancel}
		return StartedMsg{Task: task, events: ch}
	}
}

// Next listens for the next event of a task: pass it the StartedMsg or
// UpdateMsg just handled.
func Next(msg tea.Msg) tea.Cmd {
	var ch <-chan event
	var id int
	switch m := msg.(type) {
	case StartedMsg:
		ch, id = m.events, m.Task.ID
	case UpdateMsg:
		ch, id = m.events, m.ID
	default:
		return nil
	}
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		if ev.done {
			return FinishedMsg{ID: id, Summary: ev.summary, Err: ev.err, Then: ev.then}
		}
		return UpdateMsg{ID: id, Progress: ev.progress, Line: ev.line, events: ch}
	}
}

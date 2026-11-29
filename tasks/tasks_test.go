package tasks

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// drive runs a task to the end the way the app does, recording on a board.
func drive(t *testing.T, cmd tea.Cmd) (Board, []tea.Msg) {
	t.Helper()
	var b Board
	var seen []tea.Msg
	msg := cmd()
	for i := 0; msg != nil && i < 1000; i++ {
		seen = append(seen, msg)
		b.Apply(msg)
		if _, done := msg.(FinishedMsg); done {
			break
		}
		msg = Next(msg)()
	}
	return b, seen
}

func TestRunReportsAndFinishes(t *testing.T) {
	type result struct{ s string }
	cmd := Run("Push main", func(report Report) (string, error) {
		report(-1, "Enumerating objects: 3, done.")
		report(0.5, "Writing objects:  50% (1/2)")
		report(1, "Writing objects: 100% (2/2), done.")
		return "pushed: main -> main", nil
	}, func(summary string, err error) tea.Msg { return result{summary} })

	b, seen := drive(t, cmd)
	fin, ok := seen[len(seen)-1].(FinishedMsg)
	if !ok || fin.Err != nil {
		t.Fatalf("last message = %#v", seen[len(seen)-1])
	}
	if r, ok := fin.Then.(result); !ok || r.s != "pushed: main -> main" {
		t.Fatalf("Then = %#v", fin.Then)
	}
	all := b.All()
	if len(all) != 1 || all[0].State != Done || all[0].Title != "Push main" || len(all[0].Log) != 3 {
		t.Fatalf("board = %+v", all)
	}
	if len(b.Running()) != 0 {
		t.Fatal("still running")
	}
}

func TestFailedTaskAndOrder(t *testing.T) {
	var b Board
	fail, _ := drive(t, Run("Fetch", func(Report) (string, error) { return "", errors.New("remote unreachable") }, nil))
	b.tasks = append(b.tasks, fail.tasks...)
	if b.All()[0].State != Failed || b.All()[0].Summary != "remote unreachable" {
		t.Fatalf("failed task = %+v", b.All()[0])
	}
	// A running task is listed before finished ones.
	b.Apply(StartedMsg{Task: Task{ID: 99, Title: "Pull", State: Running}})
	if all := b.All(); all[0].ID != 99 {
		t.Fatalf("order = %+v", all)
	}
	if last, ok := b.LastFinished(); !ok || last.Title != "Fetch" {
		t.Fatalf("LastFinished = %+v", last)
	}
}

package app

import (
	"testing"
	"time"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/tasks"
)

func TestAutoFetchSchedule(t *testing.T) {
	m := newTestModel(t, project(t)) // switches git off; on again below
	tempConfig(t, func(c *config.Config) { c.Git.Enabled, c.Git.AutoFetchMinutes = true, 10 })
	m.gitRoot = "/some/repo"
	if m.autoFetchCmd() == nil || !m.autoFetching {
		t.Fatal("a repository never fetched should be fetched")
	}
	if m.autoFetchCmd() != nil {
		t.Fatal("started a second fetch while one runs")
	}
	next, _ := m.Update(autoFetchDoneMsg{root: "/some/repo"})
	m = next.(Model)
	if m.autoFetching {
		t.Fatal("still marked as fetching")
	}
	if m.autoFetchCmd() != nil {
		t.Fatal("fetched again before the interval passed")
	}

	// Another repository has its own schedule.
	m.gitRoot = "/other/repo"
	m.lastInput = time.Now().Add(-time.Hour)
	if m.autoFetchCmd() != nil {
		t.Fatal("fetched while the user is away")
	}
	m.lastInput = time.Now()
	m.tasks.Apply(tasks.StartedMsg{Task: tasks.Task{ID: 1, Title: "Push main", State: tasks.Running}})
	if m.autoFetchCmd() != nil {
		t.Fatal("fetched alongside a running push")
	}
	m.tasks = tasks.Board{}
	if m.autoFetchCmd() == nil {
		t.Fatal("other repository: want a fetch")
	}

	// Off in the settings: never.
	m.autoFetching, m.gitRoot = false, "/third/repo"
	tempConfig(t, func(c *config.Config) { c.Git.Enabled, c.Git.AutoFetchMinutes = true, 0 })
	if m.autoFetchCmd() != nil {
		t.Fatal("fetched with auto-fetch off")
	}
}

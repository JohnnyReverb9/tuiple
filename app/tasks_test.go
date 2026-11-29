package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/x/ansi"

	"github.com/JohnnyReverb9/tuiple/components/filelist"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/tasks"
)

// A push started in the branches popup runs as a background task: the
// status bar shows it, and when the popup was closed before it finished
// the result still reaches it — reopening says how it went.
func TestPushRunsAsBackgroundTask(t *testing.T) {
	gitEnv := append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_AUTHOR_NAME=t",
		"GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	run := func(dir string, args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, gitEnv
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	bare := t.TempDir()
	run(bare, "init", "-q", "--bare", "-b", "main")
	run(dir, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	run(dir, "add", ".")
	run(dir, "commit", "-q", "-m", "first")
	run(dir, "remote", "add", "origin", bare)

	tempConfig(t, func(c *config.Config) { c.Git.Enabled = true })
	m := New(dir)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	m = next.(Model)
	m = press(t, m, "b")
	if !m.branchesPopup.IsActive() {
		t.Fatal("branches popup did not open")
	}

	// P starts the push; take only its first step (the task starting).
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("P")})
	m = next.(Model)
	started := cmd()
	if batch, ok := started.(tea.BatchMsg); ok {
		for _, c := range batch {
			if msg := c(); msg != nil {
				if _, ok := msg.(tasks.StartedMsg); ok {
					started = msg
				}
			}
		}
	}
	if _, ok := started.(tasks.StartedMsg); !ok {
		t.Fatalf("P did not start a task: %#v", started)
	}
	next, cmd = m.Update(started)
	m = next.(Model)
	if ind := m.tasksIndicator(); !strings.Contains(ind, "Push") {
		t.Fatalf("status bar corner = %q", ind)
	}

	// Close the popup while it runs, then let it finish.
	m = press(t, m, "esc")
	m = settle(t, m, cmd)
	if len(m.tasks.Running()) != 0 {
		t.Fatal("push still running")
	}
	if last, ok := m.tasks.LastFinished(); !ok || last.State != tasks.Done {
		t.Fatalf("finished task = %+v", last)
	}
	if ind := m.tasksIndicator(); !strings.Contains(ind, "✓") {
		t.Fatalf("status bar corner after = %q", ind)
	}
	if m.branchesPopup.IsActive() {
		t.Fatal("result reopened the popup")
	}

	// The panel lists it.
	m = press(t, m, "&")
	if !m.tasksPanel.IsActive() || !strings.Contains(m.View(), "Background tasks") {
		t.Fatal("& did not open the tasks panel")
	}
}

// Git state arrives in the background: right after a move it is not there
// yet, once the refresh lands the markers and the branch are.
func TestGitStatusRefreshesInTheBackground(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	cmd := exec.Command("git", "init", "-q", "-b", "trunk")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644)

	tempConfig(t, func(c *config.Config) { c.Git.Enabled = true })
	m := New(dir)
	next, c := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = settle(t, next.(Model), c)
	if m.gitBranch != "trunk" || m.gitFileStat[filepath.Join(dir, "new.txt")] != "??" {
		t.Fatalf("branch %q, files %v", m.gitBranch, m.gitFileStat)
	}
	if m.gitInFlight || m.gitWanted {
		t.Fatal("refresh left pending")
	}
}

// The tasks piece sits just left of "hidden shown", and a click on it
// opens the panel.
func TestTasksIndicatorPlacementAndClick(t *testing.T) {
	m := newTestModel(t, project(t))
	var c tea.Cmd
	m.filelist, c = m.filelist.Update(filelist.SetShowHiddenMsg{Show: true})
	m = settle(t, m, c)
	m.tasks.Apply(tasks.StartedMsg{Task: tasks.Task{ID: 1, Title: "Push main", State: tasks.Running, Progress: -1}})

	bar := m.renderStatusBar()
	plain := ansi.Strip(bar)
	push, hidden := strings.Index(plain, "Push main"), strings.Index(plain, "hidden shown")
	if push < 0 || hidden < 0 || push > hidden {
		t.Fatalf("status bar = %q", plain)
	}

	x0, x1, ok := m.tasksIndicatorSpan()
	if !ok || x1 <= x0 {
		t.Fatal("no span")
	}
	// The span lines up with where the text is drawn.
	if got := strings.TrimSpace(string([]rune(plain)[x0:x1])); !strings.Contains(got, "Push main") {
		t.Fatalf("span covers %q", got)
	}
	next, cmd := m.Update(tea.MouseMsg{X: (x0 + x1) / 2, Y: m.height - 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if !m.tasksPanel.IsActive() {
		t.Fatal("click did not open the panel")
	}
}

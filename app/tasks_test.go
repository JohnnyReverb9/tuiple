package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/x/ansi"

	"github.com/JohnnyReverb9/tuiple/clipboard"
	"github.com/JohnnyReverb9/tuiple/components/filelist"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/icons"
	"github.com/JohnnyReverb9/tuiple/tasks"
	"github.com/JohnnyReverb9/tuiple/watch"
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

// The tasks piece sits just left of the hidden-files flag, and a click on it
// opens the panel.
func TestTasksIndicatorPlacementAndClick(t *testing.T) {
	m := newTestModel(t, project(t))
	var c tea.Cmd
	m.filelist, c = m.filelist.Update(filelist.SetShowHiddenMsg{Show: true})
	m = settle(t, m, c)
	m.tasks.Apply(tasks.StartedMsg{Task: tasks.Task{ID: 1, Title: "Push main", State: tasks.Running, Progress: -1}})

	bar := m.renderStatusBar()
	plain := ansi.Strip(bar)
	push, hidden := strings.Index(plain, "Push main"), strings.Index(plain, icons.Badge(icons.Hidden, ".*"))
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

// A paste runs as a task that the panel can stop: the partial copy is
// removed and nothing goes on the undo stack for it.
func TestPasteRunsAsTaskAndStops(t *testing.T) {
	root := project(t)
	src := t.TempDir()
	big := filepath.Join(src, "big.bin")
	os.WriteFile(big, make([]byte, 64<<20), 0o644)

	m := newTestModel(t, root)
	updated, cmd := m.handlePaste([]clipboard.Item{{Entry: filesystem.FileEntry{Name: "big.bin", Path: big}}}, clipboard.OpCopy)
	m = updated.(Model)
	started, ok := cmd().(tasks.StartedMsg)
	if !ok {
		t.Fatal("paste did not start a task")
	}
	next, wait := m.Update(started)
	m = next.(Model)
	if run := m.tasks.Running(); len(run) != 1 || !run[0].Cancellable || !strings.HasPrefix(run[0].Title, "Copy big.bin") {
		t.Fatalf("running = %+v", run)
	}

	// Stop it from the panel.
	m = press(t, m, "&")
	m = press(t, m, "x")
	m = settle(t, m, wait)
	if last, ok := m.tasks.LastFinished(); !ok || last.State != tasks.Cancelled {
		t.Fatalf("finished = %+v", last)
	}
	if _, err := os.Stat(filepath.Join(root, "big.bin")); !os.IsNotExist(err) {
		t.Fatal("partial copy left in the destination")
	}
	if !strings.Contains(m.statusMsg, "Stopped") {
		t.Fatalf("status = %q", m.statusMsg)
	}
}

// M opens the System window; g on its Disk page shows the item in the list.
func TestSystemWindowOpensAndGoesTo(t *testing.T) {
	root := project(t)
	m := newTestModel(t, root)
	m = press(t, m, "M")
	if !m.systemPanel.IsActive() || !strings.Contains(m.View(), "System") {
		t.Fatal("M did not open the System window")
	}
	m = press(t, m, "2") // Disk
	m = press(t, m, "g")
	if m.systemPanel.IsActive() {
		t.Fatal("g did not close the window")
	}
	if e := m.filelist.SelectedEntry(); e == nil || filepath.Dir(e.Path) != root {
		t.Fatalf("cursor on %+v", e)
	}
}

// # tags the marked files: a digit toggles, the list shows the dot and
// the preview names the tag.
func TestFinderTagsPopup(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Finder tags are a macOS attribute")
	}
	root := project(t)
	m := newTestModel(t, root)
	m.filelist = m.filelist.SelectByName("alpha.txt")
	m = press(t, m, "#")
	if !m.tagsPopup.IsActive() {
		t.Fatal("# did not open the tags window")
	}
	m = press(t, m, "1") // Red
	tags := filesystem.ReadTags(filepath.Join(root, "alpha.txt"))
	if len(tags) != 1 || tags[0].Name != "Red" {
		t.Fatalf("tags = %+v", tags)
	}
	m = press(t, m, "esc")
	m.filelist = m.filelist.SelectByName("alpha.txt")
	if e := m.filelist.SelectedEntry(); e == nil || len(e.Tags) != 1 {
		t.Fatalf("list entry = %+v", e)
	}
	if !strings.Contains(m.View(), "●") {
		t.Fatal("no tag dot in the list")
	}

	// The same digit again removes it.
	m = press(t, m, "#")
	m = press(t, m, "1")
	if tags := filesystem.ReadTags(filepath.Join(root, "alpha.txt")); len(tags) != 0 {
		t.Fatalf("tags after toggle = %+v", tags)
	}
}

// A file created behind tuiple's back shows up through the watcher, not
// the poll — even with a popup open over the list.
func TestWatcherRefreshesTheList(t *testing.T) {
	root := project(t)
	m := newTestModel(t, root)
	if m.watcher == nil {
		t.Skip("no watcher on this system")
	}
	m.updateWatch()
	m = press(t, m, ",") // settings open on top
	os.WriteFile(filepath.Join(root, "fresh.txt"), []byte("x"), 0o644)

	msg := watch.Next(m.watcher)()
	next, cmd := m.Update(msg)
	m = settle(t, next.(Model), cmd)
	found := false
	for _, e := range m.filelist.Entries() {
		found = found || e.Name == "fresh.txt"
	}
	if !found {
		t.Fatal("new file not listed")
	}
	if !m.settingsPopup.IsActive() {
		t.Fatal("refresh closed the popup")
	}
}

// P inside the Trash puts an item back where Finder recorded it came from.
func TestPutBackFromTrash(t *testing.T) {
	home := t.TempDir()
	trash := filepath.Join(home, ".Trash")
	docs := filepath.Join(home, "Documents")
	os.MkdirAll(trash, 0o755)
	os.WriteFile(filepath.Join(trash, "note.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(trash, "stray.txt"), []byte("x"), 0o644)
	rel := strings.TrimPrefix(docs, "/") + "/"
	os.WriteFile(filepath.Join(trash, ".DS_Store"), filesystem.BuildDSStoreForTest([][3]string{
		{"note.txt", "ptbL", rel}, {"note.txt", "ptbN", "note.txt"},
	}), 0o644)

	m := newTestModel(t, trash)
	m.filelist = m.filelist.SelectByName("note.txt")
	m = press(t, m, "P")
	if _, err := os.Stat(filepath.Join(docs, "note.txt")); err != nil {
		t.Fatalf("not put back (status %q)", m.statusMsg)
	}
	m.filelist = m.filelist.SelectByName("stray.txt")
	m = press(t, m, "P")
	if !strings.Contains(m.statusMsg, "No record") {
		t.Fatalf("status = %q", m.statusMsg)
	}
	m = press(t, m, "X")
	if m.dialogMode != DialogEmptyTrash {
		t.Fatal("X did not ask to empty the Trash")
	}
	m = press(t, m, "n")
	if m.dialogMode != DialogNone {
		t.Fatal("n did not cancel")
	}
}

package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/JohnnyReverb9/tuiple/config"
)

// A click on the screen reaches the popup under it, at the right place:
// clicking a file's [ ] box in the git panel (Ctrl+G) stages the file.
func TestClickInsideGitPanelStages(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	git := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "first")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("two\n"), 0o644)

	tempConfig(t, func(c *config.Config) { c.Git.Enabled = true })
	m := New(dir)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	m = next.(Model)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	m = settle(t, next.(Model), cmd)
	if !m.gitOverlay.IsActive() {
		t.Fatal("git panel did not open")
	}

	_, bx, by, ok := m.topPopup()
	if !ok {
		t.Fatal("no popup placement")
	}
	// In the box: row 4 is the first file, columns 2–4 its [ ] box.
	x, y := bx+3, m.chromeTop()+by+4
	next, cmd = m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if got := git("diff", "--cached", "--name-only"); got != "a.txt" {
		t.Fatalf("staged = %q", got)
	}

	// A press outside the box does nothing (and does not close it).
	next, cmd = m.Update(tea.MouseMsg{X: 0, Y: m.chromeTop(), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if !m.gitOverlay.IsActive() {
		t.Fatal("click outside closed the panel")
	}
}

// Clicks reach every window at the place drawn under the pointer, in
// screen coordinates through the whole app.
func TestClicksReachEveryWindow(t *testing.T) {
	m := newTestModel(t, project(t))
	click := func(boxX, boxY int) {
		t.Helper()
		_, x, y, ok := m.topPopup()
		if !ok {
			t.Fatal("no window open")
		}
		next, cmd := m.Update(tea.MouseMsg{X: x + boxX, Y: m.chromeTop() + y + boxY,
			Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		m = settle(t, next.(Model), cmd)
	}

	// Settings: the Files tab, then the first checkbox on it, by its label.
	m = press(t, m, ",")
	click(1+len(" Settings")+4+len(" Delete ·")+2, 1)
	if m.settingsPopup.tab != tabFiles {
		t.Fatalf("settings tab = %d", m.settingsPopup.tab)
	}
	rows := m.settingsPopup.rows()
	for i, r := range rows {
		if r.kind == settingToggle {
			before := r.value(config.Get())
			click(6, 4+i)
			if after := m.settingsPopup.rows()[i].value(config.Get()); after == before {
				t.Fatalf("checkbox %q did not flip (%s)", r.label, after)
			}
			break
		}
	}
	m = press(t, m, "esc")

	// History: the "All time" tab.
	m = press(t, m, "Y")
	if !m.historyPopup.IsActive() {
		t.Fatal("history did not open")
	}
	click(1+len(" History")+4+len(" Session ")+2, 1)
	if m.historyPopup.tab != TabAllTime {
		t.Fatalf("history tab = %d", m.historyPopup.tab)
	}
	m = press(t, m, "esc")

	// Help: the Git tab, on row 2 under the frame and the title band;
	// tab labels carry icons, so positions are measured in cells.
	m = press(t, m, "?")
	tabs := helpTabs()
	x := 2 + lipgloss.Width(" "+helpTabLabel(tabs[0])+" ") + 1 + lipgloss.Width(" "+helpTabLabel(tabs[1])+" ") + 1 + 2
	next, cmd := m.Update(tea.MouseMsg{X: x, Y: 2,
		Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if m.helpTabIdx != 2 {
		t.Fatalf("help tab = %d", m.helpTabIdx)
	}
}

// Popups lay out rows by their own size, so the models the clicks reach
// must have it — not only the copies made for drawing. A click far down a
// long list in a big window lands on the row drawn there.
func TestClicksFarDownALongPopupList(t *testing.T) {
	root := project(t)
	for i := 0; i < 40; i++ {
		os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.bin", i)), make([]byte, (i+1)*100), 0o644)
	}
	m := New(root)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 190, Height: 52})
	m = next.(Model)
	m = press(t, m, "M")
	m = press(t, m, "2") // Disk: biggest first, f39.bin on top
	_, bx, by, _ := m.topPopup()

	// The 25th row of the list is far below the first 7.
	y := m.chromeTop() + by + 4 + 25
	next, cmd := m.Update(tea.MouseMsg{X: bx + 100, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if got := m.systemPanel.Cursor(); got != 25 {
		t.Fatalf("cursor = %d, want 25", got)
	}
	if want := m.systemPanel.Labels()[25]; !strings.Contains(ansi.Strip(strings.Split(m.View(), "\n")[y]), want) {
		t.Fatalf("row %d does not show %s", y, want)
	}
}

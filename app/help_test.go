package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = settle(t, next.(Model), cmd)
	}
	return m
}

// / searches every tab of the help screen at once.
func TestHelpSearch(t *testing.T) {
	m := newTestModel(t, project(t))
	next, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 50})
	m = next.(Model)
	m = press(t, m, "?")
	if !m.showHelp {
		t.Fatal("help did not open")
	}
	m = press(t, m, "/")
	// "h" and "q" are help keys; while typing they are text.
	m = typeText(t, m, "stash pop")
	view := ansi.Strip(m.View())
	if !m.showHelp || m.helpQuery != "stash pop" {
		t.Fatalf("query %q, open %v", m.helpQuery, m.showHelp)
	}
	// Found on the Git tab although Navigate is the one selected.
	if !strings.Contains(view, "Git › ") || !strings.Contains(view, "Apply / Pop / Drop") {
		t.Fatalf("results:\n%s", view)
	}
	if strings.Contains(view, "Move up") {
		t.Fatal("non-matching shortcuts still listed")
	}
	if !strings.Contains(view, "Search: stash pop") || !strings.Contains(view, "found") {
		t.Fatal("footer does not show the search")
	}

	// Several words narrow it down; each must match somewhere.
	if got := helpMatches(m.helpQuery); len(got) != 1 || got[0].items[0].desc != "Apply / Pop / Drop" {
		t.Fatalf("two words: %+v", got)
	}
	// "tab" lists the tab shortcuts, not every line of the "Log tab" section.
	for _, c := range helpMatches("tab") {
		for _, it := range c.items {
			if !strings.Contains(strings.ToLower(it.key+" "+it.desc), "tab") {
				t.Fatalf("%q matched only through its section %q", it.desc, c.title)
			}
		}
	}

	// Enter keeps the results; Esc then clears them; another Esc closes.
	m = press(t, m, "enter")
	if m.helpTyping || m.helpQuery == "" {
		t.Fatal("Enter should keep the query and stop typing")
	}
	m = press(t, m, "esc")
	if !m.showHelp || m.helpQuery != "" {
		t.Fatal("first Esc should clear the search only")
	}
	m = press(t, m, "esc")
	if m.showHelp {
		t.Fatal("second Esc should close help")
	}

	m = press(t, m, "?")
	m = press(t, m, "/")
	m = typeText(t, m, "zzzqqq")
	if !strings.Contains(ansi.Strip(m.View()), "Nothing matches") {
		t.Fatal("no-result message missing")
	}
}

// The help tabs are clicked where they are drawn, icons included.
func TestHelpTabClick(t *testing.T) {
	m := newTestModel(t, project(t))
	m = press(t, m, "?")
	row := strings.Split(ansi.Strip(m.View()), "\n")[2]
	x := strings.Index(string([]rune(row)), "Git")
	if x < 0 {
		t.Fatalf("tab row %q", row)
	}
	x = len([]rune(row[:x])) // runes ≈ cells here
	next, cmd := m.Update(tea.MouseMsg{X: x, Y: 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = settle(t, next.(Model), cmd)
	if m.helpTabIdx != 2 {
		t.Fatalf("clicked Git, tab = %d", m.helpTabIdx)
	}
}

// A help page taller than the window scrolls with the arrows.
func TestHelpScrolls(t *testing.T) {
	m := newTestModel(t, project(t))
	next, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 16})
	m = next.(Model)
	m = press(t, m, "?")
	first := ansi.Strip(m.View())
	m = press(t, m, "down")
	m = press(t, m, "down")
	if m.helpScroll != 2 || ansi.Strip(m.View()) == first {
		t.Fatalf("scroll %d, view unchanged", m.helpScroll)
	}
	m = press(t, m, "end")
	end := m.helpMaxScroll()
	if end == 0 || m.helpScroll != end {
		t.Fatalf("End: scroll %d, max %d", m.helpScroll, end)
	}
	m = press(t, m, "up")
	if m.helpScroll != end-1 {
		t.Fatalf("↑ after End: scroll %d, want %d", m.helpScroll, end-1)
	}
	m = press(t, m, "pgup")
	m = press(t, m, "home")
	if m.helpScroll != 0 || ansi.Strip(m.View()) != first {
		t.Fatal("Home did not return to the top")
	}
}

// The Neovim tab lists what the editor's own list has, for the keys chosen
// in its settings.
func TestHelpNeovimTab(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("NVIM_IDE_SETTINGS", path)
	for mode, tree := range map[string]bool{"jetbrains": true, "vim": false} {
		if err := os.WriteFile(path, []byte(`{"keys": "`+mode+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		m := newTestModel(t, project(t))
		next, _ := m.Update(tea.WindowSizeMsg{Width: 170, Height: 60})
		m = press(t, press(t, next.(Model), "?"), "4")
		view := ansi.Strip(m.View())
		if !strings.Contains(view, "Find usages") || !strings.Contains(view, "Debugger") {
			t.Fatalf("%s: shortcuts missing:\n%s", mode, view)
		}
		if strings.Contains(view, "Back to the text") != tree {
			t.Errorf("%s: the tree's keys shown: %v", mode, !tree)
		}
	}
}

package git

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func clickAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

// The commit tab: clicking a file's [ ] box stages it, clicking it again
// unstages it, and the tab titles switch tabs.
func TestPanelMouseStagesAndSwitchesTabs(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "a.txt", "changed\n")
	write(t, dir, "b.txt", "new\n")

	m := New()
	m.SetSize(120, 30)
	m.Start(dir)
	if len(m.commit.changes) != 2 {
		t.Fatalf("changes = %+v", m.commit.changes)
	}

	// Row 3 is the list header, row 4 the first file; the box is at
	// columns 2–4 (border, lead space, "[ ]").
	m, _ = m.Update(clickAt(3, 4))
	if got := sh(t, dir, "diff", "--cached", "--name-only"); got != "a.txt" {
		t.Fatalf("staged after click = %q", got)
	}
	m, _ = m.Update(clickAt(3, 4))
	if got := sh(t, dir, "diff", "--cached", "--name-only"); got != "" {
		t.Fatalf("staged after second click = %q", got)
	}

	// A click on the second row's path only selects it.
	m, _ = m.Update(clickAt(15, 5))
	if m.commit.cursor != 1 {
		t.Fatalf("cursor = %d", m.commit.cursor)
	}
	if got := sh(t, dir, "diff", "--cached", "--name-only"); got != "" {
		t.Fatalf("a plain click staged something: %q", got)
	}

	// Tabs: " Commit · Log · Stashes" from column 1.
	view := m.View()
	tabRow := strings.Split(view, "\n")[2]
	if !strings.Contains(tabRow, "Log") {
		t.Fatalf("tab row = %q", tabRow)
	}
	m, _ = m.Update(clickAt(tabX(tabLabels(), 1, 1), 2)) // on "Log"
	if m.tab != TabLog {
		t.Fatalf("tab = %d", m.tab)
	}
}

// The branches popup: a click on a tab switches view, a double click on a
// branch checks it out, a click on a folder folds it.
func TestBranchesPopupMouse(t *testing.T) {
	dir := newRepo(t)
	for _, b := range []string{"task/a", "task/b", "zeta"} {
		sh(t, dir, "branch", b)
	}
	p := NewBranches()
	p.SetSize(90, 24)
	p.Start(dir)

	rowOf := func(name string) int {
		start, _ := windowAround(p.cursor(), p.visibleCount(), 24)
		for i, r := range p.rows {
			if r.label == name {
				return 3 + i - start
			}
		}
		t.Fatalf("no row %q", name)
		return 0
	}
	y := rowOf("zeta")
	p, _ = p.Update(clickAt(10, y))
	p, _ = p.Update(clickAt(10, y))
	if current(t, dir) != "zeta" {
		t.Fatalf("double click did not check out zeta (on %q, status %q)", current(t, dir), p.status)
	}

	p, _ = p.Update(clickAt(10, rowOf("task/")))
	for _, r := range p.rows {
		if r.label == "a" {
			t.Fatal("folder did not fold on click")
		}
	}

	titles := []string{branchesTabIcons[0]() + "Branches 4", branchesTabIcons[1]() + "Remotes 0", branchesTabIcons[2]() + "Tags 0"}
	p, _ = p.Update(clickAt(tabX(titles, 1, 1), 2))
	if p.view != viewRemotes {
		t.Fatalf("view = %d", p.view)
	}
}

// tabX is a column inside tab i of a " A · B · C" line starting at x0.
func tabX(labels []string, i, x0 int) int {
	pos := x0 + 1
	for j := 0; j < i; j++ {
		pos += lipgloss.Width(labels[j]) + 3
	}
	return pos + 1
}

// The commit message box takes the theme's colours, focused or not.
func TestCommitMessageThemed(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	var m Model
	m.commit = newCommitTab()
	for _, focus := range []bool{false, true} {
		if focus {
			m.commit.message.Focus()
		}
		view := m.renderCommitMessage(60)
		if strings.Contains(view, "38;5;") || strings.Contains(view, "48;5;") {
			t.Fatalf("focus %v: fixed ANSI colours left: %q", focus, view)
		}
		if !strings.Contains(view, "│") {
			t.Fatalf("focus %v: no prompt bar", focus)
		}
	}
}

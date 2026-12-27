package app

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// press sends a message through Update, as Bubble Tea does.
func terminalSend(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

func terminalModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	m := New(t.TempDir())
	m = terminalSend(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	t.Cleanup(func() {
		if m.terminal.term != nil {
			m.terminal.term.Close()
		}
	})
	return m
}

func TestTerminalPanelKeepsTheFrame(t *testing.T) {
	m := terminalModel(t)
	full := m.contentHeight()
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	if m.terminal.term == nil || !m.terminal.focused {
		t.Fatalf("not open: %q", m.statusMsg)
	}
	defer m.terminal.term.Close()
	for _, h := range []int{30, 12, 8, 50} {
		m = terminalSend(t, m, tea.WindowSizeMsg{Width: 100, Height: h})
		view := m.View()
		if got := lipgloss.Height(view); got != h {
			t.Errorf("window of %d rows drawn in %d", h, got)
		}
		for _, line := range strings.Split(view, "\n") {
			if w := ansi.StringWidth(line); w > 100 {
				t.Errorf("height %d: a line of %d cells: %q", h, w, ansi.Strip(line))
			}
		}
	}
	m = terminalSend(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	// Ctrl+\ leaves the panel up, Option+F12 hides it; the shell stays.
	shell := m.terminal.term
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyCtrlBackslash})
	if !m.terminal.open || m.terminal.focused {
		t.Fatal("Ctrl+\\ should only move the focus")
	}
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true}) // focus again
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	if m.terminal.open || m.contentHeight() != full {
		t.Fatal("still there")
	}
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	if m.terminal.term != shell {
		t.Fatal("hiding ended the shell")
	}

	// A popup takes the whole area, over the terminal too.
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyCtrlBackslash})
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(",")})
	if got := lipgloss.Height(m.View()); got != 30 || !m.settingsPopup.IsActive() {
		t.Fatalf("with a popup: %d rows", got)
	}
}

func TestTerminalMouse(t *testing.T) {
	m := terminalModel(t)
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	defer m.terminal.term.Close()
	click := func(x, y int) tea.MouseMsg {
		return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
	}
	m = terminalSend(t, m, click(40, 5))
	if m.terminal.focused {
		t.Fatal("a click on the files should take the focus there")
	}
	m = terminalSend(t, m, click(40, m.terminalTop()+2))
	if !m.terminal.focused {
		t.Fatal("a click on the terminal should give it the focus")
	}

	rows, top := m.terminalRows(), m.terminalTop()
	m = terminalSend(t, m, click(40, top))
	m = terminalSend(t, m, tea.MouseMsg{X: 40, Y: top - 3, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion})
	m = terminalSend(t, m, tea.MouseMsg{X: 40, Y: top - 3, Action: tea.MouseActionRelease})
	if m.terminalRows() != rows+3 || m.terminalTop() != top-3 {
		t.Fatalf("dragged by 3: %d rows, was %d", m.terminalRows(), rows)
	}
	m = terminalSend(t, m, click(98, m.terminalTop()))
	if m.terminal.open {
		t.Fatal("the cross should hide the panel")
	}
}

func TestTerminalExitClosesPanelAndQuitAsks(t *testing.T) {
	m := terminalModel(t)
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	term := m.terminal.term
	term.Input([]byte("sleep 60\r"))
	for deadline := time.Now().Add(8 * time.Second); term.Running() != "sleep"; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("sleep never started")
		}
	}
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyCtrlBackslash})
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if m.dialogMode != DialogQuit || !strings.Contains(ansi.Strip(m.View()), "Running in the terminal: sleep") {
		t.Fatalf("quit without asking:\n%s", ansi.Strip(m.View()))
	}
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})

	term.Close()
	<-term.Done()
	m = terminalSend(t, m, terminalExitedMsg{term})
	if m.terminal.open || m.terminal.term != nil {
		t.Fatal("the panel outlived the shell")
	}
	if _, err := os.Stat(m.currentPath); err != nil {
		t.Fatal(err)
	}
}

// Every tab has a terminal of its own: switching shows that tab's, hidden
// or not, and the others go on working.
func TestTerminalPerTab(t *testing.T) {
	m := terminalModel(t)
	other := t.TempDir()
	t.Cleanup(func() {
		for _, term := range m.terminal.all() {
			term.Close()
		}
	})
	key := func(k tea.KeyMsg) { t.Helper(); m = terminalSend(t, m, k) }
	toggle := tea.KeyMsg{Type: tea.KeyF12, Alt: true}

	key(toggle)
	first := m.terminal.term
	first.Input([]byte("sleep 60\r"))
	wait := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(8 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	wait("sleep never started", func() bool { return first.Running() == "sleep" })

	// A new tab, opened with the panel on screen, gets a shell in its folder.
	next, cmd := m.openTab(other, "")
	m = next
	second := m.terminal.term
	if cmd == nil || second == nil || second == first || !m.terminal.open || m.terminal.focused {
		t.Fatalf("new tab: open %v, focused %v, same shell %v", m.terminal.open, m.terminal.focused, second == first)
	}
	second.Input([]byte("basename \"$PWD\"\r"))
	name := other[strings.LastIndex(other, "/")+1:]
	wait("the new shell is not in the tab's folder", func() bool {
		return strings.Contains(ansi.Strip(second.View(false)), "\n"+name)
	})
	if first.Running() != "sleep" {
		t.Fatal("the first tab's program ended")
	}

	// Hidden here, shown there: each tab keeps its own state.
	key(toggle)
	key(toggle)
	if m.terminal.open {
		t.Fatal("not hidden")
	}
	m, _ = m.switchTab(0)
	if m.terminal.term != first || !m.terminal.open {
		t.Fatal("the first tab's terminal did not come back")
	}
	m, _ = m.switchTab(1)
	if m.terminal.term != second || m.terminal.open {
		t.Fatal("a hidden terminal came up by itself")
	}

	// Quitting and closing the tab both ask about the program in the other tab.
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if m.dialogMode != DialogQuit {
		t.Fatal("quit without asking")
	}
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	m, _ = m.closeTab(0)
	if m.dialogMode != DialogCloseTab || len(m.tabs) != 2 || !strings.Contains(ansi.Strip(m.View()), "sleep") {
		t.Fatal("closed a busy tab without asking")
	}
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if len(m.tabs) != 1 || m.terminal.term != second {
		t.Fatalf("%d tabs", len(m.tabs))
	}
	wait("the closed tab's shell lives on", first.Exited)

	// The shell of a tab in the background may end too.
	m, _ = m.openTab(t.TempDir(), "")
	second.Close()
	wait("no exit", second.Exited)
	m = terminalSend(t, m, terminalExitedMsg{second})
	if m, _ = m.switchTab(0); m.terminal.term != nil || m.terminal.open {
		t.Fatal("an ended shell came back")
	}
}

// Output of a tab in the background is not followed; back in front, it is.
func TestTerminalWaitsAgainAfterTabSwitch(t *testing.T) {
	m := terminalModel(t)
	m = terminalSend(t, m, tea.KeyMsg{Type: tea.KeyF12, Alt: true})
	term := m.terminal.term
	m, _ = m.openTab(t.TempDir(), "")
	t.Cleanup(func() {
		for _, x := range m.terminal.all() {
			x.Close()
		}
	})
	next, cmd := m.Update(terminalChangedMsg{term})
	if m = next.(Model); cmd != nil {
		t.Fatal("a hidden tab keeps the screen busy")
	}
	m, _ = m.switchTab(0)
	if m.terminal.term != term || !m.terminal.waiting {
		t.Fatal("nobody waits for the output")
	}
}

// Every key that leads out of the terminal is recognised on the wire as
// iTerm2 sends it; one that is not would be typed into the shell instead.
func TestKeysOutOfTheTerminal(t *testing.T) {
	var got []string
	for _, seq := range terminalEscapes() {
		got = append(got, string(seq))
	}
	for name, seq := range map[string]string{
		"Cmd+J": "\x1b[106;9u", "Cmd+Shift+J": "\x1b[106;10u",
		"Option+F12": "\x1b[24;3~", "Ctrl+\\": "\x1c",
	} {
		if !slices.Contains(got, seq) {
			t.Errorf("%s (%q) goes to the shell", name, seq)
		}
	}
}

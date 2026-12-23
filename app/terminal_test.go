package app

import (
	"os"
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
	if m.dialogMode != DialogQuit || !strings.Contains(ansi.Strip(m.View()), "sleep is running in the terminal") {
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

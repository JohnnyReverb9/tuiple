package app

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/components/terminal"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/keys"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// The built-in terminal: a shell in a panel under the files, as in an
// IDE. It opens in the current directory and keeps running while hidden;
// leaving the shell (exit, Ctrl+D) closes the panel.
//
// Every tab has a terminal of its own. The one of the tab in front lives in
// m.terminal; the others wait in parked and go on working there.
//
// While it has the focus every key goes to the shell except the two that
// lead back: one hides the panel, the other only moves the focus.

type terminalPane struct {
	tabTerminal
	tab    int64                 // the tab it belongs to: its list's ID
	parked map[int64]tabTerminal // those of the other tabs

	router  *terminal.Router // nil in tests: keys then cannot be diverted
	focused bool

	rows     int // height set by dragging, 0: from the settings
	dragging bool

	drawn   time.Time // when output was last drawn
	profile string    // the iTerm2 profile last switched to
}

// tabTerminal is what one tab remembers.
type tabTerminal struct {
	term    *terminal.Terminal
	open    bool
	used    bool // was opened here: whether it shows is up to this tab
	waiting bool // a command is waiting for its next output
}

type (
	terminalChangedMsg struct{ term *terminal.Terminal }
	terminalExitedMsg  struct{ term *terminal.Terminal }
)

// terminalFrame is the least time between two redraws for output: a
// program printing without pause must not keep the panels busy.
const terminalFrame = 16 * time.Millisecond

// WithInput lets the built-in terminal take over the keyboard.
func (m Model) WithInput(r *terminal.Router) Model {
	m.terminal.router = r
	return m
}

// next waits for the shell to print something or exit.
func (p terminalPane) next() tea.Cmd {
	t, drawn := p.term, p.drawn
	return func() tea.Msg {
		select {
		case <-t.Changed():
			if wait := terminalFrame - time.Since(drawn); wait > 0 {
				time.Sleep(wait)
			}
			return terminalChangedMsg{t}
		case <-t.Done():
			return terminalExitedMsg{t}
		}
	}
}

// terminalMsg handles the messages of the built-in terminal.
func (m Model) terminalMsg(msg tea.Msg) (Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case terminalChangedMsg:
		if msg.term != m.terminal.term {
			// Nobody sees it; the wait resumes when its tab comes back.
			for id, t := range m.terminal.parked {
				if t.term == msg.term {
					t.waiting = false
					m.terminal.parked[id] = t
				}
			}
			return m, nil, true
		}
		m.terminal.drawn = time.Now()
		if m.terminal.focused {
			m.lastInput = m.terminal.drawn // someone is at the keyboard
		}
		return m, m.terminal.next(), true
	case terminalExitedMsg:
		if msg.term == m.terminal.term {
			m.terminal.term = nil
			m.terminal.open, m.terminal.focused = false, false
			m.updateSizes()
		}
		for id, t := range m.terminal.parked {
			if t.term == msg.term {
				m.terminal.parked[id] = tabTerminal{used: true}
			}
		}
		return m, nil, true
	}
	return m, nil, false
}

// openTerminal shows the panel and gives it the keyboard, starting a
// shell in the current directory when none is running.
func (m Model) openTerminal() (Model, tea.Cmd) {
	cmd := m.showTerminal()
	m.terminal.focused = m.terminal.open
	m.updateSizes()
	return m, cmd
}

// showTerminal is openTerminal without the keyboard.
func (m *Model) showTerminal() tea.Cmd {
	var cmd tea.Cmd
	m.terminal.tab, m.terminal.used = m.filelist.ID(), true
	if m.terminal.term == nil {
		m.terminal.open = true // the size depends on it
		t, err := terminal.Start(terminal.Options{
			Shell:  config.Get().Shell(),
			Dir:    m.currentPath,
			Width:  m.width,
			Height: m.terminalRows(),
			Dark:   isDark(config.Get()),
		})
		if err != nil {
			m.terminal.open = false
			m.statusMsg = "terminal: " + err.Error()
			return nil
		}
		m.terminal.term = t
		m.terminal.waiting = true
		cmd = tea.Batch(m.terminal.next(), func() tea.Msg {
			<-t.Done() // also while another tab is in front
			return terminalExitedMsg{t}
		})
	}
	m.terminal.open = true
	return cmd
}

// followTab brings the terminal of the tab now in front, with the keyboard
// on the files. A tab that never had one gets one while the panel is on
// screen, so the panel is always about the tab above it.
func (m *Model) followTab() tea.Cmd {
	p := &m.terminal
	tab := m.filelist.ID()
	if p.tab == tab {
		return nil
	}
	showing := p.open
	if p.used {
		if p.parked == nil {
			p.parked = map[int64]tabTerminal{}
		}
		p.parked[p.tab] = p.tabTerminal
	}
	p.tabTerminal, p.tab = p.parked[tab], tab
	delete(p.parked, tab)
	p.focused, p.dragging = false, false
	if !p.used && showing {
		return m.showTerminal()
	}
	if p.term != nil && !p.waiting {
		p.waiting = true
		return p.next()
	}
	return nil
}

// tabTerminalOf is the terminal of the tab with this list.
func (p terminalPane) tabTerminalOf(tab int64) tabTerminal {
	if tab == p.tab {
		return p.tabTerminal
	}
	return p.parked[tab]
}

// dropTab ends the terminal of a tab that is being closed.
func (p *terminalPane) dropTab(tab int64) {
	if t := p.tabTerminalOf(tab); t.term != nil {
		t.term.Close()
	}
	if tab == p.tab {
		p.tabTerminal, p.focused = tabTerminal{}, false
	}
	delete(p.parked, tab)
}

// all lists every running terminal, the one in front first.
func (p terminalPane) all() []*terminal.Terminal {
	var out []*terminal.Terminal
	if p.term != nil {
		out = append(out, p.term)
	}
	for _, t := range p.parked {
		if t.term != nil {
			out = append(out, t.term)
		}
	}
	return out
}

// toggleTerminal is the show / hide key: a visible terminal without the
// focus gets it first.
func (m Model) toggleTerminal() (Model, tea.Cmd) {
	if m.terminal.open && m.terminal.focused {
		m.terminal.open, m.terminal.focused = false, false
		m.updateSizes()
		return m, nil
	}
	return m.openTerminal()
}

// switchTerminal moves the focus between the files and the terminal.
func (m Model) switchTerminal() (Model, tea.Cmd) {
	if m.terminal.open && m.terminal.focused {
		m.terminal.focused = false
		m.updateFocus()
		return m, nil
	}
	return m.openTerminal()
}

// terminalBusy names what is running in the terminals of all tabs, if
// anything; quitting would end it.
func (m Model) terminalBusy() string {
	var names []string
	for _, t := range m.terminal.all() {
		if name := t.Running(); name != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// tabBusy names what is running in one tab's terminal.
func (m Model) tabBusy(idx int) string {
	if t := m.terminal.tabTerminalOf(m.tabs[idx].ID()).term; t != nil {
		return t.Running()
	}
	return ""
}

// ── Layout ─────────────────────────────────────────────────────────────

// terminalRows is the height of the terminal's screen, 0 when hidden. The
// panels above keep at least a few rows.
func (m Model) terminalRows() int {
	if !m.terminal.open {
		return 0
	}
	rows := m.terminal.rows
	if rows == 0 {
		rows = m.height * config.Get().UI.TerminalHeight / 100
	}
	return max(min(max(rows, 3), m.areaHeight()-1-5), 1)
}

// terminalTop is the screen row of the terminal's title.
func (m Model) terminalTop() int { return m.chromeTop() + m.contentHeight() }

// syncTerminal brings the outside in line with the model after every
// message: who gets the keyboard, how large the shell's window is, which
// iTerm2 profile (that is, which Cmd keys) the session has.
func (m *Model) syncTerminal() {
	p := &m.terminal
	if p.term != nil && p.open && m.width > 0 {
		p.term.Resize(m.width, m.terminalRows())
	}
	typing := p.term != nil && p.open && p.focused && !m.modalActive() && !m.showHelp
	if p.router != nil {
		if typing {
			p.router.Route(p.term.Input, terminalEscapes())
		} else {
			p.router.Route(nil, nil)
		}
	}

	home := os.Getenv("ITERM_PROFILE")
	if home == "" || p.router == nil {
		return
	}
	want := home
	if typing && p.term.Profile() != "" {
		want = p.term.Profile()
	}
	if p.profile == "" {
		p.profile = home
	}
	if want != p.profile {
		p.profile = want
		fmt.Fprintf(os.Stdout, "\x1b]1337;SetProfile=%s\a", strings.Map(printable, want))
	}
}

// printable drops control characters: the name comes from a program
// inside and must not smuggle sequences out.
func printable(r rune) rune {
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
		return -1
	}
	return r
}

// terminalEscapes lists what the keys that lead out of the terminal look
// like on the wire.
func terminalEscapes() [][]byte {
	var out [][]byte
	for _, b := range keys.All() {
		if b.Action == keys.Terminal || b.Action == keys.TerminalFocus {
			for _, k := range b.Keys {
				out = append(out, keySequences(k)...)
			}
		}
	}
	if len(out) == 0 { // both unbound: there has to be a way out
		out = keySequences("ctrl+\\")
	}
	return out
}

// keySequences is what a terminal sends for a key name: Ctrl+letter and
// the like, Cmd+key and Cmd+Shift+key as the iTerm2 profile spells it, Option+key, and
// function keys with or without Option.
func keySequences(name string) [][]byte {
	functionKeys := map[string]string{
		"f1": "11", "f2": "12", "f3": "13", "f4": "14", "f5": "15", "f6": "17",
		"f7": "18", "f8": "19", "f9": "20", "f10": "21", "f11": "23", "f12": "24",
	}
	if c, ok := strings.CutPrefix(name, "ctrl+"); ok && len(c) == 1 {
		return [][]byte{{c[0] & 0x1f}, fmt.Appendf(nil, "\x1b[%d;5u", c[0])}
	}
	if c, ok := strings.CutPrefix(name, "cmd+shift+"); ok && len(c) == 1 {
		return [][]byte{fmt.Appendf(nil, "\x1b[%d;10u", c[0])}
	}
	if c, ok := strings.CutPrefix(name, "cmd+"); ok && len(c) == 1 {
		return [][]byte{fmt.Appendf(nil, "\x1b[%d;9u", c[0])}
	}
	if c, ok := strings.CutPrefix(name, "alt+"); ok {
		if n, ok := functionKeys[c]; ok {
			return [][]byte{[]byte("\x1b[" + n + ";3~"), []byte("\x1b\x1b[" + n + "~")}
		}
		if len(c) == 1 {
			return [][]byte{[]byte("\x1b" + c)}
		}
	}
	if n, ok := functionKeys[name]; ok {
		return [][]byte{[]byte("\x1b[" + n + "~")}
	}
	return nil
}

// ── Drawing ────────────────────────────────────────────────────────────

const terminalClose = "✕"

// renderTerminal draws the title and the screen under it.
func (m Model) renderTerminal() string {
	line := theme.Separator
	name := lipgloss.NewStyle().Foreground(theme.FgDimColor)
	if m.terminal.focused {
		name = lipgloss.NewStyle().Foreground(theme.AccentBlue).Bold(true)
	}
	title := " Terminal "
	left := line.Render("──") + name.Render(title)
	if t := m.terminal.term.Title(); t != "" {
		left += theme.Dim.Render(t + " ")
	}
	hint := ""
	if n := m.terminal.term.Scrolled(); n > 0 {
		hint = fmt.Sprintf(" ↑ %d lines ", n)
	} else if m.terminal.focused {
		hint = " " + terminalKey(keys.Terminal, "hide") + "  ·  " + terminalKey(keys.TerminalFocus, "files") + " "
	}
	right := theme.Dim.Render(hint) + theme.Dim.Render(" "+terminalClose+" ")

	if room := m.width - lipgloss.Width(right); lipgloss.Width(left) > room {
		left = clip(left, max(room, 0))
	}
	gap := max(0, m.width-lipgloss.Width(left)-lipgloss.Width(right))
	return clip(left+line.Render(strings.Repeat("─", gap))+right, m.width) + "\n" +
		m.terminal.term.View(m.terminal.focused && !m.modalActive())
}

// terminalKey is "⌘J hide": the first key of an action and what for.
func terminalKey(action keys.Action, what string) string {
	for _, b := range keys.All() {
		if b.Action == action && len(b.Keys) > 0 {
			return strings.Replace(keys.Pretty(b.Keys[0]), "Alt+", "Option+", 1) + " " + what
		}
	}
	return what
}

// ── Mouse ──────────────────────────────────────────────────────────────

// terminalMouse handles the mouse over the panel: the title resizes it
// and closes it, the rest belongs to the program inside. handled is false
// for events elsewhere; a click there takes the focus back to the files.
func (m Model) terminalMouse(msg tea.MouseMsg) (Model, tea.Cmd, bool) {
	if !m.terminal.open || m.terminal.term == nil {
		return m, nil, false
	}
	press := msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft

	if m.terminal.dragging {
		switch msg.Action {
		case tea.MouseActionMotion:
			m.terminal.rows = max(m.height-2-msg.Y-1, 3)
			m.updateSizes()
		default:
			m.terminal.dragging = false
			if m.terminal.rows > 0 {
				percent := (m.terminalRows()*100 + m.height/2) / m.height
				_ = config.Update(func(c *config.Config) { c.UI.TerminalHeight = percent })
			}
		}
		return m, nil, true
	}

	top := m.terminalTop()
	switch {
	case msg.Y < top || msg.Y > top+m.terminalRows():
		if press && m.terminal.focused {
			m.terminal.focused = false
			m.updateFocus()
		}
		return m, nil, false
	case msg.Y == top:
		if press && msg.X >= m.width-3 {
			m.terminal.open, m.terminal.focused = false, false
			m.updateSizes()
		} else if press {
			m.terminal.dragging = true
		}
		return m, nil, true
	}
	if press && !m.terminal.focused {
		m.terminal.focused = true
		m.updateFocus()
	}
	m.terminal.term.Mouse(msg, msg.X, msg.Y-top-1)
	return m, nil, true
}

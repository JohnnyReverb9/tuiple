// Package system is the System window (M): what the machine is doing.
// Processes, like htop; Disk, what takes the space, like ncdu; Services,
// Docker containers and Homebrew services. Everything is read in the
// background, and the slow actions (starting a container) run as tasks.
package system

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/display"
	"github.com/JohnnyReverb9/tuiple/icons"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Tab is a page of the window.
type Tab int

const (
	TabProcesses Tab = iota
	TabDisk
	TabServices
)

var tabTitles = []string{"Processes", "Disk", "Services"}

// tabLabels are the tab titles with their icons, as drawn.
func tabLabels() []string {
	return []string{icons.Sym(icons.CPU) + "Processes", icons.Sym(icons.Disk) + "Disk", icons.Sym(icons.Services) + "Services"}
}

// GoToMsg asks the app to show path in the file list.
type GoToMsg struct{ Path string }

// Model is the System window.
type Model struct {
	active bool
	tab    Tab
	width  int
	height int

	status    string
	statusErr bool
	confirm   *confirmation // a y/n question owning the keyboard

	proc processes
	disk disk
	svc  services

	lastClick     string
	lastClickTime time.Time
}

// confirmation is a pending y/n question; yes runs on y.
type confirmation struct {
	question string
	yes      func(m *Model) tea.Cmd
}

// New returns a closed System window.
func New() Model { return Model{} }

func (m *Model) SetSize(w, h int) { m.width, m.height = w, h }
func (m Model) IsActive() bool    { return m.active }

// Stop closes the window and keeps the folder sizes it measured.
func (m *Model) Stop() {
	m.active = false
	go SaveSizeCache()
}

// Start opens the window; the Disk page starts at dir.
func (m *Model) Start(dir string) tea.Cmd {
	m.active = true
	m.status, m.statusErr, m.confirm = "", false, nil
	m.disk.root = dir
	m.svc.logs, m.svc.logsFor = nil, "" // last time's logs are stale
	m.proc.picked, m.proc.cursor = false, 0
	return tea.Batch(m.proc.load(), m.disk.open(dir), m.svc.load())
}

// ── Layout ─────────────────────────────────────────────────────────────

// innerSize is the width inside the border and the height of the page
// (box minus border, title, tabs, status and footer).
func (m Model) innerSize() (w, h int) {
	w = max(60, min(m.width-4, 130))
	h = max(8, m.height-2-4)
	return w, h
}

// Rows of the box: 0 border, 1 title, 2 tabs, 3 the page's header row,
// 4.. the page's rows.
const firstRow = 4

// View renders the window.
func (m Model) View() string {
	if !m.active {
		return ""
	}
	w, h := m.innerSize()
	title := lipgloss.NewStyle().Background(theme.AccentCyan).Foreground(theme.BgColor).Bold(true).
		Width(w).Render("  System")
	var tabs []string
	for i, t := range tabLabels() {
		label := " " + t + " "
		if Tab(i) == m.tab {
			tabs = append(tabs, lipgloss.NewStyle().Foreground(theme.AccentCyan).Bold(true).Underline(true).Render(label))
		} else {
			tabs = append(tabs, theme.Dim.Render(label))
		}
	}
	tabLine := lipgloss.NewStyle().Width(w).Render(" " + strings.Join(tabs, theme.Dim.Render("·")))

	var page []string
	switch m.tab {
	case TabProcesses:
		page = m.proc.view(w, h)
	case TabDisk:
		page = m.disk.view(w, h)
	case TabServices:
		page = m.svc.view(w, h)
	}
	for len(page) < h {
		page = append(page, strings.Repeat(" ", w))
	}
	page = page[:h]

	status := strings.Repeat(" ", w)
	switch {
	case m.confirm != nil:
		status = lipgloss.NewStyle().Foreground(theme.AccentRed).Bold(true).Width(w).Render(" " + m.confirm.question + " (y/n)")
	case m.status != "":
		style := lipgloss.NewStyle().Foreground(theme.AccentGreen)
		if m.statusErr {
			style = style.Foreground(theme.AccentRed)
		}
		status = style.Width(w).MaxWidth(w).Render(" " + m.status)
	}
	footer := lipgloss.NewStyle().Foreground(theme.FgDimColor).Background(theme.BgDarkColor).Width(w).MaxWidth(w).
		Render(" " + m.hints())

	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.AccentCyan).
		Render(lipgloss.JoinVertical(lipgloss.Left, title, tabLine, strings.Join(page, "\n"), status, footer))
}

func (m Model) hints() string {
	switch m.tab {
	case TabProcesses:
		return "s sort  ·  x terminate  ·  K force-kill  ·  Tab page  ·  Esc close"
	case TabDisk:
		return "Enter open  ·  ⌫ up  ·  d to Trash  ·  g show in list  ·  Tab page  ·  Esc close"
	}
	return "s start/stop  ·  r restart  ·  l logs  ·  Tab page  ·  Esc close"
}

// ── Input ──────────────────────────────────────────────────────────────

// Update handles keys, mouse (in box coordinates) and background results.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	// Background results land even while the window is closed, so a
	// refresh in flight never leaves stale state.
	switch msg := msg.(type) {
	case procsMsg:
		m.proc.apply(msg)
		if m.active {
			return m, m.proc.tick()
		}
		return m, nil
	case procTickMsg:
		if m.active && m.tab == TabProcesses {
			return m, m.proc.load()
		}
		m.proc.ticking = false
		return m, nil
	case diskListMsg, diskSizeMsg:
		return m, m.disk.apply(msg)
	case servicesMsg:
		m.svc.apply(msg)
		return m, nil
	case logsMsg:
		m.svc.logs, m.svc.logsFor = msg.lines, msg.name
		return m, nil
	case actionDoneMsg:
		m.status, m.statusErr = msg.status, msg.err
		return m, m.svc.load()
	}
	if !m.active {
		return m, nil
	}
	if mouse, ok := msg.(tea.MouseMsg); ok {
		return m.handleMouse(mouse)
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if m.confirm != nil {
		c := m.confirm
		m.confirm = nil
		if s := key.String(); s == "y" || s == "Y" {
			return m, c.yes(&m)
		}
		m.status, m.statusErr = "cancelled", false
		return m, nil
	}
	switch key.String() {
	case "esc", "q", "M":
		m.Stop()
		return m, nil
	case "tab", "right":
		return m.setTab((m.tab + 1) % Tab(len(tabTitles)))
	case "shift+tab", "left":
		return m.setTab((m.tab + Tab(len(tabTitles)) - 1) % Tab(len(tabTitles)))
	case "1", "2", "3":
		return m.setTab(Tab(key.String()[0] - '1'))
	}
	switch m.tab {
	case TabProcesses:
		return m.procKey(key.String())
	case TabDisk:
		return m.diskKey(key.String())
	}
	return m.svcKey(key.String())
}

func (m Model) setTab(t Tab) (Model, tea.Cmd) {
	m.tab = t
	if t == TabProcesses {
		return m, m.proc.load()
	}
	return m, nil
}

func (m *Model) ask(question string, yes func(m *Model) tea.Cmd) {
	m.confirm = &confirmation{question: question, yes: yes}
}

// double records a click on key and reports whether it completes a double
// click.
func (m *Model) double(key string) bool {
	hit := m.lastClick == key && time.Since(m.lastClickTime) < 450*time.Millisecond
	m.lastClick, m.lastClickTime = key, time.Now()
	if hit {
		m.lastClick = ""
	}
	return hit
}

func (m Model) handleMouse(msg tea.MouseMsg) (Model, tea.Cmd) {
	dir := 0
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		dir = -1
	case tea.MouseButtonWheelDown:
		dir = 1
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress || m.confirm != nil {
			return m, nil
		}
	default:
		return m, nil
	}
	if dir != 0 {
		m.move(dir)
		m.disk.moved = m.disk.moved || m.tab == TabDisk
		m.proc.picked = m.proc.picked || m.tab == TabProcesses
		return m, nil
	}
	if msg.Y == 2 { // the tabs: " Processes · Disk · Services"
		pos := 2
		for i, t := range tabLabels() {
			if w := lipgloss.Width(t) + 2; msg.X >= pos && msg.X < pos+w {
				return m.setTab(Tab(i))
			} else {
				pos += w + 1
			}
		}
		return m, nil
	}
	_, h := m.innerSize()
	row, visible := msg.Y-firstRow, h-1
	if m.tab == TabProcesses { // the charts sit above the table
		row -= chartRows
		visible -= chartRows
	}
	if row < 0 || row >= visible {
		return m, nil
	}
	idx, ok := m.rowIndex(row, visible)
	if !ok {
		return m, nil
	}
	m.setCursor(idx)
	m.disk.moved = m.disk.moved || m.tab == TabDisk
	m.proc.picked = m.proc.picked || m.tab == TabProcesses
	if m.double(fmt.Sprintf("%d:%d", m.tab, idx)) && m.tab == TabDisk {
		return m.diskKey("enter")
	}
	return m, nil
}

// rowIndex maps a page row (0 = first item row) to an item index.
func (m Model) rowIndex(row, visible int) (int, bool) {
	var cursor, total int
	switch m.tab {
	case TabProcesses:
		cursor, total = m.proc.cursor, len(m.proc.shown())
	case TabDisk:
		cursor, total = m.disk.cursor, len(m.disk.entries)
	default:
		cursor, total = m.svc.cursor, m.svc.count()
	}
	start, end := window(cursor, total, visible)
	i := start + row
	return i, i < end
}

func (m *Model) setCursor(i int) {
	switch m.tab {
	case TabProcesses:
		m.proc.cursor = i
	case TabDisk:
		m.disk.cursor = i
	default:
		m.svc.cursor = i
	}
}

func (m *Model) move(dir int) {
	switch m.tab {
	case TabProcesses:
		m.proc.cursor = clampIdx(m.proc.cursor+dir, len(m.proc.shown()))
	case TabDisk:
		m.disk.cursor = clampIdx(m.disk.cursor+dir, len(m.disk.entries))
	default:
		m.svc.cursor = clampIdx(m.svc.cursor+dir, m.svc.count())
	}
}

// ── Helpers ────────────────────────────────────────────────────────────

func clampIdx(i, n int) int { return min(max(i, 0), max(0, n-1)) }

// window is the [start, end) slice of total items to show: the top of
// the list while the cursor is on screen, scrolled just enough otherwise.
func window(cursor, total, visible int) (int, int) {
	if total <= visible {
		return 0, total
	}
	start := min(max(0, cursor-visible+1), total-visible)
	return start, start + visible
}

func pad(s string, w int) string {
	return lipgloss.NewStyle().Width(w).MaxWidth(w).Render(s)
}

// cut fits s into w cells, cleaned of anything a terminal would act on.
func cut(s string, w int) string { return display.Line(s, w) }

// row draws one list row; the selected one on the cursor colour. Coloured
// pieces inside text (a status dot, a size bar) end with a reset that
// would also end the background, so the background is put back after
// each one — otherwise the cursor bar breaks wherever a colour was.
func row(selected bool, text string, w int) string {
	style := lipgloss.NewStyle().Width(w).MaxWidth(w)
	if selected {
		bg := lipgloss.NewStyle().Background(theme.BgSelected).Render("\x00")
		if i := strings.IndexByte(bg, 0); i > 0 {
			text = strings.ReplaceAll(text, "\x1b[0m", "\x1b[0m"+bg[:i])
		}
		style = style.Background(theme.BgSelected).Bold(true)
	}
	return style.Render(text)
}

// Handles reports whether msg is a background result of this window. The
// app hands those over even while the window is closed.
func Handles(msg tea.Msg) bool {
	switch msg.(type) {
	case procsMsg, procTickMsg, diskListMsg, diskSizeMsg, servicesMsg, logsMsg, actionDoneMsg:
		return true
	}
	return false
}

// ProcCursor is the selected process row (for tests).
func (m Model) ProcCursor() int { return m.proc.cursor }

// Tab, DiskCursor and DiskPath expose state for tests.
func (m Model) Tab() Tab         { return m.tab }
func (m Model) DiskCursor() int  { return m.disk.cursor }
func (m Model) DiskPath() string { return m.disk.path }

// Labels lists the current page's items as they are named on screen, and
// Cursor the selected one (for tests).
func (m Model) Labels() []string {
	var out []string
	switch m.tab {
	case TabProcesses:
		for _, p := range m.proc.shown() {
			out = append(out, fmt.Sprintf(" %7d ", p.PID))
		}
	case TabDisk:
		for _, e := range m.disk.entries {
			out = append(out, e.Name)
		}
	default:
		for _, s := range m.svc.list {
			out = append(out, s.Name)
		}
	}
	return out
}

func (m Model) Cursor() int {
	switch m.tab {
	case TabProcesses:
		return m.proc.cursor
	case TabDisk:
		return m.disk.cursor
	}
	return m.svc.cursor
}

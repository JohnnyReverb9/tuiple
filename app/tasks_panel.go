package app

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/display"
	"github.com/JohnnyReverb9/tuiple/tasks"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Background tasks.
//
// Pushes, pulls, fetches and other long jobs run through package tasks.
// While one runs, the right end of the status bar shows it — a spinner,
// its name, how far it got — and for a few seconds after it ends, how it
// ended. & (or a click on that corner) opens the panel listing them all
// with the tail of the selected one's output: the IDE's background tasks.

// tasksTickMsg animates the spinner while something runs.
type tasksTickMsg struct{}

const tasksTick = 120 * time.Millisecond

// finishedShownFor is how long a finished task stays in the status bar.
const finishedShownFor = 8 * time.Second

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func tasksTickCmd() tea.Cmd {
	return tea.Tick(tasksTick, func(time.Time) tea.Msg { return tasksTickMsg{} })
}

// handleTaskMsg records a task message; ok is false for other messages.
func (m *Model) handleTaskMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tasks.StartedMsg:
		m.tasks.Apply(msg)
		cmds := []tea.Cmd{tasks.Next(msg)}
		if !m.tasksTicking {
			m.tasksTicking = true
			cmds = append(cmds, tasksTickCmd())
		}
		return tea.Batch(cmds...), true
	case tasks.UpdateMsg:
		m.tasks.Apply(msg)
		return tasks.Next(msg), true
	case tasks.FinishedMsg:
		m.tasks.Apply(msg)
		var cmds []tea.Cmd
		// A long job gets a system notification: by the time it ends you
		// are likely looking at something else.
		if t, ok := m.tasks.Get(msg.ID); ok {
			cmds = append(cmds, tasks.Notify(t))
		}
		if msg.Then != nil {
			then := msg.Then
			cmds = append(cmds, func() tea.Msg { return then })
		}
		return tea.Batch(cmds...), true
	case tasksTickMsg:
		// Keep ticking while something runs, and once more after the
		// last one ends so its "done" mark is drawn and later cleared.
		if len(m.tasks.Running()) > 0 {
			return tasksTickCmd(), true
		}
		if last, ok := m.tasks.LastFinished(); ok && time.Since(last.Ended) < finishedShownFor {
			return tea.Tick(time.Second, func(time.Time) tea.Msg { return tasksTickMsg{} }), true
		}
		m.tasksTicking = false
		return nil, true
	}
	return nil, false
}

// tasksIndicator is the status bar's corner: what runs, or what just
// ended. "" when there is nothing to say.
func (m Model) tasksIndicator() string {
	running := m.tasks.Running()
	if len(running) > 0 {
		t := running[0]
		frame := spinner[int(time.Since(t.Started)/tasksTick)%len(spinner)]
		parts := []string{lipgloss.NewStyle().Foreground(theme.AccentBlue).Render(frame), t.Title}
		if t.Progress >= 0 {
			parts = append(parts, fmt.Sprintf("%d%%", int(t.Progress*100)), progressBar(t.Progress, 8))
		} else {
			parts = append(parts, theme.Dim.Render(formatElapsed(t.Elapsed())))
		}
		if n := len(running) - 1; n > 0 {
			parts = append(parts, theme.Dim.Render(fmt.Sprintf("+%d", n)))
		}
		return strings.Join(parts, " ")
	}
	if t, ok := m.tasks.LastFinished(); ok && time.Since(t.Ended) < finishedShownFor {
		switch t.State {
		case tasks.Failed:
			return theme.ErrorMsg.Render("✗ " + t.Title + " failed")
		case tasks.Cancelled:
			return theme.Dim.Render("■ " + t.Title + " stopped")
		}
		return lipgloss.NewStyle().Foreground(theme.AccentGreen).Render("✓ " + t.Title)
	}
	return ""
}

// progressBar draws fraction p as w cells of ▰ and ▱.
func progressBar(p float64, w int) string {
	filled := min(w, max(0, int(p*float64(w)+0.5)))
	return lipgloss.NewStyle().Foreground(theme.AccentBlue).Render(strings.Repeat("▰", filled)) +
		theme.Muted.Render(strings.Repeat("▱", w-filled))
}

func formatElapsed(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// ── Panel ──────────────────────────────────────────────────────────────

// tasksPanel is the popup listing background tasks.
type tasksPanel struct {
	active bool
	cursor int
	width  int
	height int
}

func (p *tasksPanel) Start()           { p.active, p.cursor = true, 0 }
func (p *tasksPanel) Stop()            { p.active = false }
func (p tasksPanel) IsActive() bool    { return p.active }
func (p *tasksPanel) SetSize(w, h int) { p.width, p.height = w, h }
func (p tasksPanel) listRows() int     { return max(3, p.height/3) }
func (p tasksPanel) innerWidth() int   { return max(40, p.width-2) }
func (p *tasksPanel) clamp(total int)  { p.cursor = min(max(p.cursor, 0), max(0, total-1)) }
func (p tasksPanel) selected(all []tasks.Task) (tasks.Task, bool) {
	if p.cursor < 0 || p.cursor >= len(all) {
		return tasks.Task{}, false
	}
	return all[p.cursor], true
}

func (p tasksPanel) Update(msg tea.Msg, board *tasks.Board) (tasksPanel, tea.Cmd) {
	all := board.All()
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "&", "q":
			p.Stop()
		case "x", "delete", "backspace":
			if t, ok := p.selected(all); ok {
				board.Cancel(t.ID)
			}
		case "up", "k":
			p.cursor--
		case "down", "j":
			p.cursor++
		}
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			p.cursor--
		case tea.MouseButtonWheelDown:
			p.cursor++
		case tea.MouseButtonLeft:
			// Rows start under the border and the title (box row 2).
			if i := msg.Y - 2; i >= 0 && i < min(len(all), p.listRows()) {
				p.cursor = i
			}
		}
	}
	p.clamp(len(all))
	return p, nil
}

func (p tasksPanel) View(board tasks.Board) string {
	w := p.innerWidth()
	all := board.All()
	title := lipgloss.NewStyle().Foreground(theme.AccentBlue).Bold(true).Render(" Background tasks")
	lines := []string{padLine(title+theme.Dim.Render(fmt.Sprintf("   %d running", len(board.Running()))), w)}

	rows := p.listRows()
	if len(all) == 0 {
		lines = append(lines, padLine(theme.Dim.Render("  Nothing has run yet — pushes, pulls and fetches show up here"), w))
	}
	for i := 0; i < min(len(all), rows); i++ {
		lines = append(lines, p.renderRow(all[i], i == p.cursor, w))
	}
	for len(lines) < 1+rows {
		lines = append(lines, padLine("", w))
	}

	// The selected task's output, newest at the bottom.
	lines = append(lines, theme.Separator.Render(strings.Repeat("─", w)))
	logH := max(3, p.height-2-len(lines)-1)
	if t, ok := p.selected(all); ok {
		out := t.Log
		if t.Summary != "" && t.State != tasks.Running {
			out = append(append([]string(nil), out...), "→ "+t.Summary)
		}
		if len(out) == 0 {
			out = []string{"(no output yet)"}
		}
		if len(out) > logH {
			out = out[len(out)-logH:]
		}
		for _, l := range out {
			lines = append(lines, padLine(theme.PreviewContent.Render(" "+display.Line(l, w-2)), w))
		}
	}
	for len(lines) < p.height-3 {
		lines = append(lines, padLine("", w))
	}
	hint := " ↑ ↓ choose  ·  Esc or & close"
	if t, ok := p.selected(all); ok && t.State == tasks.Running && t.Cancellable {
		hint = " ↑ ↓ choose  ·  x stop this task  ·  Esc or & close"
	}
	lines = append(lines, padLine(theme.Dim.Render(hint), w))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.AccentBlue).
		Render(strings.Join(lines, "\n"))
}

func (p tasksPanel) renderRow(t tasks.Task, cursor bool, w int) string {
	var icon, state string
	switch t.State {
	case tasks.Running:
		icon = lipgloss.NewStyle().Foreground(theme.AccentBlue).Render(spinner[int(time.Since(t.Started)/tasksTick)%len(spinner)])
		if t.Progress >= 0 {
			state = fmt.Sprintf("%3d%% ", int(t.Progress*100)) + progressBar(t.Progress, 12)
		} else {
			state = theme.Dim.Render(truncateName(t.Line, 30))
		}
	case tasks.Done:
		icon = lipgloss.NewStyle().Foreground(theme.AccentGreen).Render("✓")
		state = theme.Dim.Render(truncateName(t.Summary, 40))
	case tasks.Failed:
		icon = theme.ErrorMsg.Render("✗")
		state = theme.ErrorMsg.Render(truncateName(t.Summary, 40))
	case tasks.Cancelled:
		icon = theme.Dim.Render("■")
		state = theme.Dim.Render(truncateName(t.Summary, 40))
	}
	when := theme.Dim.Render(formatElapsed(t.Elapsed()))
	line := fmt.Sprintf(" %s %-28s %6s  %s", icon, truncateName(t.Title, 28), when, state)
	if cursor {
		return lipgloss.NewStyle().Background(theme.BgSelected).Width(w).MaxWidth(w).Render(line)
	}
	return padLine(line, w)
}

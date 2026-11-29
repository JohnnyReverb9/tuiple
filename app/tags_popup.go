package app

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// tagsPopup (#) sets Finder tags on the marked files, or the one under
// the cursor. A digit or a click toggles a tag; it is written at once,
// so Finder and Spotlight see it right away.
type tagsPopup struct {
	active  bool
	targets []string
	tags    []filesystem.Tag // the seven colours, then other tags in use
	cursor  int
	status  string
}

// tagsChangedMsg tells the app to re-read the list after tags changed.
type tagsChangedMsg struct{}

func (p *tagsPopup) Start(entries []filesystem.FileEntry) {
	p.active, p.cursor, p.status = true, 0, ""
	p.targets = p.targets[:0]
	for _, e := range entries {
		p.targets = append(p.targets, e.Path)
	}
	p.tags = append([]filesystem.Tag(nil), filesystem.StandardTags...)
	seen := map[string]bool{}
	for _, t := range p.tags {
		seen[t.Name] = true
	}
	for _, path := range p.targets {
		for _, t := range filesystem.ReadTags(path) {
			if !seen[t.Name] {
				seen[t.Name] = true
				p.tags = append(p.tags, t)
			}
		}
	}
}

func (p *tagsPopup) Stop()         { p.active = false }
func (p tagsPopup) IsActive() bool { return p.active }

// state reports how many of the targets carry tag name.
func (p tagsPopup) state(name string) int {
	n := 0
	for _, path := range p.targets {
		for _, t := range filesystem.ReadTags(path) {
			if t.Name == name {
				n++
				break
			}
		}
	}
	return n
}

// toggle adds tag to every target, or removes it from all of them when
// they all have it already — Finder's menu does the same.
func (p *tagsPopup) toggle(i int) tea.Cmd {
	if i < 0 || i >= len(p.tags) {
		return nil
	}
	tag := p.tags[i]
	removing := p.state(tag.Name) == len(p.targets)
	for _, path := range p.targets {
		cur := filesystem.ReadTags(path)
		var next []filesystem.Tag
		has := false
		for _, t := range cur {
			if t.Name == tag.Name {
				has = true
				if removing {
					continue
				}
			}
			next = append(next, t)
		}
		if !removing && !has {
			next = append(next, tag)
		}
		if err := filesystem.WriteTags(path, next); err != nil {
			p.status = filepath.Base(path) + ": " + err.Error()
			return nil
		}
	}
	verb := "added"
	if removing {
		verb = "removed"
	}
	p.status = fmt.Sprintf("%s %s", tag.Name, verb)
	return func() tea.Msg { return tagsChangedMsg{} }
}

func (p tagsPopup) Update(msg tea.Msg) (tagsPopup, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch key := msg.String(); key {
		case "esc", "q", "#", "enter":
			p.Stop()
		case "up", "k":
			p.cursor = max(0, p.cursor-1)
		case "down", "j":
			p.cursor = min(len(p.tags)-1, p.cursor+1)
		case " ", "x":
			return p, p.toggle(p.cursor)
		default:
			if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
				return p, p.toggle(int(key[0] - '1'))
			}
		}
	case tea.MouseMsg:
		// Rows start on box row 2, under the border and the title.
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if i := msg.Y - 2; i >= 0 && i < len(p.tags) {
				p.cursor = i
				return p, p.toggle(i)
			}
		}
	}
	return p, nil
}

func (p tagsPopup) View() string {
	const w = 40
	what := "1 item"
	if len(p.targets) == 1 {
		what = filepath.Base(p.targets[0])
	} else {
		what = fmt.Sprintf("%d items", len(p.targets))
	}
	lines := []string{padLine(lipgloss.NewStyle().Foreground(theme.AccentBlue).Bold(true).Render(" Tags · ")+
		theme.Dim.Render(truncateName(what, w-10)), w)}
	for i, t := range p.tags {
		box := "[ ]"
		switch n := p.state(t.Name); {
		case n == len(p.targets):
			box = "[x]"
		case n > 0:
			box = "[~]" // some of the marked files have it
		}
		dot := " "
		if int(t.Color) > 0 && int(t.Color) < len(theme.TagColors) {
			dot = lipgloss.NewStyle().Foreground(theme.TagColors[t.Color]).Render("●")
		}
		num := " "
		if i < 9 {
			num = fmt.Sprint(i + 1)
		}
		line := fmt.Sprintf(" %s %s %s %s", theme.Dim.Render(num), box, dot, t.Name)
		if i == p.cursor {
			lines = append(lines, lipgloss.NewStyle().Background(theme.BgSelected).Width(w).Render(line))
		} else {
			lines = append(lines, padLine(line, w))
		}
	}
	status := p.status
	if status == "" {
		status = "digit or click toggles · Esc done"
	}
	lines = append(lines, padLine("", w), padLine(theme.Dim.Render(" "+status), w))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.AccentBlue).
		Render(strings.Join(lines, "\n"))
}

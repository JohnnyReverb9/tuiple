// Package sidebar implements the left panel with favorites and locations.
package sidebar

import (
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/JohnnyReverb9/tuiple/bookmarks"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/icons"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// NavigateMsg is sent when the user selects a sidebar destination.
type NavigateMsg struct {
	Path string
}

// ── Internal types ─────────────────────────────────────────────────────

type item struct {
	name  string
	path  string
	trash bool   // the Trash entry
	badge string // dim note at the right edge (the Trash's item count)
}

type section struct {
	title string
	items []item
}

// ── Model ──────────────────────────────────────────────────────────────

// Model is the sidebar's Bubble Tea model.
type Model struct {
	sections []section
	cursor   int
	focused  bool
	width    int
	height   int

	// current is the directory the file list is showing. The entry that
	// leads there is drawn as "you are here", whatever the cursor is on.
	current string
}

// New creates a sidebar populated with system locations.
func New() Model {
	home := filesystem.HomeDir()

	favItems := filterExisting([]item{
		{name: "Home", path: home},
		{name: "Desktop", path: filepath.Join(home, "Desktop")},
		{name: "Documents", path: filepath.Join(home, "Documents")},
		{name: "Downloads", path: filepath.Join(home, "Downloads")},
	})

	// Add dynamic favorites
	for _, f := range bookmarks.GetFavorites() {
		// Only add if it still exists
		if _, err := os.Stat(f); err == nil {
			favItems = append(favItems, item{
				name: filepath.Base(f),
				path: f,
			})
		}
	}

	return Model{
		sections: []section{
			{title: "FAVORITES", items: favItems},
			{title: "LOCATIONS", items: locations()},
		},
	}
}

// SetTrash shows or hides the Trash at the end of LOCATIONS, with count
// beside it ("" for none or unknown).
func (m *Model) SetTrash(show bool, path, count string) {
	for i, s := range m.sections {
		if s.title != "LOCATIONS" {
			continue
		}
		items := s.items[:0:0]
		for _, it := range s.items {
			if !it.trash {
				items = append(items, it)
			}
		}
		if show {
			items = append(items, item{name: "Trash", path: path, trash: true, badge: count})
		}
		m.sections[i].items = items
	}
}

// EjectMsg asks the app to eject the volume mounted at Path.
type EjectMsg struct{ Path string }

// locations is the startup disk and every volume mounted under /Volumes.
func locations() []item {
	items := []item{{name: "Macintosh HD", path: "/"}}
	if volumes, err := os.ReadDir("/Volumes"); err == nil {
		for _, v := range volumes {
			path := filepath.Join("/Volumes", v.Name())
			// The startup disk appears here as a link back to /.
			if target, err := filepath.EvalSymlinks(path); err == nil && target == "/" {
				continue
			}
			items = append(items, item{name: v.Name(), path: path})
		}
	}
	return items
}

// RefreshVolumes re-reads the mounted volumes, so a disk plugged in or
// ejected meanwhile appears or goes away. It reports whether anything
// changed.
func (m *Model) RefreshVolumes() bool {
	fresh := locations()
	for i, s := range m.sections {
		if s.title != "LOCATIONS" {
			continue
		}
		// The Trash rides along at the end; keep it as it is.
		for _, it := range s.items {
			if it.trash {
				fresh = append(fresh, it)
			}
		}
		if len(s.items) == len(fresh) {
			same := true
			for j := range fresh {
				if fresh[j] != s.items[j] {
					same = false
				}
			}
			if same {
				return false
			}
		}
		m.sections[i].items = fresh
		if m.cursor >= m.totalItems() {
			m.cursor = max(0, m.totalItems()-1)
		}
		return true
	}
	return false
}

// Ejectable reports whether path is a volume that can be ejected.
func Ejectable(path string) bool {
	return filepath.Dir(path) == "/Volumes"
}

func filterExisting(items []item) []item {
	var result []item
	for _, it := range items {
		if _, err := os.Stat(it.path); err == nil {
			result = append(result, it)
		}
	}
	return result
}

// ── Size / focus setters ───────────────────────────────────────────────

func (m *Model) SetSize(w, h int) { m.width = w; m.height = h }

// SetFocused gives or takes the keyboard. Arriving in the sidebar starts
// the cursor on the place you already are, so the first j or k moves
// relative to something meaningful.
func (m *Model) SetFocused(f bool) {
	if f && !m.focused {
		if idx, ok := m.indexOf(m.current); ok {
			m.cursor = idx
		}
	}
	m.focused = f
}

// SetCurrent tells the sidebar which directory is open.
func (m *Model) SetCurrent(path string) { m.current = path }

// WithStateOf carries the cursor and focus over to a freshly built
// sidebar — New is how the list of bookmarks is re-read.
func (m Model) WithStateOf(old Model) Model {
	m.focused = old.focused
	m.current = old.current
	m.cursor = min(old.cursor, max(0, m.totalItems()-1))
	return m
}

// ItemAt maps a row of the panel to the destination drawn on it.
func (m Model) ItemAt(row int) (idx int, path string, ok bool) {
	line, flat := 0, 0
	for si, s := range m.sections {
		if si > 0 {
			line++ // blank row between sections
		}
		line++ // section title
		for _, it := range s.items {
			if line == row {
				return flat, it.path, true
			}
			line++
			flat++
		}
	}
	return 0, "", false
}

// SetCursor moves the cursor to an entry, as a click does.
func (m *Model) SetCursor(idx int) {
	if idx >= 0 && idx < m.totalItems() {
		m.cursor = idx
	}
}

func (m Model) indexOf(path string) (int, bool) {
	if path == "" {
		return 0, false
	}
	flat := 0
	for _, s := range m.sections {
		for _, it := range s.items {
			if it.path == path {
				return flat, true
			}
			flat++
		}
	}
	return 0, false
}

// ── Helpers ────────────────────────────────────────────────────────────

func (m Model) totalItems() int {
	n := 0
	for _, s := range m.sections {
		n += len(s.items)
	}
	return n
}

func (m Model) getItem(idx int) *item {
	i := 0
	for si := range m.sections {
		for j := range m.sections[si].items {
			if i == idx {
				return &m.sections[si].items[j]
			}
			i++
		}
	}
	return nil
}

// ── Update ─────────────────────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused {
		return m, nil
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < m.totalItems()-1 {
				m.cursor++
			}
		case "enter", "right", "l":
			if it := m.getItem(m.cursor); it != nil {
				return m, func() tea.Msg {
					return NavigateMsg{Path: it.path}
				}
			}
		case "e":
			if it := m.getItem(m.cursor); it != nil && Ejectable(it.path) {
				path := it.path
				return m, func() tea.Msg { return EjectMsg{Path: path} }
			}
		}
	}

	return m, nil
}

// ── View ───────────────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width <= 0 {
		return ""
	}

	var lines []string
	flatIdx := 0

	for si, s := range m.sections {
		if si > 0 {
			lines = append(lines, "") // spacing between sections
		}
		lines = append(lines, theme.SidebarSection.Render(s.title))

		for _, it := range s.items {
			name := iconFor(it) + it.name

			// An external volume carries an eject mark at the right edge,
			// the Trash how many items it holds.
			eject := ""
			if Ejectable(it.path) {
				eject = "⏏"
			} else if it.badge != "" {
				eject = theme.Dim.Render(it.badge)
			}

			// Truncate if needed. The "..." marker is 3 cells (it used to
			// be a single-cell "…" but we standardised on ASCII), so we
			// have to reserve 3 cells for it, not 1.
			maxW := m.width - 2 - lipgloss.Width(eject)
			if maxW > 3 && lipgloss.Width(name) > maxW {
				name = ansi.Truncate(name, maxW, "...") // by cells: names can be Cyrillic, icons wide
			}

			// Pad to fill row, the eject mark last.
			padded := name + strings.Repeat(" ", max(0, m.width-2-lipgloss.Width(name)-lipgloss.Width(eject))) + eject

			// Two things can be true of a row: the keyboard cursor is on
			// it, and it is where the file list currently is. The first
			// is a background (and only while the sidebar has focus —
			// otherwise it is noise), the second a colour.
			style := theme.SidebarItem
			if it.path == m.current {
				style = theme.SidebarSelected
			}
			if flatIdx == m.cursor && m.focused {
				style = style.Background(theme.BgSelected).Bold(true)
				padded = theme.KeepBackground(padded, theme.BgSelected)
			}

			lines = append(lines, " "+style.Render(padded))
			flatIdx++
		}
	}

	// Normalise every line to exactly m.width cells and pad the block to
	// m.height rows. This guarantees that every terminal cell within the
	// sidebar panel gets written on every frame; otherwise Bubble Tea's
	// differential renderer leaves stale characters from previous frames
	// (visible as "oks" instead of "Bookmarks" after navigation).
	for i, line := range lines {
		if strings.ContainsAny(line, "\r\n") {
			line = strings.ReplaceAll(line, "\r", "")
			line = strings.ReplaceAll(line, "\n", " ")
		}
		w := lipgloss.Width(line)
		switch {
		case w < m.width:
			line += strings.Repeat(" ", m.width-w)
		case w > m.width:
			line = lipgloss.NewStyle().MaxWidth(m.width).Render(line)
		}
		lines[i] = line
	}
	if m.height > 0 {
		blank := strings.Repeat(" ", m.width)
		for len(lines) < m.height {
			lines = append(lines, blank)
		}
		if len(lines) > m.height {
			lines = lines[:m.height]
		}
	}
	return strings.Join(lines, "\n")
}

// iconFor is the icon in front of a sidebar entry ("" with the simple
// icon set).
func iconFor(it item) string {
	home := filesystem.HomeDir()
	switch {
	case it.trash:
		return icons.Sym(icons.Trash)
	case it.path == home:
		return icons.Sym(icons.Home)
	case it.path == "/" || Ejectable(it.path):
		return icons.Sym(icons.Disk)
	case it.path == filepath.Join(home, "Desktop"):
		return icons.Sym(icons.Desktop)
	case it.path == filepath.Join(home, "Documents"):
		return icons.Sym(icons.Documents)
	case it.path == filepath.Join(home, "Downloads"):
		return icons.Sym(icons.Downloads)
	}
	return icons.Sym(icons.Folder)
}

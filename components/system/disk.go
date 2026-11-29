package system

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// DiskEntry is one item of the directory being measured.
type DiskEntry struct {
	Name     string
	Path     string
	IsDir    bool
	Size     int64
	Measured bool // a folder's size is known (files always are)
}

type disk struct {
	root    string // where the page started
	path    string // directory shown
	entries []DiskEntry
	cursor  int
	gen     int64 // bumped on every directory change; stale sizes are dropped
	err     error
	// moved is set once the cursor was moved by hand; until then it stays
	// on the top row (the biggest item) while sizes come in.
	moved bool
}

// diskGen is shared with the measuring goroutines so a walk notices it
// has been superseded and stops.
var diskGen atomic.Int64

type diskListMsg struct {
	gen     int64
	path    string
	entries []DiskEntry
	err     error
	sizes   <-chan diskSizeMsg
}

type diskSizeMsg struct {
	gen   int64
	path  string
	size  int64
	sizes <-chan diskSizeMsg
}

// open lists dir at once, then measures its folders one by one in the
// background; each result arrives as it is ready, so the biggest folders
// stand out while the rest are still being walked.
func (d *disk) open(dir string) tea.Cmd {
	gen := diskGen.Add(1)
	d.gen, d.path, d.cursor, d.moved = gen, dir, 0, false
	return func() tea.Msg {
		items, err := os.ReadDir(dir)
		if err != nil {
			return diskListMsg{gen: gen, path: dir, err: err}
		}
		var entries []DiskEntry
		var dirs []string
		for _, it := range items {
			e := DiskEntry{Name: it.Name(), Path: filepath.Join(dir, it.Name()), IsDir: it.IsDir()}
			if it.Type()&os.ModeSymlink != 0 {
				e.IsDir = false // a link takes no space worth showing
			}
			if e.IsDir {
				dirs = append(dirs, e.Path)
			} else {
				if info, err := it.Info(); err == nil {
					e.Size = info.Size()
				}
				e.Measured = true
			}
			entries = append(entries, e)
		}
		ch := make(chan diskSizeMsg, len(dirs))
		go func() {
			defer close(ch)
			for _, p := range dirs {
				if diskGen.Load() != gen {
					return
				}
				size, _ := measure(p, gen)
				ch <- diskSizeMsg{gen: gen, path: p, size: size}
			}
		}()
		return diskListMsg{gen: gen, path: dir, entries: entries, sizes: ch}
	}
}

// measure walks a folder, giving up when the directory shown changes.
func measure(path string, gen int64) (int64, bool) {
	var total int64
	stopped := false
	_ = filepath.WalkDir(path, func(_ string, de os.DirEntry, err error) error {
		if diskGen.Load() != gen {
			stopped = true
			return filepath.SkipAll
		}
		if err == nil && de.Type().IsRegular() {
			if info, err := de.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total, !stopped
}

func nextSize(ch <-chan diskSizeMsg) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		msg.sizes = ch
		return msg
	}
}

func (d *disk) apply(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case diskListMsg:
		if msg.gen != d.gen {
			return nil
		}
		d.err, d.entries = msg.err, msg.entries
		d.sort()
		return nextSize(msg.sizes)
	case diskSizeMsg:
		if msg.gen != d.gen {
			return nil
		}
		var keep string
		if d.moved && d.cursor < len(d.entries) {
			keep = d.entries[d.cursor].Path
		}
		for i := range d.entries {
			if d.entries[i].Path == msg.path {
				d.entries[i].Size, d.entries[i].Measured = msg.size, true
			}
		}
		d.sort()
		for i, e := range d.entries {
			if e.Path == keep {
				d.cursor = i
			}
		}
		return nextSize(msg.sizes)
	}
	return nil
}

func (d *disk) sort() {
	sort.SliceStable(d.entries, func(i, j int) bool {
		if d.entries[i].Size != d.entries[j].Size {
			return d.entries[i].Size > d.entries[j].Size
		}
		return d.entries[i].Name < d.entries[j].Name
	})
}

func (d disk) total() (size int64, pending int) {
	for _, e := range d.entries {
		size += e.Size
		if !e.Measured {
			pending++
		}
	}
	return size, pending
}

func (d disk) view(w, h int) []string {
	total, pending := d.total()
	head := fmt.Sprintf(" %s  —  %s", d.path, filesystem.FormatSize(total))
	if pending > 0 {
		head += fmt.Sprintf("  (measuring %d more…)", pending)
	}
	lines := []string{theme.ListHeader.Width(w).MaxWidth(w).Render(cut(head, w))}
	if d.err != nil {
		return append(lines, theme.ErrorMsg.Render("  "+d.err.Error()))
	}
	if len(d.entries) == 0 {
		return append(lines, theme.Dim.Render("  (empty)"))
	}
	const barW = 20
	start, end := window(d.cursor, len(d.entries), h-1)
	for i := start; i < end; i++ {
		e := d.entries[i]
		size := "   …    "
		bar := theme.Muted.Render(strings.Repeat("·", barW))
		if e.Measured {
			size = fmt.Sprintf("%8s", filesystem.FormatSize(e.Size))
			frac := 0.0
			if total > 0 {
				frac = float64(e.Size) / float64(total)
			}
			filled := min(barW, int(frac*barW+0.5))
			bar = lipgloss.NewStyle().Foreground(theme.AccentCyan).Render(strings.Repeat("█", filled)) +
				theme.Muted.Render(strings.Repeat("·", barW-filled))
		}
		name := e.Name
		if e.IsDir {
			name += "/"
		}
		text := fmt.Sprintf(" %s  %s  %s", size, bar, cut(name, w-barW-16))
		lines = append(lines, row(i == d.cursor, text, w))
	}
	return lines
}

func (m Model) diskKey(key string) (Model, tea.Cmd) {
	d := &m.disk
	switch key {
	case "up", "k":
		m.move(-1)
		d.moved = true
	case "down", "j":
		m.move(1)
		d.moved = true
	case "enter", "l":
		if d.cursor < len(d.entries) && d.entries[d.cursor].IsDir {
			return m, d.open(d.entries[d.cursor].Path)
		}
	case "backspace", "h":
		if parent := filepath.Dir(d.path); parent != d.path {
			return m, d.open(parent)
		}
	case "g":
		if d.cursor < len(d.entries) {
			path := d.entries[d.cursor].Path
			m.Stop()
			return m, func() tea.Msg { return GoToMsg{Path: path} }
		}
	case "d":
		if d.cursor >= len(d.entries) {
			return m, nil
		}
		e := d.entries[d.cursor]
		m.ask(fmt.Sprintf("Move %s (%s) to the Trash?", e.Name, filesystem.FormatSize(e.Size)), func(m *Model) tea.Cmd {
			if _, err := filesystem.MoveToTrash(e.Path); err != nil {
				m.status, m.statusErr = e.Name+": "+err.Error(), true
				return nil
			}
			m.status, m.statusErr = "moved "+e.Name+" to the Trash", false
			for i, x := range m.disk.entries {
				if x.Path == e.Path {
					m.disk.entries = append(m.disk.entries[:i], m.disk.entries[i+1:]...)
					break
				}
			}
			m.disk.cursor = clampIdx(m.disk.cursor, len(m.disk.entries))
			return nil
		})
	}
	return m, nil
}

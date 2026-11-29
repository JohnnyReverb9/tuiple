package system

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Proc is one running process.
type Proc struct {
	PID  int
	CPU  float64 // percent of one core
	Mem  float64 // percent of memory
	RSS  int64   // bytes
	Name string
}

type procSort int

const (
	byCPU procSort = iota
	byMem
	byName
)

var procSortNames = []string{"CPU", "memory", "name"}

type processes struct {
	list    []Proc
	cursor  int
	sortBy  procSort
	err     error
	ticking bool
}

type procsMsg struct {
	list []Proc
	err  error
}

type procTickMsg struct{}

// refreshEvery is how often the list is re-read while it is on screen.
const refreshEvery = 2 * time.Second

func (p *processes) load() tea.Cmd {
	return func() tea.Msg {
		list, err := readProcs()
		return procsMsg{list: list, err: err}
	}
}

func (p *processes) tick() tea.Cmd {
	if p.ticking {
		return nil
	}
	p.ticking = true
	return tea.Tick(refreshEvery, func(time.Time) tea.Msg { return procTickMsg{} })
}

func (p *processes) apply(msg procsMsg) {
	p.ticking = false
	if msg.err != nil {
		p.err = msg.err
		return
	}
	// Keep the cursor on the same process across refreshes.
	keep := 0
	if cur := p.shown(); p.cursor < len(cur) {
		keep = cur[p.cursor].PID
	}
	p.err, p.list = nil, msg.list
	for i, pr := range p.shown() {
		if pr.PID == keep {
			p.cursor = i
			return
		}
	}
	p.cursor = clampIdx(p.cursor, len(p.list))
}

// readProcs runs ps, which speaks the same POSIX options on macOS and
// Linux.
func readProcs() ([]Proc, error) {
	out, err := exec.Command("ps", "-Ao", "pid=,pcpu=,pmem=,rss=,comm=").Output()
	if err != nil {
		return nil, err
	}
	var list []Proc
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		cpu, _ := strconv.ParseFloat(f[1], 64)
		mem, _ := strconv.ParseFloat(f[2], 64)
		rss, _ := strconv.ParseInt(f[3], 10, 64)
		name := filepath.Base(strings.Join(f[4:], " "))
		list = append(list, Proc{PID: pid, CPU: cpu, Mem: mem, RSS: rss * 1024, Name: name})
	}
	return list, nil
}

// shown is the list in the chosen order.
func (p processes) shown() []Proc {
	out := append([]Proc(nil), p.list...)
	sort.SliceStable(out, func(i, j int) bool {
		switch p.sortBy {
		case byMem:
			return out[i].RSS > out[j].RSS
		case byName:
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return out[i].CPU > out[j].CPU
	})
	return out
}

func (p processes) view(w, h int) []string {
	header := fmt.Sprintf(" %7s  %6s  %6s  %9s  %s", "PID", "CPU %", "MEM %", "MEMORY", "NAME  (sorted by "+procSortNames[p.sortBy]+")")
	lines := []string{theme.ListHeader.Width(w).Render(header)}
	if p.err != nil {
		return append(lines, theme.ErrorMsg.Render("  ps: "+p.err.Error()))
	}
	list := p.shown()
	start, end := window(p.cursor, len(list), h-1)
	for i := start; i < end; i++ {
		pr := list[i]
		text := fmt.Sprintf(" %7d  %6.1f  %6.1f  %9s  %s", pr.PID, pr.CPU, pr.Mem,
			filesystem.FormatSize(pr.RSS), cut(pr.Name, w-40))
		lines = append(lines, row(i == p.cursor, text, w))
	}
	return lines
}

func (m Model) procKey(key string) (Model, tea.Cmd) {
	list := m.proc.shown()
	switch key {
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "s":
		m.proc.sortBy = (m.proc.sortBy + 1) % procSort(len(procSortNames))
		m.proc.cursor = 0
	case "x", "K":
		if m.proc.cursor >= len(list) {
			return m, nil
		}
		pr := list[m.proc.cursor]
		sig, word := syscall.SIGTERM, "Terminate"
		if key == "K" {
			sig, word = syscall.SIGKILL, "Force-kill"
		}
		m.ask(fmt.Sprintf("%s %s (pid %d)?", word, pr.Name, pr.PID), func(m *Model) tea.Cmd {
			if err := syscall.Kill(pr.PID, sig); err != nil {
				m.status, m.statusErr = fmt.Sprintf("%s: %v", pr.Name, err), true
			} else {
				m.status, m.statusErr = fmt.Sprintf("sent %s to %s", sig, pr.Name), false
			}
			return m.proc.load()
		})
	}
	return m, nil
}

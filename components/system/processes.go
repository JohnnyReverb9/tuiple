package system

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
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
	// picked is set once a process was chosen by hand; from then on the
	// cursor follows it as the list re-sorts. Until then it stays on the
	// top row, instead of chasing whichever process happened to be first.
	picked bool

	// cpu and mem are the history the charts draw: the share of all cores
	// in use, and of memory taken, per sample (0..1).
	cpu, mem []float64
	memUsed  int64
	memTotal int64
}

// chartRows is how many page rows the charts take, labels included.
const chartRows = 6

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
	// Keep the cursor on the same process across refreshes — once one
	// was picked; before that, on the top row.
	keep := 0
	if cur := p.shown(); p.picked && p.cursor < len(cur) {
		keep = cur[p.cursor].PID
	}
	p.err, p.list = nil, msg.list
	p.sample()
	if !p.picked {
		p.cursor = 0
		return
	}
	for i, pr := range p.shown() {
		if pr.PID == keep {
			p.cursor = i
			return
		}
	}
	p.cursor = clampIdx(p.cursor, len(p.list))
}

// sample adds the current totals to the chart history. CPU is the sum of
// the processes' shares over the number of cores; memory the sum of their
// resident sizes over the machine's RAM — close to Activity Monitor's
// "memory used", and free to compute from the ps run already made.
func (p *processes) sample() {
	var cpu float64
	var rss int64
	for _, pr := range p.list {
		cpu += pr.CPU
		rss += pr.RSS
	}
	if p.memTotal == 0 {
		p.memTotal = totalMemory()
	}
	p.memUsed = rss
	push := func(h []float64, v float64) []float64 {
		h = append(h, v)
		if len(h) > historyLen {
			h = h[len(h)-historyLen:]
		}
		return h
	}
	p.cpu = push(p.cpu, cpu/100/float64(runtime.NumCPU()))
	if p.memTotal > 0 {
		p.mem = push(p.mem, float64(rss)/float64(p.memTotal))
	}
}

// charts draws the CPU and memory charts side by side.
func (p processes) charts(w int) []string {
	half := (w - 3) / 2
	chartW := max(10, half-2)
	last := func(h []float64) float64 {
		if len(h) == 0 {
			return 0
		}
		return h[len(h)-1]
	}
	cpuLabel := fmt.Sprintf(" CPU  %3.0f%%  ·  %d cores", last(p.cpu)*100, runtime.NumCPU())
	memLabel := fmt.Sprintf(" Memory  %s of %s", filesystem.FormatSize(p.memUsed), filesystem.FormatSize(p.memTotal))
	left := chart(p.cpu, chartW, chartRows-2, theme.AccentBlue)
	right := chart(p.mem, chartW, chartRows-2, theme.AccentMagenta)
	lines := []string{pad(theme.Bold.Render(cpuLabel), half+1) + pad(theme.Bold.Render(memLabel), half)}
	for i := range left {
		lines = append(lines, pad(" "+left[i], half+1)+pad(right[i], half))
	}
	return append(lines, "")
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
	charts := p.charts(w)
	h -= len(charts)
	header := fmt.Sprintf(" %7s  %6s  %6s  %9s  %s", "PID", "CPU %", "MEM %", "MEMORY", "NAME  (sorted by "+procSortNames[p.sortBy]+")")
	lines := append(charts, theme.ListHeader.Width(w).Render(header))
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
		m.proc.picked = true
	case "down", "j":
		m.move(1)
		m.proc.picked = true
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

package system

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// drive feeds a command's messages back into the model until none are
// left (ticks are dropped).
func drive(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	queue := []tea.Cmd{cmd}
	for n := 0; len(queue) > 0 && n < 500; n++ {
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		switch msg := c().(type) {
		case nil, procTickMsg:
		case tea.BatchMsg:
			queue = append(queue, msg...)
		default:
			var next tea.Cmd
			m, next = m.Update(msg)
			queue = append(queue, next)
		}
	}
	return m
}

func TestProcessesAreRead(t *testing.T) {
	list, err := readProcs()
	if err != nil || len(list) < 2 {
		t.Fatalf("readProcs = %d, %v", len(list), err)
	}
	self := false
	for _, p := range list {
		if p.PID == os.Getpid() {
			self = true
		}
	}
	if !self {
		t.Error("own process not listed")
	}
}

func TestDiskMeasuresAndSorts(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "big", "deep"), 0o755)
	os.WriteFile(filepath.Join(dir, "big", "deep", "f"), make([]byte, 50000), 0o644)
	os.MkdirAll(filepath.Join(dir, "small"), 0o755)
	os.WriteFile(filepath.Join(dir, "small", "f"), make([]byte, 100), 0o644)
	os.WriteFile(filepath.Join(dir, "mid.bin"), make([]byte, 5000), 0o644)

	m := New()
	m.SetSize(120, 30)
	m = drive(t, m, m.Start(dir))
	m.tab = TabDisk
	var names []string
	for _, e := range m.disk.entries {
		if !e.Measured {
			t.Fatalf("%s not measured", e.Name)
		}
		names = append(names, e.Name)
	}
	if strings.Join(names, ",") != "big,mid.bin,small" {
		t.Fatalf("order = %v", names)
	}
	if total, _ := m.disk.total(); total != 55100 {
		t.Fatalf("total = %d", total)
	}

	// The cursor stayed on the top row — the biggest item — while sizes
	// came in. Enter opens it, Backspace comes back.
	if m.disk.cursor != 0 {
		t.Fatalf("cursor wandered to %d", m.disk.cursor)
	}
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = drive(t, m, cmd)
	if m.disk.path != filepath.Join(dir, "big") {
		t.Fatalf("path = %s", m.disk.path)
	}
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = drive(t, m, cmd)
	if m.disk.path != dir {
		t.Fatalf("back to %s", m.disk.path)
	}
	if !strings.Contains(m.View(), "big/") {
		t.Fatal("view lacks the folder")
	}
}

func TestTabsByKeyAndClick(t *testing.T) {
	m := New()
	m.SetSize(120, 30)
	m = drive(t, m, m.Start(t.TempDir()))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != TabDisk {
		t.Fatalf("tab = %d", m.tab)
	}
	// " Processes · Disk · Services": Services starts after
	// 1 + len(" Processes ") + 1 + len(" Disk ") + 1.
	labels := tabLabels()
	x := 2 + lipgloss.Width(labels[0]) + 2 + 1 + lipgloss.Width(labels[1]) + 2 + 1 + 1
	m, _ = m.Update(tea.MouseMsg{X: x, Y: 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.tab != TabServices {
		t.Fatalf("tab after click = %d", m.tab)
	}
	if v := m.View(); !strings.Contains(v, "Services") {
		t.Fatal("view broken")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.IsActive() {
		t.Fatal("Esc did not close")
	}
}

// Sizes measured once come back at once the next time, marked stale until
// the new walk replaces them.
func TestDiskSizesAreCached(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "big"), 0o755)
	os.WriteFile(filepath.Join(dir, "big", "f"), make([]byte, 9000), 0o644)

	m := New()
	m.SetSize(120, 30)
	m = drive(t, m, m.Start(dir))
	m.Stop()
	SaveSizeCache()

	// A fresh window lists the folder with its old size before measuring.
	var fresh Model
	fresh.SetSize(120, 30)
	cmd := fresh.Start(dir)
	var list diskListMsg
	for _, c := range []tea.Cmd{cmd} {
		for _, msg := range collect(c) {
			if l, ok := msg.(diskListMsg); ok {
				list = l
			}
		}
	}
	if len(list.entries) != 1 || !list.entries[0].Measured || !list.entries[0].Stale || list.entries[0].Size != 9000 {
		t.Fatalf("listing = %+v", list.entries)
	}
}

// collect runs a command (expanding batches) and returns its messages.
func collect(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		var out []tea.Msg
		for _, c := range msg {
			out = append(out, collect(c)...)
		}
		return out
	default:
		return []tea.Msg{msg}
	}
}

func TestContainerShell(t *testing.T) {
	var m Model
	m.svc.list = []Service{
		{Kind: "docker", Name: "web", ID: "abc123", Running: true},
		{Kind: "docker", Name: "old", ID: "def456"},
		{Kind: "brew", Name: "php", Running: true},
	}
	if _, cmd := m.svcKey("e"); cmd == nil {
		t.Fatal("e on a running container: no command")
	}
	got := strings.Join(containerShellCmd(m.svc.list[0]).Args, " ")
	if !strings.HasPrefix(got, "docker exec -it abc123 sh -c ") || !strings.Contains(got, "bash") {
		t.Fatalf("command = %q", got)
	}
	for _, i := range []int{1, 2} {
		m.svc.cursor = i
		next, cmd := m.svcKey("e")
		if cmd != nil || !next.statusErr {
			t.Fatalf("row %d: want a refusal, got cmd %v status %q", i, cmd != nil, next.status)
		}
	}

	exitWith := func(code string) error { return exec.Command("sh", "-c", "exit "+code).Run() }
	cases := []struct {
		err     error
		bad     bool
		mention string
	}{
		{nil, false, "left the shell"},
		{exitWith("1"), false, "left the shell"}, // the last command failed; fine
		{exitWith("127"), true, "no shell"},
		{errors.New("docker: not found"), true, "docker exec"},
	}
	for _, c := range cases {
		s, bad := shellStatus(shellMsg{name: "web", err: c.err})
		if bad != c.bad || !strings.Contains(s, c.mention) {
			t.Errorf("err %v: %q bad=%v", c.err, s, bad)
		}
	}
}

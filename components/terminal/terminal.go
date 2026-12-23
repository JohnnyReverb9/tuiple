// Package terminal runs a shell inside tuiple: a pseudo-terminal, an
// emulator that keeps its screen, and the pieces that carry keys and the
// mouse in and a drawing of the screen out.
//
// Everything a program inside prints ends up in the emulator, never on the
// real terminal, so it cannot disturb the panels around it.
package terminal

import (
	"bytes"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"

	"charm.land/cvt"
	tea "github.com/charmbracelet/bubbletea"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// scrollbackLines is how far back the wheel can go.
const scrollbackLines = 5000

// Terminal is one shell and its screen.
type Terminal struct {
	cmd  *exec.Cmd
	ptmx *os.File
	in   *queue

	fileMu sync.Mutex // guards closing ptmx against the ioctls on it
	closed bool

	// mu guards the emulator and the fields below it. Nothing that can
	// block on the program is done while holding it.
	mu      sync.Mutex
	emu     *cvt.Emulator
	modes   map[ansi.Mode]bool
	title   string
	profile string // iTerm2 profile a program inside asked for
	scroll  int    // lines scrolled back; 0 is the live screen

	changed chan struct{} // holds one token when there is something new to draw
	done    chan struct{} // closed when the shell is gone
}

// Options is how a terminal starts.
type Options struct {
	Shell         string
	Dir           string
	Width, Height int
	// Dark tells programs that ask which background they are on.
	Dark bool
}

// Start runs the shell.
func Start(o Options) (*Terminal, error) {
	o.Width, o.Height = max(o.Width, 1), max(o.Height, 1)
	cmd := exec.Command(o.Shell)
	cmd.Dir = o.Dir
	cmd.Env = environ(os.Environ(), o.Dir)
	ptmx, err := pty.StartWithSize(cmd, size(o.Width, o.Height))
	if err != nil {
		return nil, err
	}

	t := &Terminal{
		cmd:     cmd,
		ptmx:    ptmx,
		in:      newQueue(),
		emu:     cvt.NewEmulator(o.Width, o.Height),
		modes:   map[ansi.Mode]bool{},
		changed: make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	t.emu.SetScrollbackSize(scrollbackLines)
	fg, bg := color.Color(color.Black), color.Color(color.White)
	if o.Dark {
		fg, bg = bg, fg
	}
	t.emu.SetDefaultForegroundColor(fg)
	t.emu.SetDefaultBackgroundColor(bg)
	// These run inside Write, with mu held.
	t.emu.SetCallbacks(cvt.Callbacks{
		Title:       func(s string) { t.title = s },
		EnableMode:  func(m ansi.Mode) { t.modes[m] = true },
		DisableMode: func(m ansi.Mode) { delete(t.modes, m) },
	})
	t.emu.RegisterOscHandler(1337, func(data []byte) bool {
		if name, ok := strings.CutPrefix(string(data), "1337;SetProfile="); ok {
			t.profile = name
		}
		return true
	})

	go t.in.copyTo(ptmx)
	go t.replies()
	go t.output()
	return t, nil
}

// environ is what the shell inherits: ours, minus the claims that this is
// iTerm2 (programs would send it pictures), plus what it is instead.
func environ(env []string, dir string) []string {
	out := make([]string, 0, len(env)+4)
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "TERM", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "LC_TERMINAL",
			"LC_TERMINAL_VERSION", "TERM_FEATURES", "TERM_SESSION_ID", "ITERM_SESSION_ID", "PWD":
			continue
		}
		out = append(out, kv)
	}
	return append(out, "TERM=xterm-256color", "COLORTERM=truecolor", "TERM_PROGRAM=tuiple", "PWD="+dir)
}

func size(w, h int) *pty.Winsize {
	return &pty.Winsize{Cols: uint16(w), Rows: uint16(h)}
}

// replies carries what the emulator says to the program: answers to its
// questions, mouse reports.
func (t *Terminal) replies() {
	buf := make([]byte, 4096)
	for {
		n, err := t.emu.Read(buf)
		if n > 0 {
			t.in.write(buf[:n])
		}
		if err != nil {
			return
		}
	}
}

// output feeds the emulator until the shell exits.
func (t *Terminal) output() {
	buf := make([]byte, 32*1024)
	for {
		n, err := t.ptmx.Read(buf)
		if n > 0 {
			t.mu.Lock()
			before := t.emu.ScrollbackLen()
			_, _ = t.emu.Write(buf[:n])
			if t.scroll > 0 {
				// Stay on the lines being read while new ones arrive.
				t.scroll = min(t.scroll+t.emu.ScrollbackLen()-before, t.emu.ScrollbackLen())
			}
			t.mu.Unlock()
			t.notify()
		}
		if err != nil {
			break
		}
	}
	_ = t.cmd.Wait()
	t.in.close()
	_ = t.emu.Close()
	t.fileMu.Lock()
	t.closed = true
	_ = t.ptmx.Close()
	t.fileMu.Unlock()
	close(t.done)
}

func (t *Terminal) notify() {
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

// Changed delivers a token when the screen changed since the last one.
func (t *Terminal) Changed() <-chan struct{} { return t.changed }

// Done is closed when the shell has exited.
func (t *Terminal) Done() <-chan struct{} { return t.done }

// Exited reports whether the shell is gone.
func (t *Terminal) Exited() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}

// Close hangs up on the shell, as closing a terminal window does.
func (t *Terminal) Close() {
	if fg := t.foreground(); fg > 0 {
		_ = syscall.Kill(-fg, syscall.SIGHUP)
		_ = syscall.Kill(-t.cmd.Process.Pid, syscall.SIGHUP)
	}
}

// foreground is the process group that has the terminal, 0 once the shell
// is gone.
func (t *Terminal) foreground() int {
	t.fileMu.Lock()
	defer t.fileMu.Unlock()
	if t.closed {
		return 0
	}
	fg, err := unix.IoctlGetInt(int(t.ptmx.Fd()), unix.TIOCGPGRP)
	if err != nil {
		return 0
	}
	return fg
}

// Running names the program in the foreground, "" when the shell itself is
// waiting for a command.
func (t *Terminal) Running() string {
	fg := t.foreground()
	if fg <= 0 || fg == t.cmd.Process.Pid {
		return ""
	}
	out, err := exec.Command("ps", "-o", "comm=", "-p", itoa(fg)).Output()
	name := filepath.Base(strings.TrimSpace(string(out)))
	if err != nil || name == "." {
		return "a program"
	}
	return name
}

// Resize gives the program a new window size.
func (t *Terminal) Resize(w, h int) {
	w, h = max(w, 1), max(h, 1)
	t.mu.Lock()
	same := t.emu.Width() == w && t.emu.Height() == h
	if !same {
		t.emu.Resize(w, h)
		t.scroll = min(t.scroll, t.emu.ScrollbackLen())
	}
	t.mu.Unlock()
	t.fileMu.Lock()
	defer t.fileMu.Unlock()
	if !same && !t.closed {
		_ = pty.Setsize(t.ptmx, size(w, h))
	}
}

// Title is what the shell or program called the window.
func (t *Terminal) Title() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return ansi.Strip(t.title)
}

// Profile is the iTerm2 profile a program inside asked to switch to.
func (t *Terminal) Profile() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.profile
}

// ── Input ──────────────────────────────────────────────────────────────

var cursorKey = regexp.MustCompile(`\x1b\[([A-DHF])`)

// Input passes on what was typed, byte for byte, adjusted for the two
// things the outer terminal cannot know: whether the program inside asked
// for application cursor keys, and whether it understands pastes.
func (t *Terminal) Input(b []byte) {
	t.mu.Lock()
	app, paste := t.modes[ansi.ModeCursorKeys], t.modes[ansi.ModeBracketedPaste]
	scrolled := t.scroll > 0
	t.scroll = 0
	t.mu.Unlock()
	if app {
		b = cursorKey.ReplaceAll(b, []byte("\x1bO$1"))
	}
	if !paste {
		b = bytes.ReplaceAll(b, []byte("\x1b[200~"), nil)
		b = bytes.ReplaceAll(b, []byte("\x1b[201~"), nil)
	}
	t.in.write(b)
	if scrolled {
		t.notify()
	}
}

// Mouse handles an event at (x, y) of the screen. Programs that asked for
// the mouse get it; otherwise the wheel scrolls — a full-screen program by
// arrow keys, as terminals do, the shell through what it has printed.
func (t *Terminal) Mouse(msg tea.MouseMsg, x, y int) {
	m := uv.Mouse{X: x, Y: y, Button: uv.MouseButton(msg.Button)}
	if msg.Shift {
		m.Mod |= uv.ModShift
	}
	if msg.Alt {
		m.Mod |= uv.ModAlt
	}
	if msg.Ctrl {
		m.Mod |= uv.ModCtrl
	}
	wheel := msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelDown

	t.mu.Lock()
	defer t.mu.Unlock()
	click, drag, any := t.modes[ansi.ModeMouseNormal], t.modes[ansi.ModeMouseButtonEvent], t.modes[ansi.ModeMouseAnyEvent]
	if click || drag || any {
		switch {
		case wheel:
			t.emu.SendMouse(uv.MouseWheelEvent(m))
		case msg.Action == tea.MouseActionPress:
			t.emu.SendMouse(uv.MouseClickEvent(m))
		case msg.Action == tea.MouseActionRelease:
			t.emu.SendMouse(uv.MouseReleaseEvent(m))
		case drag || any:
			t.emu.SendMouse(uv.MouseMotionEvent(m))
		}
		return
	}
	if !wheel {
		return
	}
	up := msg.Button == tea.MouseButtonWheelUp
	if t.emu.IsAltScreen() {
		key := "\x1b[B"
		if up {
			key = "\x1b[A"
		}
		if t.modes[ansi.ModeCursorKeys] {
			key = strings.Replace(key, "[", "O", 1)
		}
		t.in.write([]byte(strings.Repeat(key, 3)))
		return
	}
	if up {
		t.scroll = min(t.scroll+3, t.emu.ScrollbackLen())
	} else {
		t.scroll = max(t.scroll-3, 0)
	}
}

// ── Drawing ────────────────────────────────────────────────────────────

// Scrolled is how many lines the view is scrolled back.
func (t *Terminal) Scrolled() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.scroll
}

// View draws the screen as Height lines of exactly Width cells. focused
// adds the cursor: the real one stays hidden, tuiple's panels have none.
func (t *Terminal) View(focused bool) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	w, h := t.emu.Width(), t.emu.Height()
	cursor := t.emu.CursorPosition()
	showCursor := focused && t.scroll == 0 && !t.emu.CursorHidden()

	lines := make([]string, h)
	back := t.emu.ScrollbackLen()
	for y := range h {
		var line uv.Line
		if i := back - t.scroll + y; i < back {
			line = t.emu.Scrollback().Line(i)
		} else {
			line = make(uv.Line, w)
			for x := range w {
				if c := t.emu.CellAt(x, i-back); c != nil {
					line[x] = *c
				}
			}
			if showCursor && i-back == cursor.Y {
				drawCursor(line, cursor.X)
			}
		}
		lines[y] = pad(line, w)
	}
	return strings.Join(lines, "\n")
}

// drawCursor inverts the cell the cursor is on.
func drawCursor(line uv.Line, x int) {
	x = min(max(x, 0), len(line)-1)
	if x < 0 {
		return
	}
	// The right half of a wide character has no cell of its own.
	for x > 0 && line[x].Width == 0 && line[x-1].Width == 2 {
		x--
	}
	c := line[x]
	if c.Content == "" {
		c.Content, c.Width = " ", 1
	}
	c.Style.Attrs ^= uv.AttrReverse
	line[x] = c
}

// pad renders a line and fills it up to w cells, or cuts it there (lines
// scrolled off before a resize can be longer).
func pad(line uv.Line, w int) string {
	s := line.Render()
	n := ansi.StringWidth(s)
	if n > w {
		s = ansi.Truncate(s, w, "")
		n = ansi.StringWidth(s)
	}
	return s + "\x1b[m" + strings.Repeat(" ", w-n)
}

package terminal

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func start(t *testing.T, w, h int) *Terminal {
	t.Helper()
	t.Setenv("PS1", "$ ")
	t.Setenv("ENV", "")
	term, err := Start(Options{Shell: "/bin/sh", Dir: t.TempDir(), Width: w, Height: h})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(term.Close)
	return term
}

// until waits for the screen to satisfy ok.
func until(t *testing.T, term *Terminal, what string, ok func(screen string) bool) {
	t.Helper()
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok(ansi.Strip(term.View(false))) {
			return
		}
	}
	t.Fatalf("never saw %s; screen:\n%s", what, ansi.Strip(term.View(false)))
}

func contains(s string) func(string) bool {
	return func(screen string) bool { return strings.Contains(screen, s) }
}

func TestShellRunsAndExits(t *testing.T) {
	term := start(t, 40, 6)
	term.Input([]byte("echo $((40+2)) $TERM_PROGRAM\r"))
	until(t, term, "the answer", contains("42 tuiple"))
	for _, line := range strings.Split(term.View(true), "\n") {
		if w := ansi.StringWidth(line); w != 40 {
			t.Fatalf("a line is %d cells wide: %q", w, line)
		}
	}
	term.Input([]byte("exit\r"))
	select {
	case <-term.Done():
	case <-time.After(8 * time.Second):
		t.Fatal("still there after exit")
	}
	term.Input([]byte("late\r")) // must not panic or block
	term.Resize(20, 3)
}

func TestRunningAndClose(t *testing.T) {
	term := start(t, 60, 6)
	term.Input([]byte("echo ready\r"))
	until(t, term, "the prompt", contains("ready\n"[:5]))
	term.Input([]byte("sleep 60\r"))
	for deadline := time.Now().Add(8 * time.Second); term.Running() != "sleep"; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("running = %q", term.Running())
		}
	}
	term.Close()
	select {
	case <-term.Done():
	case <-time.After(8 * time.Second):
		t.Fatal("close did not end the shell")
	}
}

func TestScrollbackStaysPutWhileReading(t *testing.T) {
	term := start(t, 30, 5)
	term.Input([]byte("i=0; while [ $i -lt 50 ]; do i=$((i+1)); echo line-$i; done\r"))
	until(t, term, "the last line", contains("line-50"))
	wheel := tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress}
	for range 5 {
		term.Mouse(wheel, 0, 0)
	}
	before := ansi.Strip(term.View(false))
	if strings.Contains(before, "line-50") || !strings.Contains(before, "line-3") {
		t.Fatalf("scrolled view:\n%s", before)
	}
	term.in.write([]byte("echo more; echo more\r")) // output without a keypress
	time.Sleep(300 * time.Millisecond)
	if after := ansi.Strip(term.View(false)); after != before {
		t.Fatalf("the view moved:\n%s\n--- to\n%s", before, after)
	}
	term.Input([]byte("\r")) // typing returns to the live screen
	until(t, term, "the live screen", contains("more"))
}

func TestInputFollowsModes(t *testing.T) {
	term := start(t, 60, 8)
	term.Input([]byte("stty raw -echo; printf '\\033[?1h'; echo set; dd bs=1 count=3 2>/dev/null | od -c; stty sane\r"))
	until(t, term, "the mode", contains("set"))
	time.Sleep(200 * time.Millisecond)
	term.Input([]byte("\x1b[A"))
	until(t, term, "an application arrow", contains("033   O   A"))
	// Without bracketed paste the markers would land in the text.
	term.Input([]byte("\x1b[200~echo pas\x1b[201~ted\r"))
	until(t, term, "clean paste", func(s string) bool {
		return strings.Contains(s, "pasted") && !strings.Contains(s, "200~")
	})
}

func TestRouterSplits(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(r)
	var got []byte
	read := func(in string, size int) string {
		t.Helper()
		if _, err := w.WriteString(in); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, size)
		n, err := router.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		return string(buf[:n])
	}

	if out := read("q", 256); out != "q" {
		t.Fatalf("not routed, yet %q", out)
	}
	router.Route(func(b []byte) { got = append(got, b...) }, [][]byte{{0x1c}, []byte("\x1b[24;3~")})
	out := read("ls\x1b[<0;5;6M\x1b[115;9uж\x1b[24;3~\x1b", 256)
	if out != "\x1b[<0;5;6M\x1b[24;3~" || string(got) != "ls\x1b[115;9uж\x1b" {
		t.Fatalf("ours %q, theirs %q", out, got)
	}

	// A mouse report cut by the end of the buffer is not typed as text.
	got = nil
	out = read("abcd\x1b[<35;10;20Mz", 10)
	buf := make([]byte, 64)
	n, err := router.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if out+string(buf[:n]) != "\x1b[<35;10;20M" || string(got) != "abcdz" {
		t.Fatalf("ours %q + %q, theirs %q", out, buf[:n], got)
	}
	router.Route(nil, nil)
	if out := read("\x1c", 256); out != "\x1c" {
		t.Fatalf("after leaving: %q", out)
	}
}

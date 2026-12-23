package terminal

import (
	"bytes"
	"os"
	"regexp"
	"sync"
)

// Router sits between the keyboard and Bubble Tea. While the built-in
// terminal has the focus, what is typed goes straight to it, unparsed:
// Bubble Tea knows only some of the keys a terminal can send, and a shell
// or an editor wants them all. Mouse events, focus reports and the keys
// that lead out of the terminal still go to Bubble Tea.
//
// It is a File, so Bubble Tea treats it like the terminal it wraps.
type Router struct {
	*os.File

	mu     sync.Mutex
	target func([]byte)
	escape [][]byte // keys tuiple keeps for itself

	held []byte // the start of a sequence cut off by the end of a read
}

// NewRouter wraps the terminal's input.
func NewRouter(f *os.File) *Router { return &Router{File: f} }

// Route sends the keyboard to target, or back to Bubble Tea when nil,
// except for the sequences in escape.
func (r *Router) Route(target func([]byte), escape [][]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.target, r.escape = target, escape
}

var (
	// What the terminal reports about the mouse and its own focus.
	report = regexp.MustCompile(`^\x1b\[(?:<\d+;\d+;\d+[Mm]|[IO])`)
	// Any sequence cut short.
	partial = regexp.MustCompile(`\x1b(?:\[<?[\d;]*)?$`)
)

func (r *Router) Read(p []byte) (int, error) {
	// A mouse report cut in two is put together again.
	k := copy(p, r.held)
	r.held = r.held[:0]
	n, err := r.File.Read(p[k:])
	full := n > 0 && k+n == len(p)
	n += k

	r.mu.Lock()
	target, escape := r.target, r.escape
	r.mu.Unlock()
	if target == nil || n == 0 {
		return n, err
	}

	b := bytes.Clone(p[:n])
	// Only a read that filled the buffer can have been cut off; a lone Esc
	// at the end of a short one is the Esc key.
	if full {
		if at := partial.FindIndex(b); at != nil {
			r.held = append(r.held, b[at[0]:]...)
			b = b[:at[0]]
		}
	}
	ours, theirs := split(b, escape)
	if len(theirs) > 0 {
		target(theirs)
	}
	return copy(p, ours), err
}

// split separates what is tuiple's from what is the terminal's.
func split(b []byte, escape [][]byte) (ours, theirs []byte) {
	for len(b) > 0 {
		if b[0] == 0x1b {
			if at := report.FindIndex(b); at != nil {
				ours, b = append(ours, b[:at[1]]...), b[at[1]:]
				continue
			}
		}
		if n := prefixed(b, escape); n > 0 {
			ours, b = append(ours, b[:n]...), b[n:]
			continue
		}
		theirs, b = append(theirs, b[0]), b[1:]
	}
	return ours, theirs
}

func prefixed(b []byte, seqs [][]byte) int {
	for _, s := range seqs {
		if len(s) > 0 && bytes.HasPrefix(b, s) {
			return len(s)
		}
	}
	return 0
}

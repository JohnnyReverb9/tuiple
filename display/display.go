// Package display makes text from outside — container logs, file
// contents, git output — safe to draw in a cell grid. Such text can carry
// colour codes, carriage returns, tabs and other control characters that
// a terminal acts on rather than shows; drawn as they are, they move the
// cursor and smear whatever is around them.
package display

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// tabWidth is how many spaces a tab becomes.
const tabWidth = 4

// Clean returns s as plain, printable text on one line: escape sequences
// removed, a carriage return keeping only what was written after it (the
// way a terminal shows a redrawn progress line), tabs expanded and any
// other control character dropped.
func Clean(s string) string {
	s = ansi.Strip(s)
	if i := strings.LastIndexByte(strings.TrimRight(s, "\r"), '\r'); i >= 0 {
		s = s[i+1:]
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch {
		case r == '\t':
			n := tabWidth - col%tabWidth
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0):
			// control characters: not shown
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

// Line is Clean, cut to at most w cells (wide characters count double)
// with "…" marking the cut.
func Line(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = Clean(s)
	if ansi.StringWidth(s) <= w {
		return s
	}
	return ansi.Truncate(s, w, "…")
}

// Lines splits text into cleaned lines.
func Lines(text string) []string {
	raw := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, l := range raw {
		raw[i] = Clean(l)
	}
	return raw
}

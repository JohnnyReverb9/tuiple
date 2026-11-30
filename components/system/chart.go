package system

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/theme"
)

// historyLen is how many samples a chart remembers (2 s apart: 4 minutes).
const historyLen = 120

// bars are the eighths a cell can be filled to, bottom up.
var bars = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// chart draws values (0..1, oldest first) as a bar chart w cells wide and
// h rows tall, newest at the right, each column filled in eighths.
func chart(values []float64, w, h int, color lipgloss.TerminalColor) []string {
	if len(values) > w {
		values = values[len(values)-w:]
	}
	rows := make([][]rune, h)
	for r := range rows {
		rows[r] = []rune(strings.Repeat(" ", w))
	}
	offset := w - len(values) // right-align: the newest sample at the edge
	for i, v := range values {
		v = min(max(v, 0), 1)
		eighths := int(v*float64(h*8) + 0.5)
		if v > 0 && eighths == 0 {
			eighths = 1 // anything at all shows as a sliver
		}
		for r := 0; r < h; r++ { // r counts from the bottom
			fill := min(8, max(0, eighths-r*8))
			rows[h-1-r][offset+i] = bars[fill]
		}
	}
	style := lipgloss.NewStyle().Foreground(color)
	axis := theme.Muted
	out := make([]string, h)
	for r := range rows {
		out[r] = axis.Render("▕") + style.Render(string(rows[r])) + axis.Render("▏")
	}
	return out
}

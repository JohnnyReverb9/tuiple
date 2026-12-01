package icons

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// With an accent, folders and documents take it; language icons do not.
func TestAccentColouredIcons(t *testing.T) {
	accent := lipgloss.AdaptiveColor{Light: "#A4532F", Dark: "#E08A62"}
	SetFolderColor(&accent)
	t.Cleanup(func() { SetFolderColor(nil) })
	for _, style := range []string{"nerd", "simple"} {
		SetStyle(style)
		for _, c := range []struct {
			name, ext string
			dir, want bool
		}{
			{"src", "", true, true},
			{"README.md", ".md", false, true},
			{"README", "", false, true},
			{"notes.markdown", ".markdown", false, true},
			{"main.ts", ".ts", false, false},
			{"main.go", ".go", false, false},
		} {
			got := GetIcon(c.name, c.ext, c.dir, false, false).Color == accent
			if got != c.want {
				t.Errorf("%s style, %s: accent %v, want %v", style, c.name, got, c.want)
			}
		}
	}
	SetStyle("nerd")
}

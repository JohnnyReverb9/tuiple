package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// bookokrat, the PDF and e-book reader tuiple opens, follows the accent
// too (with ui.terminal_colors): tuiple keeps a base16 theme of its own in
// bookokrat's config.yaml — custom_themes, an entry named "Tuiple …" — and
// points `theme:` at it. Terracotta is its paper-and-clay palette; the
// other accents a light palette with the accent for keywords and links.
// Blue, or the setting off, puts back the theme that was chosen before,
// remembered next to tuiple's config.

const bookokratPrefix = "Tuiple "

// bookokratConfigPath is bookokrat's settings; $TUIPLE_BOOKOKRAT_CONFIG
// points elsewhere (the tests do).
func bookokratConfigPath() string {
	if p := os.Getenv("TUIPLE_BOOKOKRAT_CONFIG"); p != "" {
		return p
	}
	return filepath.Join(filesystem.HomeDir(), ".config", "bookokrat", "config.yaml")
}

// bookokratPreviousPath remembers the theme tuiple replaced.
func bookokratPreviousPath() string {
	return filepath.Join(filepath.Dir(config.Path()), "bookokrat-theme")
}

// bookokratPalette is the base16 palette for an accent (base00 … base0F).
func bookokratPalette(accent string) []string {
	if accent == "terracotta" {
		return []string{
			"F4F1EB", "E9E4DB", "E6D3C8", "8E8578", "5C5248", "1E1B17", "1E1B17", "1E1B17",
			"A4532F", "7B3A60", "7A5418", "4A6134", "3E6B6B", "2C5367", "A4532F", "5A3B27",
		}
	}
	main, sel := "1d4ed8", "dbeafe"
	for _, a := range theme.Accents {
		if a.Name == accent {
			main = strings.TrimPrefix(a.Main.Light, "#")
			sel = strings.TrimPrefix(a.Selected.Light, "#")
		}
	}
	return []string{
		"FAFAFA", "EEF0F3", strings.ToUpper(sel), "8A8F98", "5C6370", "1F2328", "1F2328", "000000",
		"B91C1C", "C2410C", "A16207", "15803D", "0E7490", strings.ToUpper(main), strings.ToUpper(main), "7C4A2D",
	}
}

func bookokratThemeName(accent string) string {
	if accent == "" {
		return bookokratPrefix + "Blue"
	}
	return bookokratPrefix + strings.ToUpper(accent[:1]) + accent[1:]
}

func bookokratThemeEntry(accent string) []string {
	lines := []string{
		fmt.Sprintf("  - scheme: %q", bookokratThemeName(accent)),
		`    author: "tuiple (follows its accent colour)"`,
	}
	for i, c := range bookokratPalette(accent) {
		lines = append(lines, fmt.Sprintf("    base%02X: %q", i, c))
	}
	return lines
}

var (
	bookokratThemeLine = regexp.MustCompile(`^theme:\s*(.*?)\s*$`)
	bookokratTopKey    = regexp.MustCompile(`^[A-Za-z_][\w-]*:`)
)

// syncBookokratTheme brings bookokrat's theme in line with the accent. It
// does nothing when bookokrat has no config, and writes only on a change.
func syncBookokratTheme(accent string, follow bool) error {
	path := bookokratConfigPath()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	managed := follow && accent != "" && accent != "blue"

	lines, start, end := removeOurThemes(lines)
	if managed {
		entry := bookokratThemeEntry(accent)
		if start < 0 {
			lines = append(lines, "custom_themes:")
			lines = append(lines, entry...)
		} else {
			// After the block's last non-blank line.
			at := end
			for at > start+1 && strings.TrimSpace(lines[at-1]) == "" {
				at--
			}
			lines = append(lines[:at], append(entry, lines[at:]...)...)
		}
	}

	// Point `theme:` at it, or back at the user's own.
	current, at := "", -1
	for i, l := range lines {
		if m := bookokratThemeLine.FindStringSubmatch(l); m != nil {
			current, at = strings.Trim(m[1], `"'`), i
			break
		}
	}
	ours := strings.HasPrefix(current, bookokratPrefix)
	switch {
	case managed:
		if !ours && current != "" {
			_ = os.WriteFile(bookokratPreviousPath(), []byte(current+"\n"), 0o644)
		}
		line := fmt.Sprintf("theme: %q", bookokratThemeName(accent))
		if at < 0 {
			lines = append([]string{line}, lines...)
		} else {
			lines[at] = line
		}
	case ours && at >= 0:
		prev, _ := os.ReadFile(bookokratPreviousPath())
		if name := strings.TrimSpace(string(prev)); name != "" {
			lines[at] = fmt.Sprintf("theme: %q", name)
		} else {
			lines = append(lines[:at], lines[at+1:]...) // bookokrat's default
		}
	}

	out := strings.Join(lines, "\n") + "\n"
	if out == string(raw) {
		return nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(out), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// removeOurThemes drops tuiple's entries from the custom_themes block —
// and the block itself when nothing else is left in it. start and end
// bound what remains of the block ([start, end), start the header line),
// start -1 when there is none.
func removeOurThemes(lines []string) (out []string, start, end int) {
	start = -1
	for i, l := range lines {
		if strings.HasPrefix(l, "custom_themes:") {
			start = i
			break
		}
	}
	if start < 0 {
		return lines, -1, -1
	}
	end = len(lines)
	for i := start + 1; i < len(lines); i++ {
		if bookokratTopKey.MatchString(lines[i]) {
			end = i
			break
		}
	}
	// Split the block into items, each starting at a "- " line.
	var kept []string
	var item []string
	others := false
	flush := func() {
		if len(item) == 0 {
			return
		}
		if strings.Contains(item[0], "scheme:") && strings.Contains(item[0], `"`+bookokratPrefix) {
			item = nil
			return // ours
		}
		kept = append(kept, item...)
		if strings.HasPrefix(strings.TrimSpace(item[0]), "- ") {
			others = true
		}
		item = nil
	}
	for _, l := range lines[start+1 : end] {
		if strings.HasPrefix(strings.TrimSpace(l), "- ") {
			flush()
		}
		item = append(item, l)
	}
	flush()

	out = append(out, lines[:start]...)
	if others {
		out = append(out, lines[start])
		out = append(out, kept...)
		newEnd := len(out)
		out = append(out, lines[end:]...)
		return out, start, newEnd
	}
	out = append(out, lines[end:]...)
	return out, -1, -1
}

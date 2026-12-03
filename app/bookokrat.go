package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// bookokrat, the PDF and e-book reader tuiple opens, follows the accent
// too (with ui.terminal_colors): tuiple keeps a base16 theme of its own in
// bookokrat's config.yaml — custom_themes, an entry named "Tuiple …" — and
// points `theme:` at it. Terracotta is its paper-and-clay palette; every
// other accent, blue included, a light palette with the accent for
// keywords, links and the selection — light or dark, as tuiple's
// Appearance is in effect when it starts. With the setting off, the theme that
// was chosen before comes back, remembered next to tuiple's config.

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

// bookokratPalette is the base16 palette for an accent (base00 … base0F),
// light or dark.
func bookokratPalette(accent string, dark bool) []string {
	if accent == "terracotta" {
		if dark {
			return []string{
				"221D19", "2B2420", "5A3426", "8E8578", "B5AA9C", "E8E1D6", "E8E1D6", "F4F1EB",
				"E08A62", "C98BB0", "D9A65A", "9DB57A", "8CB8B0", "8FB3C7", "E08A62", "C9A27E",
			}
		}
		return []string{
			"F4F1EB", "E9E4DB", "E6D3C8", "8E8578", "5C5248", "1E1B17", "1E1B17", "1E1B17",
			"A4532F", "7B3A60", "7A5418", "4A6134", "3E6B6B", "2C5367", "A4532F", "5A3B27",
		}
	}
	main, sel := "1d4ed8", "dbeafe"
	if dark {
		main, sel = "82aaff", "2d3f76"
	}
	for _, a := range theme.Accents {
		if a.Name == accent {
			main, sel = strings.TrimPrefix(a.Main.Light, "#"), strings.TrimPrefix(a.Selected.Light, "#")
			if dark {
				main, sel = strings.TrimPrefix(a.Main.Dark, "#"), strings.TrimPrefix(a.Selected.Dark, "#")
			}
		}
	}
	main, sel = strings.ToUpper(main), strings.ToUpper(sel)
	if dark {
		return []string{
			"1E2030", "2A2D3E", sel, "6B7089", "9AA0B8", "C8D3F5", "DDE3F7", "FFFFFF",
			"FF757F", "FF966C", "FFC777", "C3E88D", "86E1FC", main, main, "C9A27E",
		}
	}
	return []string{
		"FAFAFA", "EEF0F3", sel, "8A8F98", "5C6370", "1F2328", "1F2328", "000000",
		"B91C1C", "C2410C", "A16207", "15803D", "0E7490", main, main, "7C4A2D",
	}
}

func bookokratThemeName(accent string, dark bool) string {
	if accent == "" {
		accent = "blue"
	}
	name := bookokratPrefix + strings.ToUpper(accent[:1]) + accent[1:]
	if dark {
		name += " Dark"
	}
	return name
}

func bookokratThemeEntry(accent string, dark bool) []string {
	lines := []string{
		fmt.Sprintf("  - scheme: %q", bookokratThemeName(accent, dark)),
		`    author: "tuiple (follows its accent colour)"`,
	}
	for i, c := range bookokratPalette(accent, dark) {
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
func syncBookokratTheme(accent string, follow, dark bool) error {
	path := bookokratConfigPath()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	managed := follow

	lines, start, end := removeOurThemes(lines)
	if managed {
		entry := bookokratThemeEntry(accent, dark)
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
		line := fmt.Sprintf("theme: %q", bookokratThemeName(accent, dark))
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

// ── Russian layout ───────────────────────────────────────────────────
//
// bookokrat matches the characters a key types, so on the Russian layout
// its shortcuts go dead — Space+g arrives as Space+п. With tuiple's
// Cyrillic-layout setting on, tuiple writes the Russian twin of every
// binding (bookokrat's defaults, with the user's own overrides applied)
// into a generated block of bookokrat's keybindings.toml, and keeps it
// current as bookokrat or those overrides change.

const (
	bookokratKeysBegin = "# >>> tuiple: Russian layout (generated; edit the bindings above it instead) >>>"
	bookokratKeysEnd   = "# <<< tuiple: Russian layout <<<"
)

// bookokratKeysPath is bookokrat's keybindings; $TUIPLE_BOOKOKRAT_KEYS
// points elsewhere (the tests do).
func bookokratKeysPath() string {
	if p := os.Getenv("TUIPLE_BOOKOKRAT_KEYS"); p != "" {
		return p
	}
	return filepath.Join(filesystem.HomeDir(), ".config", "bookokrat", "keybindings.toml")
}

// bookokratDefaultBindings asks bookokrat for its default bindings; a
// variable, so the tests need no bookokrat.
var bookokratDefaultBindings = func() (string, error) {
	if _, err := exec.LookPath("bookokrat"); err != nil {
		return "", err
	}
	out, err := exec.Command("bookokrat", "--print-default-keybindings").Output()
	return string(out), err
}

// bookokratBinding matches a dotted binding line: context."keys" = "action".
var bookokratBinding = regexp.MustCompile(`^\s*([\w.]+)\."((?:[^"\\]|\\.)*)"\s*=\s*"([^"]*)"`)

// latinToCyrillic is the Russian character on each key, the reverse of
// cyrillicToLatin — without keys whose Russian character is itself ASCII
// ("/" types "."), which would collide with real bindings.
var latinToCyrillic = func() map[rune]rune {
	m := map[rune]rune{}
	for cyr, lat := range cyrillicToLatin {
		if cyr > 127 {
			m[lat] = cyr
		}
	}
	return m
}()

// russianKeys is the key notation with every character the Russian layout
// types differently replaced; ok is false when nothing changes. Named
// keys and Ctrl / Alt / Shift chords (<C-d>, <Tab>) are left as they are,
// except <lt> and <gt>, which are characters too.
func russianKeys(keys string) (string, bool) {
	var b strings.Builder
	changed := false
	for i := 0; i < len(keys); {
		if keys[i] == '<' {
			j := strings.IndexByte(keys[i:], '>')
			if j > 0 {
				tok := keys[i : i+j+1]
				lat := map[string]rune{"<lt>": '<', "<gt>": '>'}[strings.ToLower(tok)]
				if cyr, ok := latinToCyrillic[lat]; ok && lat != 0 {
					b.WriteRune(cyr)
					changed = true
				} else {
					b.WriteString(tok)
				}
				i += j + 1
				continue
			}
		}
		r, size := rune(keys[i]), 1
		if cyr, ok := latinToCyrillic[r]; ok {
			b.WriteRune(cyr)
			changed = true
		} else {
			b.WriteRune(r)
		}
		i += size
	}
	return b.String(), changed
}

// bookokratRussianBlock builds the generated bindings from bookokrat's
// defaults and the user's own lines (everything outside the block).
func bookokratRussianBlock(defaults string, own []string) []string {
	type binding struct{ ctx, keys, action string }
	var order []string
	final := map[string]binding{}
	add := func(line string) {
		m := bookokratBinding.FindStringSubmatch(line)
		if m == nil {
			return
		}
		keys := strings.ReplaceAll(m[2], `\"`, `"`)
		id := m[1] + "\x00" + keys
		if _, seen := final[id]; !seen {
			order = append(order, id)
		}
		final[id] = binding{m[1], keys, m[3]}
	}
	for _, l := range strings.Split(defaults, "\n") {
		add(l)
	}
	for _, l := range own {
		add(l) // the user's overrides win
	}
	out := []string{bookokratKeysBegin}
	for _, id := range order {
		bd := final[id]
		ru, ok := russianKeys(bd.keys)
		if !ok || bd.action == "nop" {
			continue
		}
		if _, taken := final[bd.ctx+"\x00"+ru]; taken {
			continue // bound already, by bookokrat or the user
		}
		out = append(out, fmt.Sprintf("%s.%s = %q", bd.ctx, strconv.Quote(ru), bd.action))
	}
	return append(out, bookokratKeysEnd)
}

// syncBookokratKeys writes (or, with the setting off, removes) the
// generated Russian-layout block. Nothing happens without bookokrat.
func syncBookokratKeys(enabled bool) error {
	path := bookokratKeysPath()
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var own []string
	inBlock := false
	for _, l := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		switch {
		case l == bookokratKeysBegin:
			inBlock = true
		case l == bookokratKeysEnd:
			inBlock = false
		case !inBlock:
			own = append(own, l)
		}
	}
	for len(own) > 0 && strings.TrimSpace(own[len(own)-1]) == "" {
		own = own[:len(own)-1]
	}
	lines := own
	if enabled {
		defaults, err := bookokratDefaultBindings()
		if err != nil {
			return nil // no bookokrat: nothing to do
		}
		lines = append(append(append([]string(nil), own...), ""), bookokratRussianBlock(defaults, own)...)
	}
	out := strings.Join(lines, "\n") + "\n"
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		out = ""
	}
	if out == string(raw) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(out), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

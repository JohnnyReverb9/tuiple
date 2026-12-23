package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Terminal colours that follow the accent.
//
// The nvim-ide installer gives iTerm2 a dynamic profile, "nvim IDE". With
// ui.terminal_colors on, tuiple writes the accent's colours into it, and
// iTerm2 repaints open windows by itself: terracotta brings its whole
// palette (paper background, clay cursor, warm ANSI colours), the other
// accents the cursor and the selection, blue leaves the profile as it was.
// The Appearance setting picks the variants for macOS's light and dark
// mode (auto: light in light, dark in dark).
// nvim-ide/iterm/colors.py writes the same colours by hand.

// itermProfilePath is the nvim-ide profile; $TUIPLE_ITERM_PROFILE points
// elsewhere (the tests do).
func itermProfilePath() string {
	if p := os.Getenv("TUIPLE_ITERM_PROFILE"); p != "" {
		return p
	}
	return filepath.Join(filesystem.HomeDir(), "Library", "Application Support", "iTerm2", "DynamicProfiles", "nvim-ide.json")
}

// itermProfileExists reports whether there is a profile to colour.
func itermProfileExists() bool {
	_, err := os.Stat(itermProfilePath())
	return err == nil
}

// terracottaTerminal is the Terracotta terminal palette, as in colors.py.
var terracottaTerminal = map[string]string{
	"Background Color": "#F4F1EB", "Foreground Color": "#1E1B17", "Bold Color": "#1E1B17",
	"Cursor Color": "#A4532F", "Cursor Text Color": "#F4F1EB", "Cursor Guide Color": "#ECE8E0",
	"Selection Color": "#E6D3C8", "Selected Text Color": "#1E1B17", "Link Color": "#2C5367",
	"Badge Color":  "#A4532F",
	"Ansi 0 Color": "#1E1B17", "Ansi 1 Color": "#A4532F", "Ansi 2 Color": "#4A6134",
	"Ansi 3 Color": "#7A5418", "Ansi 4 Color": "#2C5367", "Ansi 5 Color": "#7B3A60",
	"Ansi 6 Color": "#3E6B6B", "Ansi 7 Color": "#E9E4DB", "Ansi 8 Color": "#5C5248",
	"Ansi 9 Color": "#AC6142", "Ansi 10 Color": "#5E7A45", "Ansi 11 Color": "#9A6D25",
	"Ansi 12 Color": "#3D6C85", "Ansi 13 Color": "#97507A", "Ansi 14 Color": "#4F8484",
	"Ansi 15 Color": "#F4F1EB",
}

// The profile keeps separate colours for macOS's light and dark mode
// ("Use separate colors for light and dark mode" in the parent profile).
const (
	itermLight = " (Light)"
	itermDark  = " (Dark)"
)

// terracottaDarkTerminal is Terracotta's dark twin: warm umber night,
// paper-coloured text, the clay brightened.
var terracottaDarkTerminal = map[string]string{
	"Background Color": "#221D19", "Foreground Color": "#E8E1D6", "Bold Color": "#E8E1D6",
	"Cursor Color": "#E08A62", "Cursor Text Color": "#221D19", "Cursor Guide Color": "#2E2722",
	"Selection Color": "#5A3426", "Selected Text Color": "#E8E1D6", "Link Color": "#8FB3C7",
	"Badge Color":  "#E08A62",
	"Ansi 0 Color": "#2B2420", "Ansi 1 Color": "#E08A62", "Ansi 2 Color": "#9DB57A",
	"Ansi 3 Color": "#D9A65A", "Ansi 4 Color": "#8FB3C7", "Ansi 5 Color": "#C98BB0",
	"Ansi 6 Color": "#8CB8B0", "Ansi 7 Color": "#B5AA9C", "Ansi 8 Color": "#5A4F45",
	"Ansi 9 Color": "#F0A07A", "Ansi 10 Color": "#B3CB90", "Ansi 11 Color": "#E8BC73",
	"Ansi 12 Color": "#A8C6D8", "Ansi 13 Color": "#DAA3C3", "Ansi 14 Color": "#A3CCC5",
	"Ansi 15 Color": "#E8E1D6",
}

// Plain light and dark palettes, for an accent other than terracotta when
// the appearance is forced against macOS's mode — light colours in dark
// mode or the other way round — and the profile's own would not match.
var (
	plainLightTerminal = map[string]string{
		"Background Color": "#FAFAFA", "Foreground Color": "#1F2328", "Bold Color": "#1F2328",
		"Cursor Guide Color": "#EEF0F3", "Selected Text Color": "#1F2328", "Link Color": "#1D4ED8",
		"Ansi 0 Color": "#1F2328", "Ansi 1 Color": "#B91C1C", "Ansi 2 Color": "#15803D",
		"Ansi 3 Color": "#A16207", "Ansi 4 Color": "#1D4ED8", "Ansi 5 Color": "#7E22CE",
		"Ansi 6 Color": "#0E7490", "Ansi 7 Color": "#E5E7EB", "Ansi 8 Color": "#6B7280",
		"Ansi 9 Color": "#DC2626", "Ansi 10 Color": "#16A34A", "Ansi 11 Color": "#CA8A04",
		"Ansi 12 Color": "#2563EB", "Ansi 13 Color": "#9333EA", "Ansi 14 Color": "#0891B2",
		"Ansi 15 Color": "#F9FAFB",
	}
	plainDarkTerminal = map[string]string{
		"Background Color": "#222436", "Foreground Color": "#C8D3F5", "Bold Color": "#C8D3F5",
		"Cursor Guide Color": "#2F334D", "Selected Text Color": "#C8D3F5", "Link Color": "#82AAFF",
		"Ansi 0 Color": "#1B1D2B", "Ansi 1 Color": "#FF757F", "Ansi 2 Color": "#C3E88D",
		"Ansi 3 Color": "#FFC777", "Ansi 4 Color": "#82AAFF", "Ansi 5 Color": "#C099FF",
		"Ansi 6 Color": "#86E1FC", "Ansi 7 Color": "#828BB8", "Ansi 8 Color": "#444A73",
		"Ansi 9 Color": "#FF8D94", "Ansi 10 Color": "#C7FB6D", "Ansi 11 Color": "#FFD8AB",
		"Ansi 12 Color": "#9AB8FF", "Ansi 13 Color": "#CAABFF", "Ansi 14 Color": "#B2EBFF",
		"Ansi 15 Color": "#C8D3F5",
	}
)

// terminalColors is what the accent paints one of the profile's two modes
// with (nil: the profile's own colours). dark picks the variant; native
// says whether it matches the mode it goes into — dark colours in dark
// mode. Terracotta brings its whole palette; another accent its cursor and
// selection, over a plain palette when the variant does not match.
func terminalColors(accent string, dark, native bool) map[string]string {
	if accent == "terracotta" {
		if dark {
			return terracottaDarkTerminal
		}
		return terracottaTerminal
	}
	out := map[string]string{}
	if !native {
		base := plainLightTerminal
		if dark {
			base = plainDarkTerminal
		}
		for k, v := range base {
			out[k] = v
		}
	} else if accent == "blue" || accent == "" {
		return nil // the profile as it was
	}
	for _, a := range theme.Accents {
		if a.Name == accent || (accent == "" && a.Name == "blue") {
			main, sel, text := a.Main.Light, a.Selected.Light, "#ffffff"
			if dark {
				main, sel, text = a.Main.Dark, a.Selected.Dark, "#1b1d2b"
			}
			out["Cursor Color"], out["Cursor Text Color"] = main, text
			out["Selection Color"], out["Badge Color"] = sel, main
		}
	}
	return out
}

func itermColor(hex string) map[string]any {
	h := strings.TrimPrefix(hex, "#")
	comp := func(i int) float64 {
		v, _ := strconv.ParseUint(h[i:i+2], 16, 8)
		return float64(v) / 255
	}
	return map[string]any{
		"Red Component": comp(0), "Green Component": comp(2), "Blue Component": comp(4),
		"Alpha Component": 1.0, "Color Space": "sRGB",
	}
}

// SyncTerminal brings the terminal and bookokrat in line with the
// settings — colours, and bookokrat's Russian-layout keys; main calls it
// at start, applySettings after every change.
func SyncTerminal(c config.Config) error {
	err := syncTerminalColors(c.UI.Accent, c.UI.TerminalColors, c.UI.Appearance)
	for _, sync := range []func() error{
		func() error { return syncBookokratTheme(c.UI.Accent, c.UI.TerminalColors, isDark(c)) },
		func() error { return syncBookokratKeys(c.Keys.CyrillicLayout) },
	} {
		if e := sync(); err == nil {
			err = e
		}
	}
	return err
}

// syncTerminalColors writes the accent's colours into the iTerm2 profile.
// It does nothing without the profile, and writes only on a change.
func syncTerminalColors(accent string, follow bool, appearance string) error {
	path := itermProfilePath()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	profiles, _ := doc["Profiles"].([]any)
	if len(profiles) == 0 {
		return nil
	}
	want := map[string]any{}
	if follow {
		// Each mode gets the variant the appearance asks for: auto puts the
		// light one in light mode and the dark one in dark mode.
		for _, slot := range []struct {
			suffix   string
			dark     bool
			slotDark bool
		}{
			{itermLight, appearance == "dark", false},
			{itermDark, appearance != "light", true},
		} {
			for k, v := range terminalColors(accent, slot.dark, slot.dark == slot.slotDark) {
				want[k+slot.suffix] = itermColor(v)
			}
		}
	}
	// The colour keys tuiple manages: every one of the palette, both modes.
	changed := false
	var managed []string
	for k := range terracottaTerminal {
		managed = append(managed, k+itermLight, k+itermDark)
	}
	// Two profiles: the shell's, and the one Neovim switches to for its
	// Cmd keys. They have to look the same.
	for _, p := range profiles {
		profile, ok := p.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range managed {
			old, had := profile[key]
			nv, has := want[key]
			switch {
			case has && (!had || !sameColor(old, nv)):
				profile[key] = nv
				changed = true
			case !has && had:
				delete(profile, key)
				changed = true
			}
		}
	}
	if !changed {
		return nil
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(out, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sameColor(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func terminalColorsDesc() string {
	if !itermProfileExists() {
		return "bookokrat's theme; the terminal too with the \"nvim IDE\" iTerm2 profile (nvim-ide/install.sh)"
	}
	return "iTerm2's \"nvim IDE\" profile and bookokrat's theme: terracotta's paper, or the accent's colours"
}

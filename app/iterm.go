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
// Only the light-mode colours are set; dark mode keeps the parent's.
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

const itermLight = " (Light)"

// terminalColors is what the accent paints the terminal with (nil: the
// profile's own colours).
func terminalColors(accent string) map[string]string {
	switch accent {
	case "terracotta":
		return terracottaTerminal
	case "blue", "":
		return nil
	}
	for _, a := range theme.Accents {
		if a.Name == accent {
			return map[string]string{
				"Cursor Color": a.Main.Light, "Cursor Text Color": "#ffffff",
				"Selection Color": a.Selected.Light, "Badge Color": a.Main.Light,
			}
		}
	}
	return nil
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
	err := syncTerminalColors(c.UI.Accent, c.UI.TerminalColors)
	for _, sync := range []func() error{
		func() error { return syncBookokratTheme(c.UI.Accent, c.UI.TerminalColors) },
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
func syncTerminalColors(accent string, follow bool) error {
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
	profile, ok := profiles[0].(map[string]any)
	if !ok {
		return nil
	}
	want := map[string]any{}
	if follow {
		for k, v := range terminalColors(accent) {
			want[k+itermLight] = itermColor(v)
		}
	}
	// The colour keys tuiple manages: every light-mode one of the palette.
	changed := false
	for k := range terracottaTerminal {
		key := k + itermLight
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

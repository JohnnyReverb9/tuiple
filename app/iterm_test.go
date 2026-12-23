package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The profile Neovim switches to must not look different from the shell's.
func TestTerminalColorsReachBothProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nvim-ide.json")
	t.Setenv("TUIPLE_ITERM_PROFILE", path)
	os.WriteFile(path, []byte(`{"Profiles":[{"Name":"nvim IDE"},{"Name":"nvim IDE editor"}]}`), 0o644)
	for _, accent := range []string{"terracotta", "purple"} {
		if err := syncTerminalColors(accent, true, "auto"); err != nil {
			t.Fatal(err)
		}
		var doc struct{ Profiles []map[string]any }
		raw, _ := os.ReadFile(path)
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		shell, editor := doc.Profiles[0], doc.Profiles[1]
		if len(shell) < 5 || len(shell) != len(editor) || !sameColor(shell["Cursor Color (Light)"], editor["Cursor Color (Light)"]) {
			t.Fatalf("%s: %d colours in one, %d in the other", accent, len(shell), len(editor))
		}
	}
}

func TestTerminalColorsFollowAccent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nvim-ide.json")
	t.Setenv("TUIPLE_ITERM_PROFILE", path)
	if err := syncTerminalColors("terracotta", true, "auto"); err != nil {
		t.Fatalf("no profile should be a no-op, got %v", err)
	}
	original := `{"Profiles":[{"Name":"nvim IDE","Keyboard Map":{"0x64-0x100000":{"Action":10,"Text":"[100;9u"}},"Option Key Sends":2}]}`
	os.WriteFile(path, []byte(original), 0o644)

	slot := func(suffix string) map[string]any {
		t.Helper()
		var doc struct{ Profiles []map[string]any }
		raw, _ := os.ReadFile(path)
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Profiles[0]["Keyboard Map"] == nil || doc.Profiles[0]["Name"] != "nvim IDE" {
			t.Fatal("the profile lost its other settings")
		}
		out := map[string]any{}
		for k, v := range doc.Profiles[0] {
			if strings.HasSuffix(k, suffix) {
				out[k] = v
			}
		}
		return out
	}
	red := func(m map[string]any, key string) float64 {
		return m[key].(map[string]any)["Red Component"].(float64)
	}

	// auto: the light variant in light mode, the dark one in dark mode.
	syncTerminalColors("terracotta", true, "auto")
	light, dark := slot(itermLight), slot(itermDark)
	if len(light) != len(terracottaTerminal) || len(dark) != len(terracottaDarkTerminal) {
		t.Fatalf("terracotta: %d light, %d dark colours", len(light), len(dark))
	}
	if r := red(light, "Background Color (Light)"); r < 0.95 || r > 0.96 { // F4
		t.Fatalf("light background %v", r)
	}
	if r := red(dark, "Background Color (Dark)"); r < 0.13 || r > 0.14 { // 22
		t.Fatalf("dark background %v", r)
	}

	// Writing the same again leaves the file alone.
	info, _ := os.Stat(path)
	time.Sleep(10 * time.Millisecond)
	syncTerminalColors("terracotta", true, "auto")
	if again, _ := os.Stat(path); !again.ModTime().Equal(info.ModTime()) {
		t.Fatal("rewrote an unchanged profile")
	}

	// Another accent: cursor and selection in each mode, no background.
	syncTerminalColors("purple", true, "auto")
	light, dark = slot(itermLight), slot(itermDark)
	if _, ok := light["Background Color (Light)"]; ok || len(light) != 4 || len(dark) != 4 {
		t.Fatalf("purple: %v / %v", light, dark)
	}

	// Forced dark: blue keeps dark mode as it was, but light mode needs a
	// whole dark palette, the profile's own being light.
	syncTerminalColors("blue", true, "dark")
	light, dark = slot(itermLight), slot(itermDark)
	if len(dark) != 0 || red(light, "Background Color (Light)") > 0.2 {
		t.Fatalf("blue/dark: %d dark colours, light background %v", len(dark), light["Background Color (Light)"])
	}
	// Forced light: terracotta's paper in both modes.
	syncTerminalColors("terracotta", true, "light")
	if r := red(slot(itermDark), "Background Color (Dark)"); r < 0.95 {
		t.Fatalf("terracotta/light in dark mode: background %v", r)
	}

	for _, c := range []struct {
		accent, appearance string
		follow             bool
	}{{"blue", "auto", true}, {"terracotta", "auto", false}} {
		syncTerminalColors("terracotta", true, "auto")
		syncTerminalColors(c.accent, c.follow, c.appearance)
		if n := len(slot(itermLight)) + len(slot(itermDark)); n != 0 {
			t.Fatalf("%s/%s/%v left %d colours", c.accent, c.appearance, c.follow, n)
		}
	}
	raw, _ := os.ReadFile(path)
	var a1, a2 any
	json.Unmarshal(raw, &a1)
	json.Unmarshal([]byte(original), &a2)
	if !sameColor(a1, a2) {
		t.Fatalf("not back to the original:\n%s", raw)
	}
}

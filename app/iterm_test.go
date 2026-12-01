package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTerminalColorsFollowAccent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nvim-ide.json")
	t.Setenv("TUIPLE_ITERM_PROFILE", path)
	if err := syncTerminalColors("terracotta", true); err != nil {
		t.Fatalf("no profile should be a no-op, got %v", err)
	}
	original := `{"Profiles":[{"Name":"nvim IDE","Keyboard Map":{"0x64-0x100000":{"Action":10,"Text":"[100;9u"}},"Option Key Sends":2}]}`
	os.WriteFile(path, []byte(original), 0o644)

	light := func() map[string]any {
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
			if strings.HasSuffix(k, itermLight) {
				out[k] = v
			}
		}
		return out
	}

	syncTerminalColors("terracotta", true)
	got := light()
	if len(got) != len(terracottaTerminal) {
		t.Fatalf("terracotta: %d colours", len(got))
	}
	bg := got["Background Color (Light)"].(map[string]any)
	if r := bg["Red Component"].(float64); r < 0.95 || r > 0.96 { // F4 = 244/255
		t.Fatalf("background %v", bg)
	}

	// Writing the same again leaves the file alone.
	info, _ := os.Stat(path)
	time.Sleep(10 * time.Millisecond)
	syncTerminalColors("terracotta", true)
	if again, _ := os.Stat(path); !again.ModTime().Equal(info.ModTime()) {
		t.Fatal("rewrote an unchanged profile")
	}

	syncTerminalColors("purple", true)
	got = light()
	if _, ok := got["Background Color (Light)"]; ok || len(got) != 4 {
		t.Fatalf("purple: %v", got)
	}

	for _, c := range []struct {
		accent string
		follow bool
	}{{"blue", true}, {"terracotta", false}} {
		syncTerminalColors("terracotta", true)
		syncTerminalColors(c.accent, c.follow)
		if got := light(); len(got) != 0 {
			t.Fatalf("%s/%v left %d colours", c.accent, c.follow, len(got))
		}
	}
}

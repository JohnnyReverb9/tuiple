package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JohnnyReverb9/tuiple/config"
)

func TestBookokratFollowsAccent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("TUIPLE_BOOKOKRAT_CONFIG", path)
	tempConfig(t, func(*config.Config) {}) // keeps the "previous theme" file in a temp dir
	if err := syncBookokratTheme("terracotta", true); err != nil {
		t.Fatalf("no config should be a no-op: %v", err)
	}
	original := "version: 3\ntheme: \"Moonfly\"\nmargin: 0\n\n# Custom Themes\n# custom_themes:\n#   - scheme: \"Mine\"\n\nnav_panel_width: null\nlookup_command: 'jh'\n"
	os.WriteFile(path, []byte(original), 0o644)
	read := func() string { b, _ := os.ReadFile(path); return string(b) }

	syncBookokratTheme("terracotta", true)
	got := read()
	for _, want := range []string{`theme: "Tuiple Terracotta"`, "custom_themes:\n  - scheme: \"Tuiple Terracotta\"", `base00: "F4F1EB"`, `base0E: "A4532F"`, "lookup_command: 'jh'", "# custom_themes:"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	// The same again changes nothing; another accent replaces the entry.
	syncBookokratTheme("terracotta", true)
	if read() != got {
		t.Fatal("a second sync changed the file")
	}
	syncBookokratTheme("green", true)
	got = read()
	if strings.Count(got, "scheme:") != 2 || !strings.Contains(got, `theme: "Tuiple Green"`) || strings.Contains(got, "Terracotta") || !strings.Contains(got, `base0D: "15803D"`) {
		t.Fatalf("green:\n%s", got) // 2: ours plus the commented-out example
	}
	// Blue (or the setting off) puts the user's theme back and leaves no trace.
	syncBookokratTheme("blue", true)
	if read() != original {
		t.Fatalf("blue did not restore the original:\n%s", read())
	}

	// Themes of the user's own survive, and so does their block.
	own := original + "custom_themes:\n  - scheme: \"Mine\"\n    base00: \"000000\"\nversion_tail: 1\n"
	os.WriteFile(path, []byte(own), 0o644)
	syncBookokratTheme("terracotta", true)
	got = read()
	if !strings.Contains(got, `scheme: "Mine"`) || !strings.Contains(got, `scheme: "Tuiple Terracotta"`) || strings.Count(got, "\ncustom_themes:") != 1 {
		t.Fatalf("own themes:\n%s", got)
	}
	syncBookokratTheme("terracotta", false)
	if read() != own {
		t.Fatalf("switching off did not restore:\n%s", read())
	}
}

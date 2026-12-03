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
	if err := syncBookokratTheme("terracotta", true, false); err != nil {
		t.Fatalf("no config should be a no-op: %v", err)
	}
	original := "version: 3\ntheme: \"Moonfly\"\nmargin: 0\n\n# Custom Themes\n# custom_themes:\n#   - scheme: \"Mine\"\n\nnav_panel_width: null\nlookup_command: 'jh'\n"
	os.WriteFile(path, []byte(original), 0o644)
	read := func() string { b, _ := os.ReadFile(path); return string(b) }

	syncBookokratTheme("terracotta", true, false)
	got := read()
	for _, want := range []string{`theme: "Tuiple Terracotta"`, "custom_themes:\n  - scheme: \"Tuiple Terracotta\"", `base00: "F4F1EB"`, `base0E: "A4532F"`, "lookup_command: 'jh'", "# custom_themes:"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	// The same again changes nothing; another accent replaces the entry.
	syncBookokratTheme("terracotta", true, false)
	if read() != got {
		t.Fatal("a second sync changed the file")
	}
	syncBookokratTheme("green", true, false)
	got = read()
	if strings.Count(got, "scheme:") != 2 || !strings.Contains(got, `theme: "Tuiple Green"`) || strings.Contains(got, "Terracotta") || !strings.Contains(got, `base0D: "15803D"`) {
		t.Fatalf("green:\n%s", got) // 2: ours plus the commented-out example
	}
	// Blue gets its theme too.
	syncBookokratTheme("blue", true, false)
	if got = read(); !strings.Contains(got, `theme: "Tuiple Blue"`) || !strings.Contains(got, `base0D: "1D4ED8"`) {
		t.Fatalf("blue:\n%s", got)
	}
	// Dark: the dark twin, under its own name.
	syncBookokratTheme("terracotta", true, true)
	if got = read(); !strings.Contains(got, `theme: "Tuiple Terracotta Dark"`) || !strings.Contains(got, `base00: "221D19"`) || strings.Count(got, "Tuiple") != 2 {
		t.Fatalf("dark:\n%s", got)
	}
	// The setting off puts the user's theme back and leaves no trace.
	syncBookokratTheme("blue", false, false)
	if read() != original {
		t.Fatalf("switching off did not restore the original:\n%s", read())
	}

	// Themes of the user's own survive, and so does their block.
	own := original + "custom_themes:\n  - scheme: \"Mine\"\n    base00: \"000000\"\nversion_tail: 1\n"
	os.WriteFile(path, []byte(own), 0o644)
	syncBookokratTheme("terracotta", true, false)
	got = read()
	if !strings.Contains(got, `scheme: "Mine"`) || !strings.Contains(got, `scheme: "Tuiple Terracotta"`) || strings.Count(got, "\ncustom_themes:") != 1 {
		t.Fatalf("own themes:\n%s", got)
	}
	syncBookokratTheme("terracotta", false, false)
	if read() != own {
		t.Fatalf("switching off did not restore:\n%s", read())
	}
}

func TestBookokratRussianKeys(t *testing.T) {
	for in, want := range map[string]string{
		"<Space>g": "<Space>п", "gg": "пп", "G": "П", "<C-d>": "", "<Tab>": "",
		"<Space><lt>": "<Space>Б", "{": "Х", ",": "б", "/": "", "?": "", "0": "",
	} {
		got, ok := russianKeys(in)
		if (want == "") == ok || (ok && got != want) {
			t.Errorf("%q → %q (%v), want %q", in, got, ok, want)
		}
	}

	path := filepath.Join(t.TempDir(), "keybindings.toml")
	t.Setenv("TUIPLE_BOOKOKRAT_KEYS", path)
	prev := bookokratDefaultBindings
	t.Cleanup(func() { bookokratDefaultBindings = prev })
	bookokratDefaultBindings = func() (string, error) {
		return `# defaults
global."<Space>g"           = "go_to_page"   # Jump
pdf."l"                     = "next_page"
pdf."j"                     = "scroll_down"
content."<C-d>"             = "scroll_half_down"
pdf."д"                     = "zoom_in"
`, nil
	}
	own := "# mine\npdf.\"j\" = \"scroll_up\"\nglobal.\"<Space>g\" = \"nop\"\n"
	os.WriteFile(path, []byte(own), 0o644)
	read := func() string { b, _ := os.ReadFile(path); return string(b) }

	if err := syncBookokratKeys(true); err != nil {
		t.Fatal(err)
	}
	got := read()
	if !strings.HasPrefix(got, own) {
		t.Fatalf("the user's lines moved:\n%s", got)
	}
	for _, want := range []string{
		`pdf."о" = "scroll_up"`, // the user's override, not the default
		bookokratKeysBegin, bookokratKeysEnd,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"<Space>п", `"<C-d>"`, `pdf."д" = "next_page"`} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("%q should not be there (disabled / chord / taken):\n%s", unwanted, got)
		}
	}
	// Again: unchanged. Off: back to exactly the user's file.
	syncBookokratKeys(true)
	if read() != got {
		t.Fatal("a second sync changed the file")
	}
	syncBookokratKeys(false)
	if read() != own {
		t.Fatalf("switching off left:\n%s", read())
	}
}

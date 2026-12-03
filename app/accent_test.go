package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// The accent is picked on the Layout tab and takes effect at once.
func TestAccentSetting(t *testing.T) {
	m := newTestModel(t, project(t))
	t.Cleanup(func() { theme.SetAccent("blue") })
	m = press(t, m, ",")
	if !m.settingsPopup.IsActive() {
		t.Fatal("settings did not open")
	}
	m.settingsPopup.setTab(tabLayout)
	for i := 0; i < 20 && m.settingsPopup.currentRow().label != "Accent color"; i++ {
		m.settingsPopup, _ = m.settingsPopup.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if !strings.Contains(ansi.Strip(m.View()), "● blue") {
		t.Fatalf("accent row:\n%s", ansi.Strip(m.View()))
	}
	// ← from blue wraps to the last accent, terracotta.
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m = settle(t, next.(Model), cmd)
	if got := config.Get().UI.Accent; got != "terracotta" {
		t.Fatalf("saved accent = %q", got)
	}
	if theme.CurrentAccent() != "terracotta" || theme.AccentBlue != theme.Accents[len(theme.Accents)-1].Main {
		t.Fatalf("palette not switched: %s", theme.CurrentAccent())
	}
	if !strings.Contains(ansi.Strip(m.View()), "● terracotta") {
		t.Fatal("row does not show the new accent")
	}
}

func TestUnknownAccentFallsBack(t *testing.T) {
	t.Cleanup(func() { theme.SetAccent("blue") })
	theme.SetAccent("Terracotta")
	if theme.CurrentAccent() != "terracotta" {
		t.Fatal("names are not case-insensitive")
	}
	theme.SetAccent("chartreuse")
	if theme.CurrentAccent() != "blue" || theme.FgColor != theme.Accents[0].Main && theme.AccentBlue != theme.Accents[0].Main {
		t.Fatal("unknown accent did not fall back to blue")
	}
}

// The accent row's dot has a colour of its own; the name after it keeps
// the row's colour and the cursor bar.
func TestAccentRowKeepsItsStyleAfterTheDot(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	p := NewSettingsPopup()
	p.SetSize(110, 30)
	row := settingRow{kind: settingChoice, label: "Accent color", value: func(config.Config) string { return accentSwatch("terracotta") }}
	line := p.renderRow(row, config.Get(), true, 100)
	i := strings.Index(line, "terracotta")
	if i < 0 {
		t.Fatalf("no name in %q", line)
	}
	before := line[:i]
	last := before[strings.LastIndex(before, "\x1b["):]
	if !strings.Contains(last, "48;") || !strings.Contains(last, "38;") {
		t.Fatalf("name drawn with %q — row colour or background lost", last)
	}
}

// Settings reopen on the tab they were closed on.
func TestSettingsRememberTheTab(t *testing.T) {
	m := newTestModel(t, project(t))
	m = press(t, m, ",")
	m = press(t, m, "4") // Layout
	m = press(t, m, "esc")
	if m.settingsPopup.IsActive() {
		t.Fatal("Esc did not close settings")
	}
	m = press(t, m, ",")
	if m.settingsPopup.tab != tabLayout {
		t.Fatalf("reopened on tab %d, want Layout", m.settingsPopup.tab)
	}
	// A tab that is gone (Project outside a repository) falls back to the first.
	m.settingsPopup.tab = tabProject
	m = press(t, m, "esc")
	m = press(t, m, ",")
	if m.settingsPopup.tab != tabDelete {
		t.Fatalf("reopened on missing tab %d", m.settingsPopup.tab)
	}
}

// The : prompt keeps the bar's background under the text field — its
// prompt, cursor and placeholder each end in a reset.
func TestGoToBarKeepsItsBackground(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	m := newTestModel(t, project(t))
	m = press(t, m, ":")
	bar := m.renderPrompt()
	for _, word := range []string{"ath — Tab completes", "Enter confirm"} { // the cursor sits on the "p"
		i := strings.Index(bar, word)
		if i < 0 {
			t.Fatalf("no %q in %q", word, bar)
		}
		// Whatever was set since the last reset is in force for the word.
		before := bar[:i]
		active := before[strings.LastIndex(before, "\x1b[0m")+1:]
		if !strings.Contains(active, "48;") {
			t.Fatalf("%q drawn without the bar's background (%q)", word, active)
		}
	}
}

// Appearance picks the light or dark variant of every colour; auto leaves
// it to the terminal.
func TestAppearanceSetting(t *testing.T) {
	m := newTestModel(t, project(t))
	t.Cleanup(func() { lipgloss.SetHasDarkBackground(terminalIsDark()) })
	m = press(t, m, ",")
	m.settingsPopup.setTab(tabLayout)
	for i := 0; i < 20 && m.settingsPopup.currentRow().label != "Appearance"; i++ {
		m.settingsPopup, _ = m.settingsPopup.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if m.settingsPopup.currentRow().label != "Appearance" {
		t.Fatal("no Appearance row")
	}
	for _, want := range []struct {
		mode string
		dark bool
	}{{"light", false}, {"dark", true}} {
		next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight})
		m = settle(t, next.(Model), cmd)
		c := config.Get()
		if c.UI.Appearance != want.mode || lipgloss.HasDarkBackground() != want.dark || isDark(c) != want.dark {
			t.Fatalf("appearance %q, dark %v; want %s", c.UI.Appearance, lipgloss.HasDarkBackground(), want.mode)
		}
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight}) // back to auto
	m = settle(t, next.(Model), cmd)
	if c := config.Get(); c.UI.Appearance != "auto" || isDark(c) != terminalIsDark() {
		t.Fatalf("auto: %q", c.UI.Appearance)
	}
}

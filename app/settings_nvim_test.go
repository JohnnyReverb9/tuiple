package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/config"
)

// connectNvim makes the editor nvim with the nvim-ide config installed,
// with every file in temporary directories.
func connectNvim(t *testing.T) string {
	t.Helper()
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("NVIM_APPNAME", "")
	t.Setenv("TUIPLE_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("EDITOR", "nvim")
	settings := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("NVIM_IDE_SETTINGS", settings)
	dir := filepath.Join(xdg, "nvim", "lua", "config")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "ide.lua"), []byte("return {}"), 0o644)
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { config.Load() })
	return settings
}

func TestNeovimTabOnlyWhenConnected(t *testing.T) {
	t.Setenv("TUIPLE_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("EDITOR", "vim")
	config.Load()
	t.Cleanup(func() { config.Load() })
	p := NewSettingsPopup()
	if got := p.tabTitles(); len(got) != len(settingsTabTitles) {
		t.Fatalf("tabs with vim = %q", got)
	}

	connectNvim(t)
	if got := p.tabTitles(); got[len(got)-1] != "Neovim" {
		t.Fatalf("tabs with nvim = %q", got)
	}
}

func TestNeovimTabChangesSettingsFile(t *testing.T) {
	path := connectNvim(t)
	p := NewSettingsPopup()
	p.SetSize(110, 30)
	p.Start()
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	if p.tab != tabNeovim {
		t.Fatalf("tab = %d", p.tab)
	}
	if !strings.Contains(p.View(), "Color scheme") {
		t.Fatalf("view:\n%s", p.View())
	}

	// First row is the colour scheme: → steps it.
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRight})
	s, _ := config.LoadNvim()
	if s.Colorscheme != "terracotta" {
		t.Fatalf("colorscheme = %q, status %q", s.Colorscheme, p.status)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("settings file not written")
	}

	// Walk down to the Go language row and switch it off with Enter.
	for i := 0; i < 60 && p.currentRow().label != "Go"; i++ {
		p, _ = p.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if p.currentRow().label != "Go" {
		t.Fatal("Go row not reachable")
	}
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if s, _ := config.LoadNvim(); s.Languages["go"] {
		t.Fatal("Go still on")
	}
	// The row scrolled into view and shows the new value.
	if !strings.Contains(p.View(), "[ ] off") {
		t.Fatalf("view after toggle:\n%s", p.View())
	}
	// r restores the default.
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if s, _ := config.LoadNvim(); !s.Languages["go"] {
		t.Fatal("reset did not restore Go")
	}
}

func TestNeovimKeysRow(t *testing.T) {
	path := connectNvim(t)
	p := NewSettingsPopup()
	p.SetSize(110, 40)
	p.Start()
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	p = moveTo(t, p, "Keys")
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRight})
	if !strings.Contains(p.View(), "JetBrains") {
		t.Fatalf("view:\n%s", p.View())
	}
	// The name config/ide.lua knows it by.
	if raw, _ := os.ReadFile(path); !strings.Contains(string(raw), `"keys": "jetbrains"`) {
		t.Fatalf("settings file:\n%s", raw)
	}
}

// moveTo walks the cursor from the top down to the row labelled label.
func moveTo(t *testing.T, p SettingsPopup, label string) SettingsPopup {
	t.Helper()
	for i := 0; i < 80; i++ {
		p, _ = p.Update(tea.KeyMsg{Type: tea.KeyUp})
	}
	for i := 0; i < 80 && p.currentRow().label != label; i++ {
		p, _ = p.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if p.currentRow().label != label {
		t.Fatalf("row %q not reachable", label)
	}
	return p
}

// Format on save and style checks are three-way on the Neovim tab, and
// the Project tab — shown inside a repository — overrides them for that
// repository alone.
func TestNeovimStyleModesAndProjectTab(t *testing.T) {
	connectNvim(t)
	p := NewSettingsPopup()
	p.SetSize(120, 40)
	p.Start()
	if got := p.tabTitles(); got[len(got)-1] == "Project" {
		t.Fatal("Project tab outside a repository")
	}

	p.setTab(tabNeovim)
	p = moveTo(t, p, "Format on save")
	if !strings.Contains(p.View(), "project config") {
		t.Fatalf("default mode not shown:\n%s", p.View())
	}
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRight}) // config → always
	if s, _ := config.LoadNvim(); s.FormatMode() != "always" || !strings.Contains(p.status, "right away") {
		t.Fatalf("mode %q, status %q", s.FormatMode(), p.status)
	}
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRight}) // always → off
	if s, _ := config.LoadNvim(); s.FormatOnSave || s.FormatMode() != "off" {
		t.Fatalf("after off: %+v", s)
	}
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if s, _ := config.LoadNvim(); s.FormatMode() != "config" {
		t.Fatalf("reset: %q", s.FormatMode())
	}

	// The Project tab.
	root := "/work/luckycrm"
	p.SetProject(root)
	p.Start()
	titles := p.tabTitles()
	if titles[len(titles)-1] != "Project" {
		t.Fatalf("tabs = %q", titles)
	}
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("8")})
	if p.tab != tabProject || !strings.Contains(p.View(), "luckycrm") || !strings.Contains(p.View(), "default: project config") {
		t.Fatalf("project tab:\n%s", p.View())
	}
	p = moveTo(t, p, "Format on save")
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRight}) // default → off
	s, _ := config.LoadNvim()
	if got := s.Project(root).FormatOnSave; got != "off" {
		t.Fatalf("project format = %q", got)
	}
	if s.FormatMode() != "config" {
		t.Fatal("the project override changed the global setting")
	}
	p = moveTo(t, p, "Style checks")
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyLeft}) // default → always (wraps back)
	if s, _ := config.LoadNvim(); s.Project(root).StyleLinters != "always" {
		t.Fatalf("project lint = %q", s.Project(root).StyleLinters)
	}

	// Back to defaults: the project entry disappears from the file.
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	p = moveTo(t, p, "Format on save")
	p, _ = p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if s, _ := config.LoadNvim(); len(s.Projects) != 0 {
		t.Fatalf("projects left: %+v", s.Projects)
	}
}

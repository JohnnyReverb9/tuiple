package app

import (
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCalculate(t *testing.T) {
	for in, want := range map[string]string{
		"2+2":       "4",
		"2 * (3+4)": "14",
		"10/4":      "2.5",
		"2^10":      "1024",
		"-3 + 5":    "2",
		"1,5*2":     "3",
		"17 % 5":    "2",
	} {
		if got, ok := calculate(in); !ok || got != want {
			t.Errorf("calculate(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"report-2024", "42", "1/0", "2+", "abc", "(1+2"} {
		if got, ok := calculate(in); ok {
			t.Errorf("calculate(%q) = %q, want no result", in, got)
		}
	}
}

// Ctrl+K opens Spotlight with applications and actions; a sum shows its
// result once typing pauses.
func TestSpotlightOpensAndCalculates(t *testing.T) {
	m := newTestModel(t, project(t))
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	m = settle(t, next.(Model), cmd)
	if !m.picker.IsActive() || !strings.Contains(m.View(), "Spotlight") {
		t.Fatal("Ctrl+K did not open Spotlight")
	}
	if runtime.GOOS == "darwin" && !strings.Contains(m.View(), "application") {
		t.Fatal("no applications listed")
	}
	for _, r := range "6*7" {
		next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = settle(t, next.(Model), cmd)
	}
	if !strings.Contains(m.View(), "= 42") {
		t.Fatalf("no result in:\n%s", m.View())
	}
}

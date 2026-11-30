package display

import "testing"

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"[\x1b[0;32m  OK  \x1b[0m] Started nginx.\r": "[  OK  ] Started nginx.",
		"10%\r50%\r100% done":                        "100% done",
		"a\tb":                                       "a   b",
		"bell\x07 and \x1b]0;title\x07 osc":          "bell and  osc",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLineCutsByCells(t *testing.T) {
	if got := Line("Неочевидные_векторы_атак.pdf", 10); got != "Неочевидн…" {
		t.Errorf("cyrillic cut = %q", got)
	}
	if got := Line("日本語テキスト", 7); got != "日本語…" {
		t.Errorf("wide cut = %q", got)
	}
	if got := Line("short", 10); got != "short" {
		t.Errorf("short = %q", got)
	}
}

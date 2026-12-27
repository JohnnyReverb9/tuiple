package nvimide

import (
	"testing"
	"unicode/utf8"
)

func TestShortcuts(t *testing.T) {
	groups := Shortcuts()
	if len(groups) == 0 {
		t.Fatal("nvim/shortcuts.json does not parse")
	}
	for _, g := range groups {
		if g.Title == "" || len(g.Items) == 0 || (g.Side != "left" && g.Side != "right") {
			t.Errorf("group %+v", g)
		}
		for _, it := range g.Items {
			// The help screen's key column holds 18 cells.
			if it.Desc == "" || it.Keys == "" || utf8.RuneCountInString(it.Keys) > 18 {
				t.Errorf("%s: %q %q", g.Title, it.Keys, it.Desc)
			}
		}
	}
}

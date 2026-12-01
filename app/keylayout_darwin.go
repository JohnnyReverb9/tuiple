package app

import (
	"os/exec"
	"strings"
)

// currentLayoutCyrillic reads the input source macOS has selected — the
// value it updates on every switch (about 7 ms through cfprefsd).
func currentLayoutCyrillic() (cyrillic, known bool) {
	out, err := exec.Command("defaults", "read", "com.apple.HIToolbox", "AppleCurrentKeyboardLayoutInputSourceID").Output()
	id := strings.ToLower(strings.TrimSpace(string(out)))
	if err != nil || id == "" {
		return false, false
	}
	for _, name := range []string{"russian", "ukrainian", "byelorussian", "belarusian", "kazakh", "serbian", "bulgarian", "macedonian", "mongolian", "kyrgyz", "tajik", "tatar", "bashkir", "chuvash", "yakut"} {
		if strings.Contains(id, name) {
			return true, true
		}
	}
	return false, true
}

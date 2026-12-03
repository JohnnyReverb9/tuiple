package app

import (
	"sync"

	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/config"
)

// Appearance: light, dark, or auto — whatever the terminal's background
// is. Every colour in tuiple comes in a light and a dark variant; this
// picks which is drawn, and Neovim, iTerm2 and bookokrat follow along.

// AppearanceModes lists the choices in the settings' order.
var AppearanceModes = []string{"auto", "light", "dark"}

var (
	detectOnce   sync.Once
	terminalDark bool
)

// terminalIsDark is the terminal's own background, asked once — before
// any setting overrides what lipgloss believes.
func terminalIsDark() bool {
	detectOnce.Do(func() { terminalDark = lipgloss.HasDarkBackground() })
	return terminalDark
}

// isDark reports whether the appearance in effect is dark.
func isDark(c config.Config) bool {
	switch c.UI.Appearance {
	case "light":
		return false
	case "dark":
		return true
	}
	return terminalIsDark()
}

// applyAppearance makes the adaptive colours follow the setting.
func applyAppearance(c config.Config) {
	lipgloss.SetHasDarkBackground(isDark(c))
}

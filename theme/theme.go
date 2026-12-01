// Package theme provides the Tokyo Night inspired color palette
// and Lip Gloss styles for tuiple TUI file manager.
package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Color Palette (Tokyo Night) ────────────────────────────────────────

var (
	// Backgrounds (used sparingly to preserve terminal transparency where possible)
	BgColor      = lipgloss.AdaptiveColor{Light: "#ffffff", Dark: "#222436"}
	BgDarkColor  = lipgloss.AdaptiveColor{Light: "#f1f5f9", Dark: "#1e2030"}
	BgLightColor = lipgloss.AdaptiveColor{Light: "#e2e8f0", Dark: "#2f334d"}
	// BgSelected is the cursor of whichever panel has the keyboard;
	// BgHighlight is the same row once the focus has moved elsewhere —
	// still findable, no longer claiming attention.
	BgHighlight = lipgloss.AdaptiveColor{Light: "#eef2f7", Dark: "#2a2e48"}
	BgSelected  = lipgloss.AdaptiveColor{Light: "#dbeafe", Dark: "#2d3f76"}
	// TabBarBg is the band behind the tab strip: a step off the terminal
	// background, quieter than BgSelected on the active tab.
	TabBarBg = lipgloss.AdaptiveColor{Light: "#e9ecf1", Dark: "#1b1d2b"}

	// FgColor      = lipgloss.AdaptiveColor{Light: "#0f172a", Dark: "#c0caf5"}
	FgColor      = lipgloss.AdaptiveColor{Light: "#0f172a", Dark: "#c8d3f5"}
	FgDimColor   = lipgloss.AdaptiveColor{Light: "#64748b", Dark: "#828bb8"}
	FgMutedColor = lipgloss.AdaptiveColor{Light: "#94a3b8", Dark: "#636da6"}

	// Accents (deep, vivid colors for Light mode / bright neon for Dark mode)
	AccentBlue    = lipgloss.AdaptiveColor{Light: "#1d4ed8", Dark: "#82aaff"}
	AccentCyan    = lipgloss.AdaptiveColor{Light: "#0891b2", Dark: "#86e1fc"}
	AccentGreen   = lipgloss.AdaptiveColor{Light: "#15803d", Dark: "#c3e88d"}
	AccentRed     = lipgloss.AdaptiveColor{Light: "#b91c1c", Dark: "#ff757f"}
	AccentYellow  = lipgloss.AdaptiveColor{Light: "#b45309", Dark: "#ffc777"}
	AccentMagenta = lipgloss.AdaptiveColor{Light: "#7e22ce", Dark: "#c099ff"}
	AccentOrange  = lipgloss.AdaptiveColor{Light: "#c2410c", Dark: "#ff966c"}

	// BackdropColor is what the panels are drawn in while a popup floats
	// over them: present, but out of the way.
	BackdropColor = lipgloss.AdaptiveColor{Light: "#c5ccd8", Dark: "#474d75"}

	// Separators & borders
	SeparatorColor = lipgloss.AdaptiveColor{Light: "#cbd5e1", Dark: "#444a73"}
	BorderColor    = lipgloss.AdaptiveColor{Light: "#cbd5e1", Dark: "#444a73"}
	BorderActive   = lipgloss.AdaptiveColor{Light: "#1d4ed8", Dark: "#82aaff"}
)

// GitUntracked colours a file git does not know about yet — the reddish
// brown a JetBrains project tree uses for unversioned files.
var GitUntracked = lipgloss.AdaptiveColor{Light: "#b4532a", Dark: "#ff966c"}

// Styles, built from the palette by build — again whenever the accent
// changes.
var (
	Bold, Dim, Muted, Normal, SidebarSection, SidebarItem, SidebarSelected, SidebarActive, FileName, DirName, ExecName, SymlinkName, HiddenName, FileSize, FileDate, ListCursor, ListHeader, ListHeaderActive, StatusBar, StatusPath, StatusInfo, BreadcrumbNormal, BreadcrumbActive, BreadcrumbSep, PreviewTitle, PreviewName, PreviewContent, PreviewLineNum, PreviewInfo, ErrorMsg, HelpKey, HelpDesc, Separator lipgloss.Style
)

func build() {
	// ── Generic text styles ────────────────────────────────────────────────

	Bold = lipgloss.NewStyle().Bold(true)
	Dim = lipgloss.NewStyle().Foreground(FgDimColor)
	Muted = lipgloss.NewStyle().Foreground(FgMutedColor)
	Normal = lipgloss.NewStyle().Foreground(FgColor)

	// ── Sidebar ────────────────────────────────────────────────────────────

	SidebarSection = lipgloss.NewStyle().
		Foreground(FgMutedColor).
		Bold(true)

	SidebarItem = lipgloss.NewStyle().
		Foreground(FgColor)

	SidebarSelected = lipgloss.NewStyle().
		Foreground(AccentBlue).
		Bold(true)

	SidebarActive = lipgloss.NewStyle().
		Foreground(BgColor).
		Background(AccentBlue).
		Bold(true)

	// ── File list ──────────────────────────────────────────────────────────

	FileName = lipgloss.NewStyle().
		Foreground(FgColor)

	DirName = lipgloss.NewStyle().
		Foreground(AccentBlue).
		Bold(true)

	ExecName = lipgloss.NewStyle().
		Foreground(AccentGreen).
		Bold(true)

	SymlinkName = lipgloss.NewStyle().
		Foreground(AccentCyan)

	HiddenName = lipgloss.NewStyle().
		Foreground(FgDimColor)

	FileSize = lipgloss.NewStyle().
		Foreground(FgMutedColor)

	FileDate = lipgloss.NewStyle().
		Foreground(FgDimColor)

	ListCursor = lipgloss.NewStyle().
		Background(BgSelected).
		Foreground(FgColor).
		Bold(true)

	ListHeader = lipgloss.NewStyle().
		Foreground(FgDimColor).
		Bold(true)

	// ListHeaderActive marks the column the list is sorted by.
	ListHeaderActive = lipgloss.NewStyle().
		Foreground(FgColor).
		Bold(true)

	// ── Status bar ─────────────────────────────────────────────────────────

	StatusBar = lipgloss.NewStyle().
		Foreground(FgDimColor).
		Background(BgDarkColor)

	StatusPath = lipgloss.NewStyle().
		Foreground(AccentBlue).
		Bold(true)

	StatusInfo = lipgloss.NewStyle().
		Foreground(FgMutedColor)

	// ── Breadcrumb ─────────────────────────────────────────────────────────

	BreadcrumbNormal = lipgloss.NewStyle().
		Foreground(FgMutedColor)

	BreadcrumbActive = lipgloss.NewStyle().
		Foreground(AccentBlue).
		Bold(true)

	BreadcrumbSep = lipgloss.NewStyle().
		Foreground(FgDimColor)

	// ── Preview ────────────────────────────────────────────────────────────

	PreviewTitle = lipgloss.NewStyle().
		Foreground(AccentYellow).
		Bold(true)

	// PreviewName heads the preview panel: the file's name in the text
	// colour, so the one loud thing on screen stays the cursor.
	PreviewName = lipgloss.NewStyle().
		Foreground(FgColor).
		Bold(true)

	PreviewContent = lipgloss.NewStyle().
		Foreground(FgDimColor)

	PreviewLineNum = lipgloss.NewStyle().
		Foreground(FgDimColor)

	PreviewInfo = lipgloss.NewStyle().
		Foreground(FgMutedColor)

	ErrorMsg = lipgloss.NewStyle().
		Foreground(AccentRed)

	// ── Help ───────────────────────────────────────────────────────────────

	HelpKey = lipgloss.NewStyle().
		Foreground(AccentBlue).
		Bold(true)

	HelpDesc = lipgloss.NewStyle().
		Foreground(FgDimColor)

	// ── Separator ──────────────────────────────────────────────────────────

	Separator = lipgloss.NewStyle().
		Foreground(SeparatorColor)
}

// TagColors are Finder's tag colours by its colour number (0 = none),
// filesystem.TagOrange … TagGray.
var TagColors = []lipgloss.TerminalColor{
	lipgloss.NoColor{},
	lipgloss.AdaptiveColor{Light: "#f08c00", Dark: "#ff9f0a"}, // 1 orange
	lipgloss.AdaptiveColor{Light: "#e5383b", Dark: "#ff453a"}, // 2 red
	lipgloss.AdaptiveColor{Light: "#d4a000", Dark: "#ffd60a"}, // 3 yellow
	lipgloss.AdaptiveColor{Light: "#0a84ff", Dark: "#409cff"}, // 4 blue
	lipgloss.AdaptiveColor{Light: "#8e44ad", Dark: "#bf5af2"}, // 5 purple
	lipgloss.AdaptiveColor{Light: "#28a745", Dark: "#34c759"}, // 6 green
	lipgloss.AdaptiveColor{Light: "#8e8e93", Dark: "#a1a1a6"}, // 7 gray
}

// TagDots returns a renderer for a file's tag dots: " ●●" in the tags'
// colours, with bg (when not nil) applied to every cell. The result is
// empty for no tags.
func TagDots[C ~int](colors []C) func(bg func(lipgloss.Style) lipgloss.Style) string {
	return func(bg func(lipgloss.Style) lipgloss.Style) string {
		if len(colors) == 0 {
			return ""
		}
		style := func(s lipgloss.Style) lipgloss.Style {
			if bg != nil {
				return bg(s)
			}
			return s
		}
		out := style(lipgloss.NewStyle()).Render(" ")
		for i, c := range colors {
			if i == 3 {
				break // three dots say "tagged" well enough
			}
			col := TagColors[0]
			if int(c) > 0 && int(c) < len(TagColors) {
				col = TagColors[c]
			}
			out += style(lipgloss.NewStyle().Foreground(col)).Render("●")
		}
		return out
	}
}

// KeepBackground makes a background survive the styled pieces inside
// text: each piece ends with a full reset, which would otherwise clear
// the row's background from there to the end — the cursor bar broken
// after the first coloured word. The background is re-applied after
// every reset.
func KeepBackground(text string, bg lipgloss.TerminalColor) string {
	return KeepStyle(text, lipgloss.NewStyle().Background(bg))
}

// KeepStyle is KeepBackground for a whole style: colour, background and
// weight come back after each styled piece inside text ends.
func KeepStyle(text string, style lipgloss.Style) string {
	seq := style.Render("\x00")
	i := strings.IndexByte(seq, 0)
	if i <= 0 {
		return text // no colour output (tests, NO_COLOR)
	}
	return strings.ReplaceAll(text, "\x1b[0m", "\x1b[0m"+seq[:i])
}

// SelectedRow draws text as the cursor row, w cells wide, with the
// background unbroken under its styled pieces.
func SelectedRow(text string, w int) string {
	return lipgloss.NewStyle().Background(BgSelected).Bold(true).Width(w).MaxWidth(w).
		Render(KeepBackground(text, BgSelected))
}

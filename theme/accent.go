package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Accents, as in macOS's Appearance settings, plus Terracotta — the warm
// paper-and-clay palette of the Sublime Text scheme of the same name.
//
// An accent sets the colour of everything that says "here": folders and
// the current path, the cursor bar, popup frames, active tabs. Status
// colours (green for staged, red for errors) stay what they mean.
// Terracotta also warms the greys, so text and frames sit on its paper.

// Accent is one choice in the settings.
type Accent struct {
	Name string
	// Main is the accent itself; Frame the popup frames and title bands
	// (Blue keeps the cyan it always had there).
	Main, Frame lipgloss.AdaptiveColor
	// Selected is the cursor bar; Highlight the same row out of focus.
	Selected, Highlight lipgloss.AdaptiveColor
	// Band is the strip behind the tabs: a faint tint of the accent.
	Band lipgloss.AdaptiveColor
	// Warm greys, for Terracotta: text, dim and muted text, frames, the
	// status and footer bars, and the panels dimmed behind a popup.
	Fg, FgDim, FgMuted, Border, BgDark, Backdrop *lipgloss.AdaptiveColor
}

func ac(light, dark string) lipgloss.AdaptiveColor {
	return lipgloss.AdaptiveColor{Light: light, Dark: dark}
}

func acp(light, dark string) *lipgloss.AdaptiveColor { c := ac(light, dark); return &c }

// Accents lists the choices in display order; the first is the default.
var Accents = []Accent{
	{Name: "blue", Main: ac("#1d4ed8", "#82aaff"), Frame: ac("#0891b2", "#86e1fc"),
		Selected: ac("#dbeafe", "#2d3f76"), Highlight: ac("#eef2f7", "#2a2e48"), Band: ac("#e9ecf1", "#1b1d2b")},
	{Name: "purple", Main: ac("#7e22ce", "#c099ff"), Frame: ac("#7e22ce", "#c099ff"),
		Selected: ac("#f3e8ff", "#3f2d66"), Highlight: ac("#f7f2fb", "#2e2a45"), Band: ac("#efe9f5", "#211c2e")},
	{Name: "pink", Main: ac("#be185d", "#f9a8d4"), Frame: ac("#be185d", "#f9a8d4"),
		Selected: ac("#fce7f3", "#5b2a45"), Highlight: ac("#fbf1f6", "#3a2a35"), Band: ac("#f6e9ef", "#2a1c24")},
	{Name: "red", Main: ac("#b91c1c", "#ff8a8a"), Frame: ac("#b91c1c", "#ff8a8a"),
		Selected: ac("#fee2e2", "#5c2a2e"), Highlight: ac("#fbf1f1", "#3a2a2c"), Band: ac("#f5e9e9", "#2a1c1d")},
	{Name: "orange", Main: ac("#c2410c", "#ffa66c"), Frame: ac("#c2410c", "#ffa66c"),
		Selected: ac("#ffedd5", "#5a3520"), Highlight: ac("#fbf3ec", "#3a2e26"), Band: ac("#f5ede6", "#2a2119")},
	{Name: "yellow", Main: ac("#a16207", "#ffd27a"), Frame: ac("#a16207", "#ffd27a"),
		Selected: ac("#fef3c7", "#54451f"), Highlight: ac("#fbf7ea", "#38331f"), Band: ac("#f5f0e2", "#28241a")},
	{Name: "green", Main: ac("#15803d", "#86efac"), Frame: ac("#15803d", "#86efac"),
		Selected: ac("#dcfce7", "#24493a"), Highlight: ac("#f1f8f3", "#26352d"), Band: ac("#e7f1ea", "#1a261f")},
	{Name: "graphite", Main: ac("#4b5563", "#c0c4cc"), Frame: ac("#4b5563", "#c0c4cc"),
		Selected: ac("#e5e7eb", "#3a3d48"), Highlight: ac("#f3f4f6", "#2c2e36"), Band: ac("#eceef1", "#1f2024")},
	{Name: "terracotta", Main: ac("#A4532F", "#E08A62"), Frame: ac("#A4532F", "#E08A62"),
		Selected: ac("#E6D3C8", "#5A3426"), Highlight: ac("#ECE8E0", "#3A2C25"), Band: ac("#E9E4DB", "#2A221D"),
		Fg: acp("#1E1B17", "#E8E1D6"), FgDim: acp("#5C5248", "#B5AA9C"),
		FgMuted: acp("#8E8578", "#8E8578"), Border: acp("#C9C2B6", "#4A4038"),
		BgDark: acp("#EFECE6", "#24201C"), Backdrop: acp("#CFC6BA", "#4A4038")},
}

// AccentNames lists the accents' names, for the settings.
func AccentNames() []string {
	out := make([]string, len(Accents))
	for i, a := range Accents {
		out[i] = a.Name
	}
	return out
}

// The greys the accents start from (Terracotta replaces them).
var (
	baseFg       = FgColor
	baseFgDim    = FgDimColor
	baseFgMuted  = FgMutedColor
	baseBorder   = SeparatorColor
	baseBgDark   = BgDarkColor
	baseBackdrop = BackdropColor
)

var current = Accents[0].Name

// CurrentAccent is the accent in use.
func CurrentAccent() string { return current }

// SetAccent switches the palette to the named accent (the default for an
// unknown name) and rebuilds the styles.
func SetAccent(name string) {
	a := Accents[0]
	for _, x := range Accents {
		if strings.EqualFold(x.Name, name) {
			a = x
		}
	}
	current = a.Name
	AccentBlue, AccentCyan, BorderActive = a.Main, a.Frame, a.Main
	BgSelected, BgHighlight, TabBarBg = a.Selected, a.Highlight, a.Band
	pick := func(c *lipgloss.AdaptiveColor, base lipgloss.AdaptiveColor) lipgloss.AdaptiveColor {
		if c != nil {
			return *c
		}
		return base
	}
	FgColor = pick(a.Fg, baseFg)
	FgDimColor = pick(a.FgDim, baseFgDim)
	FgMutedColor = pick(a.FgMuted, baseFgMuted)
	SeparatorColor = pick(a.Border, baseBorder)
	BorderColor = SeparatorColor
	BgDarkColor = pick(a.BgDark, baseBgDark)
	BackdropColor = pick(a.Backdrop, baseBackdrop)
	build()
}

func init() { SetAccent(current) }

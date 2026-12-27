package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/icons"
	"github.com/JohnnyReverb9/tuiple/keys"
	nvimide "github.com/JohnnyReverb9/tuiple/nvim-ide"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// The help screen (?): every shortcut, on four tabs, and a search across
// all of them — / and type.

// helpTabCount is the number of tabs on the help screen.
const helpTabCount = 4

type helpItem struct{ key, desc string }

type helpCat struct {
	title string
	items []helpItem
}

// helpTab is one tab's two columns.
type helpTab struct {
	title       string
	icon        icons.UI
	left, right []helpCat
}

// helpTabs is everything the help screen lists.
func helpTabs() [helpTabCount]helpTab {
	// ── Tab 0: System — generated from the keymap ────────────────────
	//
	// Nothing here is written down twice: change a binding in package
	// keys (or override it in config.json) and this screen follows.
	fromKeymap := func(categories ...string) []helpCat {
		var out []helpCat
		for _, name := range categories {
			cat := helpCat{title: name}
			for _, b := range keys.InCategory(name) {
				cat.items = append(cat.items, helpItem{b.Display(), b.Desc})
			}
			if len(cat.items) > 0 {
				out = append(out, cat)
			}
		}
		return out
	}

	navLeft := fromKeymap("Navigation", "Tabs")
	navRight := fromKeymap("Search & Bookmarks", "System & Options", "Audio Player")
	filesLeft := fromKeymap("Selection & Clipboard", "Undo & History")
	filesRight := fromKeymap("File Operations")

	// ── Tab 1: Git ───────────────────────────────────────────────────
	//
	// The popups own their keys — inside them a letter means whatever
	// that popup is showing — so those stay written out here. Only the
	// bindings that reach git from the file list come from the keymap.
	gitLeft := fromKeymap("Git")
	gitLeft = append(gitLeft,
		helpCat{"Git panel  (Ctrl+G)", []helpItem{
			{"Tab / Shift+Tab", "Switch tab (Commit / Log / Stashes)"},
			{"1 / 2 / 3", "Jump to tab directly"},
			{"Esc", "Close panel"},
		}},
		helpCat{"Branches popup  (b)", []helpItem{
			{"Tab / 1 2 3", "Branches / Remotes / Tags"},
			{"Enter / l", "Checkout (smart if changes block)"},
			{"Enter / Space", "Fold / unfold a feature/ folder"},
			{"c", "Compare with current branch"},
			{"n / N", "New branch from HEAD / selected"},
			{"r / d / D", "Rename / Delete safe / Force-delete"},
			{"m / R", "Merge into current / Rebase onto"},
			{"t", "Track remote branch / untrack local"},
			{"P / p / U", "Push / Pull (fetches all first) / Pull with rebase"},
			{"F", "Fetch all remotes"},
			{"C / A", "Continue / Abort merge or rebase"},
			{"/  ·  Ctrl+R", "Filter  ·  Reload"},
			{"i", "git init (outside a repository)"},
		}},
	)

	gitRight := []helpCat{
		{"Commit tab", []helpItem{
			{"↑ ↓  /  k j", "Navigate changed files"},
			{"Space", "Toggle stage for file"},
			{"a / A", "Stage file / Stage all"},
			{"R", "Unstage file"},
			{"D", "Discard working-tree changes (y/n)"},
			{"I", "Add file to .gitignore"},
			{"H / L", "File history / Blame popup"},
			{"i", "Focus commit message (Esc to leave)"},
			{"s  ·  Ctrl+S", "Stash  ·  Commit"},
			{"Ctrl+A", "Amend the last commit (on / off)"},
		}},
		{"Log tab  (branch graph)", []helpItem{
			{"a", "All branches ↔ current branch only"},
			{"d", "Hide / show the details pane"},
			{"Enter", "Actions: checkout, merge, rebase…"},
			{"g / G", "Newest / oldest commit"},
			{"/", "Filter by subject / author / SHA"},
			{"r", "Reset HEAD here (soft/mixed/hard)"},
			{"c / v", "Cherry-pick / Revert"},
			{"b", "Create branch from commit"},
			{"Ctrl+R", "Reload log"},
		}},
		{"Branches popup: Remotes / Tags", []helpItem{
			{"a / e / r / d", "Add / Edit URL / Rename / Remove remote"},
			{"f / o / Enter", "Fetch / Open in browser / Its branches"},
			{"n / d / P", "New tag at HEAD / Delete / Push tag"},
		}},
		{"Stashes tab", []helpItem{
			{"a / p / D", "Apply / Pop / Drop"},
			{"r", "Reload"},
		}},
		{"Diff / detail scrolling", []helpItem{
			{"Ctrl+D / PgDn", "Half-page down"},
			{"Ctrl+U / PgUp", "Half-page up"},
			{"Home / End", "Top / Bottom"},
		}},
	}

	// ── Tab 3: Neovim — from the file the editor shows too ───────────
	var nvimLeft, nvimRight []helpCat
	mode := config.NvimDefaults().Keys
	if s, err := config.LoadNvim(); err == nil {
		mode = s.Keys
	}
	for _, g := range nvimide.Shortcuts() {
		cat := helpCat{title: g.Title}
		for _, it := range g.Items {
			if (g.Only == "" || g.Only == mode) && (it.Only == "" || it.Only == mode) {
				cat.items = append(cat.items, helpItem{it.Keys, it.Desc})
			}
		}
		switch {
		case len(cat.items) == 0:
		case g.Side == "right":
			nvimRight = append(nvimRight, cat)
		default:
			nvimLeft = append(nvimLeft, cat)
		}
	}

	return [helpTabCount]helpTab{
		{"Navigate", icons.Folder, navLeft, navRight},
		{"Files", icons.Files, filesLeft, filesRight},
		{"Git", icons.Branch, gitLeft, gitRight},
		{"Neovim", icons.Vim, nvimLeft, nvimRight},
	}
}

// helpMatches is every shortcut matching the query, all tabs together,
// grouped as "Tab › Category". Each word of the query must appear in the
// key, the description or the category's name, and at least one in the
// key or description — "tab" finds the tab shortcuts, not every line of
// the "Log tab" section. Case does not matter.
func helpMatches(query string) []helpCat {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil
	}
	var out []helpCat
	for _, tab := range helpTabs() {
		for _, cat := range append(append([]helpCat(nil), tab.left...), tab.right...) {
			found := helpCat{title: tab.title + " › " + cat.title}
			for _, it := range cat.items {
				own := strings.ToLower(it.key + " " + it.desc)
				hay := own + " " + strings.ToLower(cat.title)
				all, mine := true, false
				for _, w := range words {
					if !strings.Contains(hay, w) {
						all = false
						break
					}
					mine = mine || strings.Contains(own, w)
				}
				if all && mine {
					found.items = append(found.items, it)
				}
			}
			if len(found.items) > 0 {
				out = append(out, found)
			}
		}
	}
	return out
}

// helpTabLabel is a tab title as drawn, with its icon.
func helpTabLabel(t helpTab) string { return icons.Sym(t.icon) + t.title }

// helpTabAt finds the tab under column x of the tab row.
func helpTabAt(x int) (int, bool) {
	pos := 2 // the frame's border, then a space
	for i, t := range helpTabs() {
		w := lipgloss.Width(helpTabLabel(t)) + 2
		if x >= pos && x < pos+w {
			return i, true
		}
		pos += w + 1
	}
	return 0, false
}

// helpKey handles a key while the help screen is up.
func (m Model) helpKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "up", "down", "pgup", "pgdown", "ctrl+d", "home", "end":
		switch key {
		case "up":
			m.helpScroll--
		case "down":
			m.helpScroll++
		case "pgup":
			m.helpScroll -= 10
		case "pgdown", "ctrl+d":
			m.helpScroll += 10
		case "home":
			m.helpScroll = 0
		case "end":
			m.helpScroll = 1 << 20
		}
		m.helpScroll = max(0, min(m.helpScroll, m.helpMaxScroll()))
		return m, nil
	}
	m.helpScroll = 0 // anything else changes what is listed
	if m.helpTyping {
		switch key {
		case "esc":
			m.helpTyping, m.helpQuery = false, ""
		case "enter":
			m.helpTyping = false
		case "backspace":
			if r := []rune(m.helpQuery); len(r) > 0 {
				m.helpQuery = string(r[:len(r)-1])
			}
		case "ctrl+u":
			m.helpQuery = ""
		default:
			if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
				m.helpQuery += string(msg.Runes)
			}
		}
		return m, nil
	}
	switch key {
	case "/", "cmd+f":
		m.helpTyping = true
	case "esc":
		if m.helpQuery != "" {
			m.helpQuery = "" // first Esc drops the search, the next closes
		} else {
			m.showHelp = false
		}
	case "?", "q":
		m.showHelp, m.helpQuery = false, ""
	case "tab", "right", "l":
		m.helpQuery = ""
		m.helpTabIdx = (m.helpTabIdx + 1) % helpTabCount
	case "shift+tab", "left", "h":
		m.helpQuery = ""
		m.helpTabIdx = (m.helpTabIdx + helpTabCount - 1) % helpTabCount
	case "1", "2", "3", "4":
		m.helpQuery = ""
		m.helpTabIdx = int(key[0] - '1')
	}
	return m, nil
}

// helpBody is the page under the tabs: the current tab's shortcuts, or
// the search results, plus the notes under them.
func (m Model) helpBody() (body []string, leftCats, rightCats []helpCat, searching bool) {
	tabs := helpTabs()
	renderCol := func(cats []helpCat, keyW int) []string {
		var out []string
		for _, c := range cats {
			out = append(out, theme.ListHeader.Render("  "+c.title))
			for _, it := range c.items {
				key := theme.HelpKey.Width(keyW).Render("    " + it.key)
				desc := theme.HelpDesc.Render(it.desc)
				out = append(out, key+" "+desc)
			}
			out = append(out, "")
		}
		return out
	}

	searching = m.helpQuery != "" || m.helpTyping
	if searching {
		// Results fill the left column, then the right.
		found := helpMatches(m.helpQuery)
		total := 0
		for _, c := range found {
			total += len(c.items) + 2
		}
		n := 0
		for _, c := range found {
			if n < (total+1)/2 {
				leftCats = append(leftCats, c)
			} else {
				rightCats = append(rightCats, c)
			}
			n += len(c.items) + 2
		}
	} else {
		leftCats, rightCats = tabs[m.helpTabIdx].left, tabs[m.helpTabIdx].right
	}
	leftLines := renderCol(leftCats, 22)
	rightLines := renderCol(rightCats, 22)
	for len(leftLines) < len(rightLines) {
		leftLines = append(leftLines, "")
	}
	for len(rightLines) < len(leftLines) {
		rightLines = append(rightLines, "")
	}

	// The left column is as wide as its longest line, so a description
	// never wraps under the key column.
	leftColW := 58
	for _, l := range leftLines {
		leftColW = max(leftColW, lipgloss.Width(l)+3)
	}
	leftCol := lipgloss.NewStyle().Width(leftColW).Render(strings.Join(leftLines, "\n"))
	rightCol := strings.Join(rightLines, "\n")
	cols := lipgloss.JoinHorizontal(lipgloss.Top, leftCol, rightCol)

	body = append([]string{""}, strings.Split(cols, "\n")...)
	if searching && len(leftCats) == 0 {
		body = []string{"", theme.Muted.Render("  Nothing matches — try fewer or other words.")}
	}
	if !searching && m.helpTabIdx < 2 {
		// The ⌘ keys only exist where the terminal passes them through.
		body = append(body,
			theme.Muted.Render("  ⌘ shortcuts reach tuiple through the \"nvim IDE\" iTerm2 profile (nvim-ide/install.sh);"+
				" the plain keys work everywhere."),
			theme.Muted.Render("  Every action is also in the palette — Ctrl+P — and can be rebound in the settings file."))
	}
	if !searching && m.helpTabIdx == 3 {
		body = append(body, theme.Muted.Render("  These work inside Neovim, where ⇧F1 shows the same list. F-keys need Fn on a Mac keyboard."))
	}
	return body, leftCats, rightCats, searching
}

// helpPageHeight is how many body lines the window shows.
func (m Model) helpPageHeight() int { return max(8, m.height-2) - 3 }

// helpMaxScroll is the furthest the page can scroll.
func (m Model) helpMaxScroll() int {
	body, _, _, _ := m.helpBody()
	return max(0, len(body)-m.helpPageHeight())
}

func (m Model) renderHelp() string {
	tabs := helpTabs()
	body, leftCats, rightCats, searching := m.helpBody()

	// Drawn like the other windows (System, Settings): a frame and a
	// title band in the accent colour, tabs with icons, a footer of hints.
	w := max(40, m.width-2)
	title := lipgloss.NewStyle().Background(theme.AccentCyan).Foreground(theme.BgColor).Bold(true).
		Width(w).Render("  " + icons.Sym(icons.Action) + "Keyboard shortcuts")
	var tabParts []string
	for i, t := range tabs {
		label := " " + helpTabLabel(t) + " "
		if i == m.helpTabIdx && !searching {
			tabParts = append(tabParts, lipgloss.NewStyle().Foreground(theme.AccentCyan).Bold(true).Underline(true).Render(label))
		} else {
			tabParts = append(tabParts, theme.Dim.Render(label))
		}
	}
	tabLine := lipgloss.NewStyle().Width(w).Render(" " + strings.Join(tabParts, theme.Dim.Render("·")))

	bodyH := m.helpPageHeight()
	if len(body) > bodyH {
		// Longer than the window: ↑ ↓ PgUp PgDn scroll it.
		top := min(m.helpScroll, len(body)-bodyH)
		body = body[top : top+bodyH]
	}
	for len(body) < bodyH {
		body = append(body, "")
	}
	for i, l := range body {
		body[i] = lipgloss.NewStyle().Width(w).MaxWidth(w).Render(l)
	}
	footerStyle := lipgloss.NewStyle().Foreground(theme.FgDimColor).Background(theme.BgDarkColor).Width(w).MaxWidth(w)
	footer := footerStyle.Render(" / search  ·  Tab / Shift+Tab switch  ·  1 – 4 jump  ·  ↑ ↓ scroll  ·  ? or Esc close")
	if searching {
		n := 0
		for _, c := range append(leftCats, rightCats...) {
			n += len(c.items)
		}
		cursor := ""
		hint := "Esc clear  ·  / edit"
		if m.helpTyping {
			cursor = "▏"
			hint = "Enter keep  ·  Esc clear"
		}
		query := lipgloss.NewStyle().Foreground(theme.FgColor).Background(theme.BgDarkColor).Bold(true).Render(m.helpQuery + cursor)
		footer = footerStyle.Render(theme.KeepStyle(" Search: "+query+"   ", footerStyle) +
			theme.KeepStyle(fmt.Sprintf("%d found  ·  %s", n, hint), footerStyle))
	}

	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.AccentCyan).
		Render(lipgloss.JoinVertical(lipgloss.Left, title, tabLine, strings.Join(body, "\n"), footer))
}

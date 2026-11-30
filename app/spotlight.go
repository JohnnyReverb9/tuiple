package app

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/components/picker"
	"github.com/JohnnyReverb9/tuiple/filesystem"
	"github.com/JohnnyReverb9/tuiple/icons"
	"github.com/JohnnyReverb9/tuiple/keys"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Spotlight (Ctrl+K): one box for the whole Mac. Applications and
// tuiple's own actions are listed at once and narrowed as you type;
// files and folders anywhere in your home come from the Spotlight index
// (mdfind) once typing pauses — the index answers in milliseconds,
// nothing is read from disk; an arithmetic expression is worked out.

const pickSpotlight = "spotlight"

// spotlightLimit caps the files mdfind may return for one query.
const spotlightLimit = 40

func (m *Model) openSpotlight() tea.Cmd {
	var items []picker.Item
	for _, app := range listApps() {
		items = append(items, picker.Item{
			ID:     "app:" + app,
			Title:  strings.TrimSuffix(filepath.Base(app), ".app"),
			Detail: "application",
			Icon:   symOr(icons.App, "◆"), IconColor: theme.AccentMagenta,
		})
	}
	for _, b := range keys.All() {
		if notInPalette[b.Action] {
			continue
		}
		items = append(items, picker.Item{
			ID:     "act:" + string(b.Action),
			Title:  b.Desc,
			Detail: "tuiple · " + b.Category,
			Hint:   b.Short(),
			Icon:   symOr(icons.Action, "›"), IconColor: theme.AccentBlue,
		})
	}
	return m.picker.Open(picker.Options{
		Kind:        pickSpotlight,
		Title:       "Spotlight",
		Placeholder: "apps, files anywhere, actions, 2+2…",
		Footer:      "Enter open  ·  Tab folder in a new tab  ·  Esc close",
		Items:       items,
		Search:      spotlightSearch,
	})
}

// spotlightSearch is the slow half: a calculation and the index.
func spotlightSearch(query string) []picker.Item {
	var out []picker.Item
	if v, ok := calculate(query); ok {
		// A sum is not a file name: answer it and skip the index.
		return []picker.Item{{
			ID: "calc:" + v, Title: "= " + v, Detail: "Enter copies it",
			Icon: "=", IconColor: theme.AccentGreen,
		}}
	}
	if len([]rune(query)) < 2 {
		return out
	}
	for _, path := range mdfind(query) {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		icon := icons.GetIcon(filepath.Base(path), strings.ToLower(filepath.Ext(path)), info.IsDir(), false, false)
		out = append(out, picker.Item{
			ID:     "path:" + path,
			Title:  filepath.Base(path),
			Detail: filesystem.ShortenPath(filepath.Dir(path)),
			Icon:   icon.Symbol, IconColor: icon.Color,
		})
	}
	return out
}

// mdfind asks the Spotlight index for names containing query under the
// home folder. It gives up after two seconds and after spotlightLimit
// results; where there is no mdfind it finds nothing.
func mdfind(query string) []string {
	if _, err := exec.LookPath("mdfind"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "mdfind", "-onlyin", filesystem.HomeDir(), "-name", query)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	var paths []string
	sc := bufio.NewScanner(out)
	for sc.Scan() && len(paths) < spotlightLimit {
		p := sc.Text()
		// Skip the insides of bundles and libraries: nobody looks for
		// a file in there by name.
		if strings.Contains(p, "/Library/") || strings.Contains(p, ".app/") {
			continue
		}
		paths = append(paths, p)
	}
	cancel()
	_ = cmd.Wait()
	return paths
}

// listApps finds application bundles where macOS keeps them.
func listApps() []string {
	var apps []string
	for _, dir := range []string{"/Applications", "/System/Applications",
		"/System/Applications/Utilities", filepath.Join(filesystem.HomeDir(), "Applications")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".app") {
				apps = append(apps, filepath.Join(dir, e.Name()))
			}
		}
	}
	return apps
}

// spotlightPicked acts on a Spotlight row.
func (m Model) spotlightPicked(msg picker.ChosenMsg) (tea.Model, tea.Cmd) {
	kind, value, _ := strings.Cut(msg.ID, ":")
	switch kind {
	case "app":
		if err := exec.Command("open", value).Start(); err != nil {
			m.statusMsg = "open: " + err.Error()
		} else {
			m.statusMsg = "Opened " + strings.TrimSuffix(filepath.Base(value), ".app")
		}
		return m, nil
	case "act":
		return m.runAction(keys.Action(value), "")
	case "calc":
		return m.copyPaths([]string{value})
	case "path":
		return m.picked(picker.ChosenMsg{Kind: pickRecent, ID: value, Alt: msg.Alt})
	}
	return m, nil
}

// ── A small calculator ─────────────────────────────────────────────────

// calculate evaluates + - * / % ^ and parentheses over decimal numbers.
// ok is false for anything that is not plainly arithmetic, so a file
// name with a dash in it is not mistaken for a sum.
func calculate(s string) (string, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	hasOp, hasDigit := false, false
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			hasDigit = true
		case strings.ContainsRune("+-*/%^()", r):
			hasOp = hasOp || r != '(' && r != ')'
		case r == '.' || r == ' ':
		default:
			return "", false
		}
	}
	if !hasOp || !hasDigit {
		return "", false
	}
	p := &calc{s: strings.ReplaceAll(s, " ", "")}
	v, ok := p.expr()
	if !ok || p.i != len(p.s) {
		return "", false
	}
	return strconv.FormatFloat(v, 'g', 12, 64), true
}

type calc struct {
	s string
	i int
}

func (c *calc) peek() byte {
	if c.i < len(c.s) {
		return c.s[c.i]
	}
	return 0
}

func (c *calc) expr() (float64, bool) {
	v, ok := c.term()
	for ok && (c.peek() == '+' || c.peek() == '-') {
		op := c.s[c.i]
		c.i++
		var r float64
		if r, ok = c.term(); ok {
			if op == '+' {
				v += r
			} else {
				v -= r
			}
		}
	}
	return v, ok
}

func (c *calc) term() (float64, bool) {
	v, ok := c.power()
	for ok && (c.peek() == '*' || c.peek() == '/' || c.peek() == '%') {
		op := c.s[c.i]
		c.i++
		var r float64
		if r, ok = c.power(); ok {
			switch op {
			case '*':
				v *= r
			case '/':
				if r == 0 {
					return 0, false
				}
				v /= r
			case '%':
				if r == 0 {
					return 0, false
				}
				v = float64(int64(v) % int64(r))
			}
		}
	}
	return v, ok
}

func (c *calc) power() (float64, bool) {
	v, ok := c.unary()
	if ok && c.peek() == '^' {
		c.i++
		e, ok2 := c.power()
		if !ok2 {
			return 0, false
		}
		r := 1.0
		for n := int(e); n > 0; n-- {
			r *= v
		}
		return r, true
	}
	return v, ok
}

func (c *calc) unary() (float64, bool) {
	if c.peek() == '-' {
		c.i++
		v, ok := c.unary()
		return -v, ok
	}
	if c.peek() == '(' {
		c.i++
		v, ok := c.expr()
		if !ok || c.peek() != ')' {
			return 0, false
		}
		c.i++
		return v, true
	}
	start := c.i
	for c.i < len(c.s) && (c.s[c.i] >= '0' && c.s[c.i] <= '9' || c.s[c.i] == '.') {
		c.i++
	}
	if start == c.i {
		return 0, false
	}
	v, err := strconv.ParseFloat(c.s[start:c.i], 64)
	return v, err == nil
}

// symOr is the Nerd Font icon u, or fallback with the simple icon set.
func symOr(u icons.UI, fallback string) string {
	if s := strings.TrimSpace(icons.Sym(u)); s != "" {
		return s
	}
	return fallback
}

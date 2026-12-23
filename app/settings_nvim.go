package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// nvimRows is the Neovim tab: the settings of the nvim-ide config, stored
// in their own file (config.NvimSettingsPath) that Neovim reads at start.
// The rows mirror the ones backed by config.json, but save through
// apply / resetTo instead of step / reset.
func (h SettingsPopup) nvimRows() []settingRow {
	nv := h.nv
	def := config.NvimDefaults()
	save := config.UpdateNvim

	toggle := func(label, desc string, get func(*config.NvimSettings) *bool) settingRow {
		return settingRow{
			kind:    settingToggle,
			label:   label,
			desc:    desc,
			value:   func(config.Config) string { return onOff(*get(&nv)) },
			apply:   func(int) error { return save(func(s *config.NvimSettings) { *get(s) = !*get(s) }) },
			resetTo: func() error { return save(func(s *config.NvimSettings) { *get(s) = *get(&def) }) },
		}
	}
	choice := func(label, desc string, opts []string, get func(*config.NvimSettings) *string) settingRow {
		return settingRow{
			kind:    settingChoice,
			label:   label,
			desc:    desc,
			value:   func(config.Config) string { return strings.ReplaceAll(*get(&nv), "_", " ") },
			apply:   func(dir int) error { return save(func(s *config.NvimSettings) { *get(s) = cycle(*get(s), opts, dir) }) },
			resetTo: func() error { return save(func(s *config.NvimSettings) { *get(s) = *get(&def) }) },
		}
	}
	number := func(label, desc string, opts []int, show func(int) string, get func(*config.NvimSettings) *int) settingRow {
		strs := make([]string, len(opts))
		for i, o := range opts {
			strs[i] = strconv.Itoa(o)
		}
		return settingRow{
			kind:  settingChoice,
			label: label,
			desc:  desc,
			value: func(config.Config) string { return show(*get(&nv)) },
			apply: func(dir int) error {
				return save(func(s *config.NvimSettings) {
					*get(s), _ = strconv.Atoi(cycle(strconv.Itoa(*get(s)), strs, dir))
				})
			},
			resetTo: func() error { return save(func(s *config.NvimSettings) { *get(s) = *get(&def) }) },
		}
	}
	section := func(title string) []settingRow {
		return []settingRow{{kind: settingInfo}, {kind: settingInfo, label: title}}
	}

	cursor := choice("Cursor in insert mode", "a block everywhere, or a thin bar while typing",
		config.NvimCursors, func(s *config.NvimSettings) *string { return &s.InsertCursor })
	inline := choice("Whole-line suggestions", "", config.NvimInlineAIs,
		func(s *config.NvimSettings) *string { return &s.InlineAI })
	inline.dyn = func(config.Config) string {
		if nv.InlineAI == "local" {
			return "grey, Tab takes the line; a model on this Mac: brew install llama.cpp, 1.6 GB download on first start"
		}
		return "grey suggestions for the rest of the line, like PhpStorm's; local: made on this Mac, no code leaves it"
	}
	keyboard := choice("Keys", "", config.NvimKeys, func(s *config.NvimSettings) *string { return &s.Keys })
	keyboard.value = func(config.Config) string {
		if nv.Keys == "jetbrains" {
			return "JetBrains"
		}
		return "Vim"
	}
	keyboard.dyn = func(config.Config) string {
		if nv.Keys == "jetbrains" {
			return "no modes: just type; Shift+arrows select, Cmd+C / X / V / G / W work as in the IDE (:VimKeys for Vim)"
		}
		return "Vim's modes, with the IDE shortcuts on top"
	}
	if nv.Keys == "jetbrains" {
		cursor.muted = true
		cursor.desc = "always a bar with JetBrains keys"
	}

	rows := []settingRow{{kind: settingInfo, label: "Look"}}
	rows = append(rows,
		choice("Color scheme", "accent follows tuiple's accent colour (Layout tab); terracotta, tokyonight, catppuccin, habamax",
			config.NvimColorschemes, func(s *config.NvimSettings) *string { return &s.Colorscheme }),
		choice("Line numbers", "absolute like the IDE gutter, relative for vim jumps (5j), or none",
			config.NvimLineNumbers, func(s *config.NvimSettings) *string { return &s.LineNumbers }),
		cursor,
		toggle("Highlight current line", "a band behind the line the cursor is on",
			func(s *config.NvimSettings) *bool { return &s.Cursorline }),
		number("Right margin line", "a vertical guide at this column",
			config.NvimMargins, func(v int) string {
				if v == 0 {
					return "off"
				}
				return fmt.Sprintf("at %d", v)
			}, func(s *config.NvimSettings) *int { return &s.Margin }),
	)

	rows = append(rows, section("Editing")...)
	rows = append(rows,
		keyboard,
		number("Tab width", "columns per indent level; formatters still follow each language's style",
			config.NvimTabWidths, strconv.Itoa, func(s *config.NvimSettings) *int { return &s.TabWidth }),
		settingRow{
			kind:  settingChoice,
			label: "Indent with",
			desc:  "real tab characters, or spaces",
			value: func(config.Config) string {
				if nv.ExpandTab {
					return "spaces"
				}
				return "tabs"
			},
			apply:   func(int) error { return save(func(s *config.NvimSettings) { s.ExpandTab = !s.ExpandTab }) },
			resetTo: func() error { return save(func(s *config.NvimSettings) { s.ExpandTab = def.ExpandTab }) },
		},
		toggle("Wrap long lines", "soft-wrap lines wider than the window",
			func(s *config.NvimSettings) *bool { return &s.Wrap }),
		toggle("Autosave", "write files when switching buffers, like the IDE",
			func(s *config.NvimSettings) *bool { return &s.Autosave }),
		toggle("macOS clipboard", "y and p use the system clipboard",
			func(s *config.NvimSettings) *bool { return &s.Clipboard }),
		styleRow("Format on save", formatModeDesc, nv.FormatMode(),
			func(dir int) error {
				return save(func(s *config.NvimSettings) { s.SetFormatMode(cycle(s.FormatMode(), config.NvimStyleModes, dir)) })
			},
			func() error { return save(func(s *config.NvimSettings) { s.SetFormatMode(def.FormatMode()) }) }),
		styleRow("Style checks", lintModeDesc, nv.StyleLinters,
			func(dir int) error {
				return save(func(s *config.NvimSettings) { s.StyleLinters = cycle(s.StyleLinters, config.NvimStyleModes, dir) })
			},
			func() error { return save(func(s *config.NvimSettings) { s.StyleLinters = def.StyleLinters }) }),
	)

	rows = append(rows, section("Completion")...)
	enter := choice("Enter accepts", "", config.NvimEnterAccepts,
		func(s *config.NvimSettings) *string { return &s.EnterAccepts })
	enter.dyn = func(config.Config) string {
		switch nv.EnterAccepts {
		case "always":
			return "Enter takes the highlighted suggestion, like PhpStorm (Tab always does)"
		case "never":
			return "Enter is always a new line; Tab accepts"
		}
		return "Enter accepts only after you picked a suggestion with the arrows; Tab always does"
	}
	rows = append(rows,
		enter,
		toggle("Inline preview", "the suggestion shown in grey right in the text",
			func(s *config.NvimSettings) *bool { return &s.GhostText }),
		toggle("Documentation popup", "docs next to the suggestion list",
			func(s *config.NvimSettings) *bool { return &s.AutoDocs }),
		toggle("Parameter hints", "the signature while typing a call's arguments",
			func(s *config.NvimSettings) *bool { return &s.SignatureHelp }),
		inline,
	)

	rows = append(rows, section("Languages  (servers install on the next start)")...)
	language := func(l config.NvimLanguage) settingRow {
		key := l.Key
		return settingRow{
			kind:  settingToggle,
			label: l.Label,
			desc:  "language server, formatter, linter and debugger for " + l.Label,
			value: func(config.Config) string { return onOff(nv.Languages[key]) },
			apply: func(int) error {
				return save(func(s *config.NvimSettings) { s.Languages[key] = !s.Languages[key] })
			},
			resetTo: func() error {
				return save(func(s *config.NvimSettings) { s.Languages[key] = def.Languages[key] })
			},
		}
	}
	for _, l := range config.NvimLanguages {
		if !l.More {
			rows = append(rows, language(l))
		}
	}
	php := choice("PHP server", "intelephense is closest to PhpStorm's analysis; phpactor is fully open source",
		config.NvimPHPLSPs, func(s *config.NvimSettings) *string { return &s.PHPLSP })
	php.muted = !nv.Languages["php"]
	py := choice("Python server", "basedpyright (stricter, more features) or pyright",
		config.NvimPythonLSPs, func(s *config.NvimSettings) *string { return &s.PythonLSP })
	py.muted = !nv.Languages["python"]
	rows = append(rows, php, py)

	rows = append(rows, section("More languages  (Neovim offers each when you open such a file)")...)
	for _, l := range config.NvimLanguages {
		if l.More {
			rows = append(rows, language(l))
		}
	}

	rows = append(rows,
		settingRow{kind: settingInfo},
		settingRow{kind: settingInfo, label: "Saved to " + config.NvimSettingsPath()},
		settingRow{kind: settingInfo, label: "Neovim reads it on start: restart it, or run :restart inside."},
	)
	return rows
}

// styleModeLabel names a style mode on screen.
func styleModeLabel(mode string) string {
	switch mode {
	case "off":
		return "off"
	case "always":
		return "always"
	case "":
		return "default"
	}
	return "project config"
}

func formatModeDesc(mode string) string {
	switch mode {
	case "off":
		return "never format on save; Cmd+Alt+L still reformats"
	case "always":
		return "format every file on save, with the language's formatter and its defaults"
	}
	return "format on save only where the project has a formatter config (.php-cs-fixer.php, .prettierrc, [tool.ruff], .clang-format…); Go always"
}

func lintModeDesc(mode string) string {
	switch mode {
	case "off":
		return "no phpcs / sqlfluff, even with a ruleset"
	case "always":
		return "phpcs and sqlfluff everywhere — PEAR and ANSI SQL rules where the project has none"
	}
	return "phpcs and sqlfluff only where the project has a phpcs.xml / .sqlfluff"
}

// styleRow is a row stepping through the style modes, described by what
// the current one does.
func styleRow(label string, describe func(string) string, mode string, apply func(int) error, resetTo func() error) settingRow {
	return settingRow{
		kind:    settingChoice,
		label:   label,
		value:   func(config.Config) string { return styleModeLabel(mode) },
		dyn:     func(config.Config) string { return describe(mode) },
		apply:   apply,
		resetTo: resetTo,
	}
}

// projectRows is the Project tab: Neovim settings that override the
// global ones for the repository tuiple is in.
func (h SettingsPopup) projectRows() []settingRow {
	root := h.project
	nv := h.nv
	p := nv.Project(root)
	save := func(fn func(*config.NvimProject)) error {
		return config.UpdateNvim(func(s *config.NvimSettings) {
			cur := s.Project(root)
			fn(&cur)
			s.SetProject(root, cur)
		})
	}
	// "" (follow the global setting) comes first, then the modes.
	modes := append([]string{""}, config.NvimStyleModes...)
	override := func(label string, describe func(string) string, global string, get func(*config.NvimProject) *string) settingRow {
		cur := *get(&p)
		row := styleRow(label, describe, cur,
			func(dir int) error { return save(func(q *config.NvimProject) { *get(q) = cycle(*get(q), modes, dir) }) },
			func() error { return save(func(q *config.NvimProject) { *get(q) = "" }) })
		row.value = func(config.Config) string {
			if cur == "" {
				return "default: " + styleModeLabel(global)
			}
			return styleModeLabel(cur)
		}
		row.dyn = func(config.Config) string {
			if cur == "" {
				return "as on the Neovim tab — " + describe(global)
			}
			return describe(cur)
		}
		return row
	}
	return []settingRow{
		{kind: settingInfo, label: "Neovim in " + filepath.Base(root)},
		{kind: settingInfo, label: filesystem.ShortenPath(root)},
		{kind: settingInfo},
		override("Format on save", formatModeDesc, nv.FormatMode(), func(q *config.NvimProject) *string { return &q.FormatOnSave }),
		override("Style checks", lintModeDesc, nv.StyleLinters, func(q *config.NvimProject) *string { return &q.StyleLinters }),
		{kind: settingInfo},
		{kind: settingInfo, label: "Overrides the Neovim tab for files in this repository only."},
		{kind: settingInfo, label: "Neovim applies it right away — no restart needed."},
	}
}

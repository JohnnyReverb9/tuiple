package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// NvimSettings mirrors the settings file of the nvim-ide config shipped in
// this repository (nvim-ide/nvim/lua/config/ide.lua reads the same file).
// The settings screen shows them on its Neovim tab when the editor is
// that config; Neovim picks changes up on its next start.
type NvimSettings struct {
	// Look
	Colorscheme  string `json:"colorscheme"`
	LineNumbers  string `json:"line_numbers"`  // absolute | relative | off
	InsertCursor string `json:"insert_cursor"` // block | bar
	Cursorline   bool   `json:"cursorline"`
	Margin       int    `json:"margin"` // right-margin column, 0 = none

	// Editing
	Keys         string `json:"keys"` // vim | jetbrains
	TabWidth     int    `json:"tab_width"`
	ExpandTab    bool   `json:"expand_tab"`
	Wrap         bool   `json:"wrap"`
	Autosave     bool   `json:"autosave"`
	Clipboard    bool   `json:"clipboard"`
	FormatOnSave bool   `json:"format_on_save"`
	// FormatAlways formats on save even where the project declares no
	// formatter (nvim-ide/nvim/lua/config/style.lua has the list of
	// files that count); off, only projects that declare one are.
	FormatAlways bool `json:"format_always"`
	// StyleLinters is when style linters (phpcs, sqlfluff) run: "config"
	// where the project has their ruleset, "always", or "off".
	StyleLinters string `json:"style_linters"`

	// Completion
	EnterAccepts  string `json:"enter_accepts"` // after_arrows | always | never
	GhostText     bool   `json:"ghost_text"`
	AutoDocs      bool   `json:"auto_docs"`
	SignatureHelp bool   `json:"signature_help"`
	// InlineAI is where grey whole-line suggestions come from: "off", or
	// "local" for a model running on this machine (InlineModel).
	InlineAI    string `json:"inline_ai"`
	InlineModel string `json:"inline_model,omitempty"`

	// Languages
	Languages map[string]bool `json:"languages"`
	PHPLSP    string          `json:"php_lsp"`    // intelephense | phpactor
	PythonLSP string          `json:"python_lsp"` // basedpyright | pyright
	// FileTypes says what files with an extension are: {"inc": "php"}.
	FileTypes map[string]string `json:"file_types,omitempty"`

	// Projects overrides some settings per project, keyed by the
	// repository's top-level directory.
	Projects map[string]NvimProject `json:"projects,omitempty"`
}

// NvimProject is one project's overrides; an empty field follows the
// global setting.
type NvimProject struct {
	FormatOnSave string `json:"format_on_save,omitempty"` // off | config | always
	StyleLinters string `json:"style_linters,omitempty"`  // off | config | always
}

// Style modes, in stepping order: never, where the project declares the
// tool's config, everywhere.
var NvimStyleModes = []string{"off", "config", "always"}

// FormatMode is the global format-on-save setting as a style mode.
func (s NvimSettings) FormatMode() string {
	switch {
	case !s.FormatOnSave:
		return "off"
	case s.FormatAlways:
		return "always"
	}
	return "config"
}

// SetFormatMode stores a style mode as the global format-on-save setting.
func (s *NvimSettings) SetFormatMode(mode string) {
	s.FormatOnSave, s.FormatAlways = mode != "off", mode == "always"
}

// Project returns the overrides of the project at root.
func (s NvimSettings) Project(root string) NvimProject { return s.Projects[root] }

// SetProject stores the overrides of the project at root, dropping the
// entry once nothing is overridden.
func (s *NvimSettings) SetProject(root string, p NvimProject) {
	if p == (NvimProject{}) {
		delete(s.Projects, root)
		return
	}
	if s.Projects == nil {
		s.Projects = map[string]NvimProject{}
	}
	s.Projects[root] = p
}

// NvimLanguage is one language switch on the Neovim tab. The ones marked
// More are off until asked for: Neovim offers each when such a file is
// opened for the first time.
type NvimLanguage struct {
	Key, Label string
	More       bool
}

// NvimLanguages lists the language switches in display order. The keys
// match `languages` in ide.lua.
var NvimLanguages = []NvimLanguage{
	{"go", "Go", false},
	{"python", "Python", false},
	{"php", "PHP", false},
	{"typescript", "JavaScript / TypeScript", false},
	{"web", "HTML / CSS / Emmet", false},
	{"tailwind", "Tailwind CSS", false},
	{"c", "C / C++ / CMake", false},
	{"shell", "Shell", false},
	{"sql", "SQL", false},
	{"docker", "Docker", false},
	{"json", "JSON", false},
	{"yaml", "YAML", false},
	{"toml", "TOML", false},
	{"markdown", "Markdown", false},
	{"git", "Git files", false},
	{"rust", "Rust", true},
	{"java", "Java", true},
	{"kotlin", "Kotlin", true},
	{"dotnet", "C# / F#", true},
	{"ruby", "Ruby", true},
	{"dart", "Dart / Flutter", true},
	{"swift", "Swift", true},
	{"vue", "Vue", true},
	{"svelte", "Svelte", true},
	{"twig", "Twig", true},
	{"xml", "XML", true},
	{"graphql", "GraphQL", true},
	{"prisma", "Prisma", true},
	{"zig", "Zig", true},
	{"terraform", "Terraform", true},
	{"elixir", "Elixir", true},
	{"scala", "Scala", true},
	{"haskell", "Haskell", true},
	{"r", "R", true},
}

// Choice lists for the Neovim tab, in stepping order.
var (
	NvimColorschemes = []string{
		"accent", "terracotta",
		"tokyonight-day", "tokyonight-storm", "tokyonight-moon", "tokyonight-night",
		"catppuccin-latte", "catppuccin-frappe", "catppuccin-macchiato", "catppuccin-mocha",
		"habamax",
	}
	NvimLineNumbers  = []string{"absolute", "relative", "off"}
	NvimCursors      = []string{"block", "bar"}
	NvimKeys         = []string{"vim", "jetbrains"}
	NvimMargins      = []int{0, 80, 100, 120}
	NvimTabWidths    = []int{2, 4, 8}
	NvimEnterAccepts = []string{"after_arrows", "always", "never"}
	NvimInlineAIs    = []string{"off", "local"}
	NvimPHPLSPs      = []string{"intelephense", "phpactor"}
	NvimPythonLSPs   = []string{"basedpyright", "pyright"}
)

// NvimDefaults returns the defaults ide.lua uses for a missing file.
func NvimDefaults() NvimSettings {
	langs := make(map[string]bool, len(NvimLanguages))
	for _, l := range NvimLanguages {
		langs[l.Key] = !l.More
	}
	return NvimSettings{
		Colorscheme:   "accent",
		LineNumbers:   "absolute",
		InsertCursor:  "block",
		Cursorline:    true,
		Keys:          "vim",
		TabWidth:      4,
		Autosave:      true,
		Clipboard:     true,
		FormatOnSave:  true,
		StyleLinters:  "config",
		EnterAccepts:  "after_arrows",
		GhostText:     true,
		AutoDocs:      true,
		SignatureHelp: true,
		InlineAI:      "off",
		Languages:     langs,
		PHPLSP:        "intelephense",
		PythonLSP:     "basedpyright",
	}
}

var nvimMu sync.Mutex

// NvimSettingsPath is where the settings live ($NVIM_IDE_SETTINGS wins,
// as it does in ide.lua).
func NvimSettingsPath() string {
	if p := strings.TrimSpace(os.Getenv("NVIM_IDE_SETTINGS")); p != "" {
		return p
	}
	return filepath.Join(filesystem.HomeDir(), ".config", "nvim-ide", "settings.json")
}

// LoadNvim reads the settings file over the defaults. A missing file is
// just the defaults.
func LoadNvim() (NvimSettings, error) {
	nvimMu.Lock()
	defer nvimMu.Unlock()
	return loadNvim()
}

func loadNvim() (NvimSettings, error) {
	s := NvimDefaults()
	data, err := os.ReadFile(NvimSettingsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	defaultLangs := s.Languages
	if err := json.Unmarshal(data, &s); err != nil {
		return NvimDefaults(), err
	}
	// A partial "languages" object keeps the defaults for the rest.
	if s.Languages == nil {
		s.Languages = map[string]bool{}
	}
	for k, v := range defaultLangs {
		if _, ok := s.Languages[k]; !ok {
			s.Languages[k] = v
		}
	}
	return s, nil
}

// UpdateNvim applies fn to the current settings and writes them back.
func UpdateNvim(fn func(*NvimSettings)) error {
	nvimMu.Lock()
	defer nvimMu.Unlock()
	s, err := loadNvim()
	if err != nil {
		// A corrupt file is replaced rather than blocking every change.
		s = NvimDefaults()
	}
	fn(&s)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path := NvimSettingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// NvimConnected reports whether editor launches Neovim with the nvim-ide
// config, i.e. whether the Neovim settings have any effect.
func NvimConnected(editor string) bool {
	fields := strings.Fields(editor)
	if len(fields) == 0 || filepath.Base(fields[0]) != "nvim" {
		return false
	}
	_, err := os.Stat(filepath.Join(nvimConfigDir(), "lua", "config", "ide.lua"))
	return err == nil
}

// nvimConfigDir is Neovim's stdpath("config").
func nvimConfigDir() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(filesystem.HomeDir(), ".config")
	}
	app := os.Getenv("NVIM_APPNAME")
	if app == "" {
		app = "nvim"
	}
	return filepath.Join(base, app)
}

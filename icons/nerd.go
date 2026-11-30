package icons

import "strings"

// Nerd Font icons. With files.icon_style set to "nerd" (the default) the
// file list, the sidebar, tab titles and other places use the glyphs of a
// Nerd Font — the patched developer font most terminal setups already
// have. Only code points from its long-stable sets are used (Font Awesome
// 4, Devicons, Seti), present in every Nerd Font release. "simple" keeps
// the plain Unicode symbols for a terminal font without them.

// Style picks the icon set.
type Style int

const (
	Nerd Style = iota
	Simple
)

var style = Nerd

// SetStyle sets the icon set by its settings name.
func SetStyle(name string) {
	if strings.EqualFold(name, "simple") {
		style = Simple
	} else {
		style = Nerd
	}
}

// CurrentStyle reports the icon set in use.
func CurrentStyle() Style { return style }

// ── File types ─────────────────────────────────────────────────────────

var nerdExt = map[string]Icon{
	".go": {"", cyan}, ".mod": {"", cyan}, ".sum": {"", slate},
	".py": {"", amber}, ".php": {"", violet}, ".rb": {"", rose},
	".js": {"", amber}, ".mjs": {"", amber}, ".cjs": {"", amber},
	".jsx": {"", cyan}, ".ts": {"", blue}, ".tsx": {"", blue},
	".rs": {"", amber}, ".c": {"", blue}, ".h": {"", violet},
	".cpp": {"", blue}, ".cc": {"", blue}, ".hpp": {"", violet},
	".java": {"", rose}, ".kt": {"", violet}, ".swift": {"", amber},
	".lua": {"", blue}, ".r": {"", blue}, ".dart": {"", cyan},
	".sh": {"", green}, ".bash": {"", green}, ".zsh": {"", green}, ".fish": {"", green},
	".html": {"", amber}, ".htm": {"", amber}, ".css": {"", blue},
	".scss": {"", rose}, ".sass": {"", rose}, ".less": {"", blue},
	".vue": {"﵂", green}, ".svelte": {"", amber},
	".sql": {"", amber}, ".db": {"", amber}, ".sqlite": {"", amber}, ".sqlite3": {"", amber},
	".json": {"", amber}, ".jsonl": {"", amber},
	".yaml": {"", violet}, ".yml": {"", violet}, ".toml": {"", amber},
	".ini": {"", slate}, ".conf": {"", slate}, ".cfg": {"", slate},
	".env": {"", amber}, ".xml": {"", amber}, ".plist": {"", slate},
	".md": {"", blue}, ".markdown": {"", blue}, ".mdx": {"", blue},
	".rst": {"", slate}, ".txt": {"", slate}, ".log": {"", slate},
	".csv": {"", green}, ".tsv": {"", green},
	".png": {"", violet}, ".jpg": {"", violet}, ".jpeg": {"", violet},
	".gif": {"", violet}, ".bmp": {"", violet}, ".webp": {"", violet},
	".heic": {"", violet}, ".tiff": {"", violet}, ".ico": {"", violet},
	".svg": {"", amber},
	".mp4": {"", rose}, ".mov": {"", rose}, ".mkv": {"", rose},
	".avi": {"", rose}, ".webm": {"", rose}, ".m4v": {"", rose}, ".wmv": {"", rose},
	".mp3": {"", cyan}, ".wav": {"", cyan}, ".flac": {"", cyan},
	".aac": {"", cyan}, ".ogg": {"", cyan}, ".m4a": {"", cyan},
	".opus": {"", cyan}, ".aiff": {"", cyan},
	".zip": {"", rose}, ".tar": {"", rose}, ".gz": {"", rose},
	".tgz": {"", rose}, ".bz2": {"", rose}, ".xz": {"", rose},
	".7z": {"", rose}, ".rar": {"", rose}, ".jar": {"", rose},
	".dmg": {"", slate}, ".iso": {"", slate},
	".pdf": {"", rose}, ".epub": {"", amber}, ".djvu": {"", amber},
	".fb2": {"", amber}, ".mobi": {"", amber},
	".doc": {"", blue}, ".docx": {"", blue}, ".rtf": {"", blue},
	".xls": {"", green}, ".xlsx": {"", green},
	".ppt": {"", amber}, ".pptx": {"", amber}, ".key": {"", amber},
	".lock": {"", slate}, ".pem": {"", amber}, ".key.pub": {"", amber},
	".ttf": {"", slate}, ".otf": {"", slate}, ".woff": {"", slate}, ".woff2": {"", slate},
	".app": {"", blue},
}

var nerdName = map[string]Icon{
	"Makefile": {"", amber}, "Dockerfile": {"", blue},
	"docker-compose.yml": {"", blue}, "docker-compose.yaml": {"", blue},
	".dockerignore": {"", slate},
	".gitignore": {"", rose}, ".gitattributes": {"", rose}, ".gitmodules": {"", rose},
	"go.mod": {"", cyan}, "go.sum": {"", slate},
	"package.json": {"", rose}, "package-lock.json": {"", slate},
	"composer.json": {"", violet}, "composer.lock": {"", slate},
	"Cargo.toml": {"", amber}, "Cargo.lock": {"", slate},
	"LICENSE": {"", amber}, "LICENSE.md": {"", amber},
	"README": {"", blue}, "README.md": {"", blue},
	".env": {"", amber}, ".env.local": {"", amber}, ".editorconfig": {"", slate},
}

// Folders that get an icon of their own.
var nerdDir = map[string]Icon{
	".git": {"", rose}, ".github": {"", slate},
	"Desktop": {"", blue}, "Documents": {"", blue}, "Downloads": {"", blue},
	"Pictures": {"", violet}, "Music": {"", cyan}, "Movies": {"", rose},
	"Applications": {"", blue}, "Library": {"", slate},
	"node_modules": {"", slate}, "vendor": {"", slate},
}

func nerdIcon(name, ext string, isDir, isExec, isSymlink bool) Icon {
	switch {
	case isSymlink:
		return Icon{"", cyan}
	case isDir:
		if icon, ok := nerdDir[name]; ok {
			return icon
		}
		return Icon{"", blue}
	}
	if icon, ok := nerdName[name]; ok {
		return icon
	}
	if icon, ok := nerdExt[ext]; ok {
		return icon
	}
	if isExec {
		return Icon{"", green}
	}
	return Icon{"", slate}
}

// ── Interface icons ────────────────────────────────────────────────────

// UI names the icons used around the interface.
type UI int

const (
	Home UI = iota
	Desktop
	Documents
	Downloads
	Folder
	Disk
	Eject
	Trash
	Branch
	Tag
	Remote
	Commit
	History
	Stash
	Settings
	Files
	Preview
	Layout
	Open
	Delete
	System
	Vim
	CPU
	Services
	App
	Action
	Free
	Tasks
	Hidden
)

var nerdUI = map[UI]string{
	Home: "", Desktop: "", Documents: "", Downloads: "",
	Folder: "", Disk: "", Eject: "", Trash: "",
	Branch: "", Tag: "", Remote: "", Commit: "",
	History: "", Stash: "", Settings: "", Files: "",
	Preview: "", Layout: "", Open: "", Delete: "",
	System: "", Vim: "", CPU: "", Services: "",
	App: "", Action: "", Hidden: "", Free: "", Tasks: "",
}

// Badge returns the icon for u on its own, for a status-bar flag, or
// plain when the simple icon set is in use.
func Badge(u UI, plain string) string {
	if style != Nerd {
		return plain
	}
	return nerdUI[u]
}

// Sym returns the icon for u followed by a space, ready to prefix a
// label, or "" with the simple icon set, where labels stay bare.
func Sym(u UI) string {
	if style != Nerd {
		return ""
	}
	return nerdUI[u] + " "
}

package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/JohnnyReverb9/tuiple/components/filelist"
	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// The session is the set of open tabs, written next to config.json so
// that `files.start_dir: last` can put them back on the next start —
// what an IDE does when it reopens the projects you had open. Each tab
// comes back as it was left: the same directory, the cursor on the same
// file, the same sort, hidden files and open folders.
//
// It is saved whether or not that setting is on. The file is a few
// hundred bytes, and it means switching the setting on restores the
// session you already had rather than starting to record one.

type sessionState struct {
	// Tabs is kept for older versions of tuiple, which read only this.
	Tabs   []string  `json:"tabs"`
	Active int       `json:"active"`
	Views  []tabView `json:"views,omitempty"`
}

// tabView is one tab's filelist.ViewState on disk.
type tabView struct {
	Path     string   `json:"path"`
	Selected string   `json:"selected,omitempty"`
	Sort     string   `json:"sort"`
	Reverse  bool     `json:"reverse,omitempty"`
	Hidden   bool     `json:"hidden,omitempty"`
	Expanded []string `json:"expanded,omitempty"`
}

var sortNames = map[filesystem.SortMode]string{
	filesystem.SortByName: "name",
	filesystem.SortBySize: "size",
	filesystem.SortByDate: "date",
	filesystem.SortByType: "type",
}

func toTabView(v filelist.ViewState) tabView {
	return tabView{
		Path: v.Path, Selected: v.Selected, Sort: sortNames[v.Sort],
		Reverse: v.Reverse, Hidden: v.ShowHidden, Expanded: v.Expanded,
	}
}

func (t tabView) viewState() filelist.ViewState {
	v := filelist.DefaultViewState(t.Path)
	for mode, name := range sortNames {
		if name == t.Sort {
			v.Sort = mode
		}
	}
	v.Selected, v.Reverse, v.ShowHidden, v.Expanded = t.Selected, t.Reverse, t.Hidden, t.Expanded
	return v
}

func sessionPath() string {
	return filepath.Join(filepath.Dir(config.Path()), "session.json")
}

// LoadSession returns the tabs of the last session that still exist on
// disk. ok is false when there is nothing usable to restore.
func LoadSession() (views []filelist.ViewState, active int, ok bool) {
	data, err := os.ReadFile(sessionPath())
	if err != nil {
		return nil, 0, false
	}
	var st sessionState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, 0, false
	}
	saved := st.Views
	if len(saved) != len(st.Tabs) || len(saved) == 0 {
		// Written by an older version: directories only.
		saved = make([]tabView, len(st.Tabs))
		for i, p := range st.Tabs {
			saved[i] = toTabView(filelist.DefaultViewState(p))
		}
	}
	// A directory deleted since last time simply drops out; the active
	// index follows whatever is left of the tabs before it.
	for i, t := range saved {
		if !filesystem.IsDir(t.Path) {
			if i < st.Active {
				active--
			}
			continue
		}
		views = append(views, t.viewState())
	}
	active += st.Active
	if len(views) == 0 {
		return nil, 0, false
	}
	if active < 0 || active >= len(views) {
		active = 0
	}
	return views, active, true
}

// saveSession writes the open tabs out when they differ from what was
// last written. Failures are silent for the same reason writeExitCwd's
// are: this is a convenience, and an unwritable config directory is not
// worth interrupting anyone over.
func (m *Model) saveSession() {
	m.sessionDirty = false
	if m.sessionOff {
		return
	}
	m.stashTab()
	st := sessionState{Tabs: m.tabPaths(), Active: m.tabIdx}
	for i := range m.tabs {
		st.Views = append(st.Views, toTabView(m.tabs[i].ViewState()))
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil || string(data) == m.sessionSaved {
		return
	}
	path := sessionPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0644); err != nil {
		return
	}
	if os.Rename(tmp, path) == nil {
		m.sessionSaved = string(data)
	}
}

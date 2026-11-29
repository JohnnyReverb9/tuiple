package filelist

import (
	"sort"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// ViewState is what a tab looks like, enough to put it back exactly on
// the next start: the directory, the file the cursor was on, the sort,
// whether hidden files show, and which folders are open in the tree.
type ViewState struct {
	Path       string
	Selected   string // full path of the entry under the cursor; "" for none
	Sort       filesystem.SortMode
	Reverse    bool
	ShowHidden bool
	Expanded   []string // folders opened in place, sorted
}

// ViewState captures the list's current state.
func (m Model) ViewState() ViewState {
	st := ViewState{
		Path:       m.currentPath,
		Sort:       m.sortMode,
		Reverse:    m.sortReverse,
		ShowHidden: m.showHidden,
	}
	if e := m.SelectedEntry(); e != nil {
		st.Selected = e.Path
	}
	for p := range m.expanded {
		st.Expanded = append(st.Expanded, p)
	}
	sort.Strings(st.Expanded)
	return st
}

// NewFromState builds a list as st describes it. Folders that no longer
// exist are dropped from the tree, and a selected file that is gone
// leaves the cursor at the top.
func NewFromState(st ViewState) Model {
	m := Model{
		id:          nextID.Add(1),
		currentPath: st.Path,
		sortMode:    st.Sort,
		sortReverse: st.Reverse,
		showHidden:  st.ShowHidden,
		focused:     true,
		selected:    make(map[string]struct{}),
		dirSizes:    make(map[string]int64),
		expanded:    make(map[string]bool),
	}
	for _, p := range st.Expanded {
		if filesystem.IsDir(p) {
			m.expanded[p] = true
		}
	}
	m.loadNow()
	if st.Selected != "" {
		for i, e := range m.entries {
			if e.Path == st.Selected {
				m.cursor = i // scrolled into view once SetSize gives a height
				break
			}
		}
	}
	return m
}

// DefaultViewState is a fresh tab on path with the configured settings.
func DefaultViewState(path string) ViewState {
	cfg := config.Get()
	return ViewState{
		Path:       path,
		Sort:       cfg.SortMode(),
		Reverse:    cfg.Files.Reverse,
		ShowHidden: cfg.Files.ShowHidden,
	}
}

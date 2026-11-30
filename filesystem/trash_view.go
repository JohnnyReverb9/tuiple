package filesystem

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// IsTrashDir reports whether path is the user's Trash.
func IsTrashDir(path string) bool { return filepath.Clean(path) == TrashDir() }

// inTrashDir reports whether path lies inside the user's Trash.
func inTrashDir(path string) bool {
	return strings.HasPrefix(filepath.Clean(path), TrashDir()+string(filepath.Separator))
}

// ErrTrashGuarded wraps a refused read of the Trash, so the message can
// say what to do about it.
var ErrTrashGuarded = errors.New("macOS keeps the Trash closed to the terminal: give it Full Disk Access in System Settings → Privacy & Security")

// readTrashViaFinder builds the Trash listing from Finder's list of
// paths. Each item can still be stat'ed by path, which fills in its size,
// date and kind.
func readTrashViaFinder(dir string, showHidden bool) ([]FileEntry, error) {
	list := finderTrashPaths
	if !IsTrashDir(dir) {
		list = func() ([]string, error) { return finderFolderPaths(dir) }
	}
	paths, err := list()
	if err != nil {
		return nil, ErrTrashGuarded
	}
	var entries []FileEntry
	for _, p := range paths {
		name := filepath.Base(p)
		hidden := strings.HasPrefix(name, ".")
		if hidden && !showHidden {
			continue
		}
		e := FileEntry{Name: name, Path: p, IsHidden: hidden, Extension: strings.ToLower(filepath.Ext(name))}
		if info, err := os.Lstat(p); err == nil {
			e.Size, e.ModTime, e.IsDir, e.Mode = info.Size(), info.ModTime(), info.IsDir(), info.Mode()
			e.IsSymlink = info.Mode()&os.ModeSymlink != 0
			e.IsExec = !e.IsDir && info.Mode()&0o111 != 0
		}
		entries = append(entries, e)
	}
	SortEntries(entries, SortByName)
	return entries, nil
}

// trashCount caches the number of items in the Trash. Reading it
// directly is free; asking Finder is not, so that answer is refreshed in
// the background at most every half a minute.
var trashCount struct {
	sync.Mutex
	n       int
	known   bool
	at      time.Time
	running bool
}

// TrashCount reports how many items the Trash holds; ok is false while
// that is not known yet.
func TrashCount() (n int, ok bool) {
	if entries, err := os.ReadDir(TrashDir()); err == nil {
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), ".") {
				n++
			}
		}
		return n, true
	} else if !errors.Is(err, os.ErrPermission) {
		return 0, false
	}
	trashCount.Lock()
	defer trashCount.Unlock()
	if !trashCount.running && time.Since(trashCount.at) > 30*time.Second {
		trashCount.running = true
		go func() {
			paths, err := finderTrashPaths()
			trashCount.Lock()
			defer trashCount.Unlock()
			trashCount.running, trashCount.at = false, time.Now()
			if err == nil {
				trashCount.n, trashCount.known = len(paths), true
			}
		}()
	}
	return trashCount.n, trashCount.known
}

// ForgetTrashCount makes the next TrashCount ask again — after the Trash
// was emptied or something was put back.
func ForgetTrashCount() {
	trashCount.Lock()
	trashCount.at = time.Time{}
	trashCount.Unlock()
}

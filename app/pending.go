package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/JohnnyReverb9/tuiple/config"
	"github.com/JohnnyReverb9/tuiple/filesystem"
)

// Pending deletes on disk.
//
// A timer-mode delete hides the file and purges it when the countdown
// ends — which needs tuiple to be there at that moment. Closing the
// terminal window or a crash used to leave the hidden file behind for
// good, so every pending delete has a record next to the settings, and
// the next start finishes what is overdue. One small file per delete
// means several running tuiples never write over each other's.

type pendingRecord struct {
	Path    string    `json:"path"`
	Expires time.Time `json:"expires"`
}

func pendingDir() string {
	return filepath.Join(filepath.Dir(config.Path()), "pending-deletes")
}

// pendingRecordPath names the record after the moment of the delete,
// which the hidden name carries. "" when path is not a soft delete.
func pendingRecordPath(trashPath string) string {
	at, ok := filesystem.SoftDeletedAt(filepath.Base(trashPath))
	if !ok {
		return ""
	}
	return filepath.Join(pendingDir(), at.UTC().Format("20060102T150405.000000000")+".json")
}

func recordPendingDelete(trashPath string, expires time.Time) {
	data, err := json.Marshal(pendingRecord{Path: trashPath, Expires: expires})
	if err != nil || os.MkdirAll(pendingDir(), 0755) != nil {
		return
	}
	_ = os.WriteFile(pendingRecordPath(trashPath), data, 0600)
}

func forgetPendingDelete(trashPath string) {
	if p := pendingRecordPath(trashPath); p != "" {
		_ = os.Remove(p)
	}
}

// purgeSoftDelete erases a soft-deleted file. It refuses any other path:
// the records it is called with come from disk.
func purgeSoftDelete(trashPath string) {
	if _, ok := filesystem.SoftDeletedAt(filepath.Base(trashPath)); !ok {
		return
	}
	if os.RemoveAll(trashPath) == nil {
		forgetPendingDelete(trashPath)
	}
}

// ResumePendingDeletes takes over the deletes an earlier run did not get
// to finish: overdue ones are purged now, the rest when their countdown
// ends. They may equally belong to a tuiple running in another window,
// which is why they are not counted as this run's own — quitting here
// must not cut short an undo there.
func ResumePendingDeletes() {
	records, err := os.ReadDir(pendingDir())
	if err != nil {
		return
	}
	for _, r := range records {
		file := filepath.Join(pendingDir(), r.Name())
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var rec pendingRecord
		if json.Unmarshal(data, &rec) != nil || pendingRecordPath(rec.Path) != file {
			continue
		}
		if _, err := os.Lstat(filepath.Dir(rec.Path)); err != nil {
			continue // its disk is not plugged in; next time
		}
		if wait := time.Until(rec.Expires); wait > 0 {
			time.AfterFunc(wait, func() { purgeSoftDelete(rec.Path) })
			continue
		}
		purgeSoftDelete(rec.Path)
	}
}

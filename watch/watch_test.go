package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReportsChangesQuickly(t *testing.T) {
	w, err := New()
	if err != nil {
		t.Skip("no watcher on this system:", err)
	}
	defer w.Close()
	dir := t.TempDir()
	other := t.TempDir()
	w.Watch([]string{dir})

	got := make(chan ChangedMsg, 1)
	go func() { got <- Next(w)().(ChangedMsg) }()
	start := time.Now()
	for i := 0; i < 5; i++ { // a burst becomes one message
		os.WriteFile(filepath.Join(dir, "f"+string(rune('a'+i))), []byte("x"), 0o644)
	}
	select {
	case msg := <-got:
		if len(msg.Dirs) != 1 || msg.Dirs[0] != dir {
			t.Fatalf("dirs = %v", msg.Dirs)
		}
		if d := time.Since(start); d > time.Second {
			t.Fatalf("took %v", d)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no event")
	}

	// Switching the set stops reports for the old directory.
	w.Watch([]string{other})
	os.WriteFile(filepath.Join(dir, "late"), []byte("x"), 0o644)
	select {
	case d := <-w.Events():
		t.Fatalf("event for unwatched %s", d)
	case <-time.After(400 * time.Millisecond):
	}
}

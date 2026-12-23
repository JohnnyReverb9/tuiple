package filesystem

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The fallback chain has three outcomes, and only the middle one is
// visible in normal use — so all three get pinned down here rather than
// discovered on someone's Mac.
func TestRestoreFromTrashFallbacks(t *testing.T) {
	newPair := func(t *testing.T) (trashPath, dst string) {
		t.Helper()
		dir := t.TempDir()
		trashPath = filepath.Join(dir, "trashed.txt")
		dst = filepath.Join(dir, "restored", "trashed.txt")
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(trashPath, []byte("payload"), 0644); err != nil {
			t.Fatal(err)
		}
		return trashPath, dst
	}

	neverCalled := func(t *testing.T) (func(string, string) error, func(string)) {
		t.Helper()
		return func(string, string) error {
				t.Error("Finder should not be asked when a plain move works")
				return nil
			}, func(string) {
				t.Error("nothing should be revealed on the happy path")
			}
	}

	t.Run("plain move", func(t *testing.T) {
		trashPath, dst := newPair(t)
		finder, show := neverCalled(t)
		if err := restoreFromTrash(trashPath, dst, finder, show); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if _, err := os.Stat(dst); err != nil {
			t.Errorf("file did not land at its original path: %v", err)
		}
	})

	t.Run("already put back by hand", func(t *testing.T) {
		dir := t.TempDir()
		dst := filepath.Join(dir, "back.txt")
		if err := os.WriteFile(dst, []byte("payload"), 0644); err != nil {
			t.Fatal(err)
		}
		finder, show := neverCalled(t)
		// The trash copy is gone and the original is there: Finder's Put
		// Back beat us to it, which is a success.
		if err := restoreFromTrash(filepath.Join(dir, "gone.txt"), dst, finder, show); err != nil {
			t.Errorf("restore after Put Back reported %v, want success", err)
		}
	})

	t.Run("blocked by the OS", func(t *testing.T) {
		trashPath, dst := newPair(t)
		// Make the plain move fail the way TCC makes it fail.
		if err := os.Chmod(filepath.Dir(dst), 0500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Dir(dst), 0755) })

		var revealed string
		err := restoreFromTrash(trashPath, dst,
			func(string, string) error { return errors.New("Finder says no") },
			func(p string) { revealed = p })

		if !errors.Is(err, ErrRestoreBlocked) {
			t.Fatalf("error = %v, want ErrRestoreBlocked so undo can be retried", err)
		}
		if revealed != trashPath {
			t.Errorf("revealed %q, want the trashed item", revealed)
		}
		if !exists(trashPath) {
			t.Error("the file must stay in the Trash when the restore is refused")
		}
	})
}

func TestRestoreFromTrashNeverReplaces(t *testing.T) {
	dir := t.TempDir()
	put := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	fail := func(string, string) error { t.Error("Finder was asked"); return nil }
	show := func(string) { t.Error("Finder was opened") }

	trashed, taken := put("trash/a.txt", "old"), put("home/a.txt", "new")
	if err := restoreFromTrash(trashed, taken, fail, show); !errors.Is(err, os.ErrExist) {
		t.Errorf("onto a taken name: %v, want ErrExist", err)
	}
	if got, _ := os.ReadFile(taken); string(got) != "new" {
		t.Errorf("the new file now holds %q", got)
	}
	// Emptied from the Trash: an error that says so, not "blocked".
	gone := filepath.Join(dir, "trash", "gone.txt")
	if err := restoreFromTrash(gone, filepath.Join(dir, "home", "gone.txt"), fail, show); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an emptied item: %v, want ErrNotExist", err)
	}
}

func TestStaleSoftDeletesShowAmongHiddenFiles(t *testing.T) {
	dir := t.TempDir()
	fresh := SoftDeleteName("fresh", time.Now())
	stale := SoftDeleteName("stale", time.Now().Add(-2*time.Hour))
	for _, n := range []string{fresh, stale} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for hidden, want := range map[bool]int{false: 0, true: 1} {
		entries, err := ReadDir(dir, hidden)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != want {
			t.Errorf("showHidden %v lists %d entries, want %d", hidden, len(entries), want)
		}
	}
}

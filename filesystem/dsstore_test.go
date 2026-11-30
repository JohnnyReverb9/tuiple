package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTrashOrigins(t *testing.T) {
	trash := t.TempDir()
	os.WriteFile(filepath.Join(trash, ".DS_Store"), BuildDSStoreForTest([][3]string{
		{"a.txt", "ptbL", "Users/me/Documents/"},
		{"a.txt", "ptbN", "a.txt"},
		{"b 2.txt", "ptbL", "tmp/"},
		{"b 2.txt", "ptbN", "b.txt"}, // renamed when trashed: a b.txt was already there
		{"Отчёт.pdf", "ptbL", "Users/me/Desktop/"},
	}), 0o644)

	origins, err := ReadTrashOrigins(trash)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"a.txt":     "/Users/me/Documents/a.txt",
		"b 2.txt":   "/tmp/b.txt",
		"Отчёт.pdf": "/Users/me/Desktop/Отчёт.pdf",
	} {
		if origins[file] != want {
			t.Errorf("%s → %q, want %q", file, origins[file], want)
		}
	}
	if p, ok := TrashOrigin(filepath.Join(trash, "b 2.txt")); !ok || p != "/tmp/b.txt" {
		t.Errorf("TrashOrigin = %q, %v", p, ok)
	}
	if _, ok := TrashOrigin(filepath.Join(trash, "unknown.txt")); ok {
		t.Error("origin for an unrecorded item")
	}
}

func TestParseRealDSStore(t *testing.T) {
	data, err := os.ReadFile("../.DS_Store")
	if err != nil {
		t.Skip("no .DS_Store in the repository")
	}
	if recs, err := parseDSStore(data); err != nil || len(recs) == 0 {
		t.Fatalf("records %d, err %v", len(recs), err)
	}
}

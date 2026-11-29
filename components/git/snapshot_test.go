package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseStatusV2(t *testing.T) {
	out := "# branch.oid abc\x00# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +2 -1\x00" +
		"1 .M N... 100644 100644 100644 a1 a2 src/main.go\x00" +
		"1 M. N... 100644 100644 100644 a1 a2 staged.txt\x00" +
		"2 R. N... 100644 100644 100644 a1 a2 R100 new name.txt\x00old name.txt\x00" +
		"u UU N... 100644 100644 100644 100644 a1 a2 a3 conflict.go\x00" +
		"? notes/todo.md\x00"
	s := parseStatusV2(out)
	if s.Branch != "main" || s.Upstream != "origin/main" || s.Ahead != 2 || s.Behind != 1 {
		t.Fatalf("branch = %+v", s)
	}
	want := map[string]string{
		"src/main.go":   " M",
		"staged.txt":    "M ",
		"new name.txt":  "R ",
		"conflict.go":   "UU",
		"notes/todo.md": "??",
	}
	for p, c := range want {
		if s.Files[p] != c {
			t.Errorf("%s = %q, want %q", p, s.Files[p], c)
		}
	}
	if len(s.Files) != len(want) {
		t.Errorf("files = %v", s.Files)
	}
}

func TestTakeSnapshotMatchesStatus(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "a.txt", "changed\n")
	os.MkdirAll(filepath.Join(dir, "sub dir"), 0o755)
	write(t, dir, "sub dir/new file.txt", "x\n")
	sh(t, dir, "switch", "-q", "--detach")

	s, err := TakeSnapshot(filepath.Join(dir, "sub dir"), "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Branch != "HEAD" || s.Files["a.txt"] != " M" || s.Files["sub dir/new file.txt"] != "??" {
		t.Fatalf("snapshot = %+v", s)
	}
	if _, err := TakeSnapshot(t.TempDir(), ""); err != ErrNotARepo {
		t.Fatalf("outside a repo: %v", err)
	}
}

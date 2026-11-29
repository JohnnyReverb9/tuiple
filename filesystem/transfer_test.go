package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyTreeCopiesAndReports(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "a", "b"), 0o755)
	os.WriteFile(filepath.Join(src, "a", "b", "f.txt"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(src, "top.txt"), make([]byte, 3<<20), 0o644)
	os.Symlink("top.txt", filepath.Join(src, "link"))

	dst := filepath.Join(t.TempDir(), "copy")
	var written int64
	if err := CopyTree(context.Background(), src, dst, func(n int64, _ string) { written += n }); err != nil {
		t.Fatal(err)
	}
	if b, files := TreeSize(src); written != b || files != 2 {
		t.Fatalf("reported %d bytes, tree has %d in %d files", written, b, files)
	}
	if data, _ := os.ReadFile(filepath.Join(dst, "a", "b", "f.txt")); string(data) != "hello" {
		t.Fatalf("nested file = %q", data)
	}
	if target, err := os.Readlink(filepath.Join(dst, "link")); err != nil || target != "top.txt" {
		t.Fatalf("symlink = %q, %v", target, err)
	}
}

// A stopped copy leaves nothing behind.
func TestCopyTreeCancelRemovesPartialCopy(t *testing.T) {
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "big.bin"), make([]byte, 8<<20), 0o644)
	dst := filepath.Join(t.TempDir(), "copy")
	ctx, cancel := context.WithCancel(context.Background())
	err := CopyTree(ctx, src, dst, func(int64, string) { cancel() })
	if err != context.Canceled {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("partial copy left behind")
	}
}

func TestMoveTreeRenames(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a"), []byte("x"), 0o644)
	if err := MoveTree(context.Background(), filepath.Join(dir, "a"), filepath.Join(dir, "b"), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "b")); err != nil {
		t.Fatal("not moved")
	}
}

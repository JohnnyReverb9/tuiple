package filesystem

import (
	"testing"

	"golang.org/x/sys/unix"
)

func readTagsAttr(t *testing.T, path string) []byte {
	t.Helper()
	buf := make([]byte, 4096)
	n, err := unix.Getxattr(path, tagsAttr, buf)
	if err != nil {
		t.Fatal(err)
	}
	return buf[:n]
}

func setTagsAttr(path string, data []byte) error { return unix.Setxattr(path, tagsAttr, data, 0) }

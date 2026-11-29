package filesystem

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestTagsRoundTrip(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Finder tags are a macOS attribute")
	}
	p := filepath.Join(t.TempDir(), "f.txt")
	os.WriteFile(p, []byte("x"), 0o644)
	if ReadTags(p) != nil {
		t.Fatal("fresh file has tags")
	}
	want := []Tag{{"Red", TagRed}, {"Работа", TagNone}, {"Blue", TagBlue}}
	if err := WriteTags(p, want); err != nil {
		t.Fatal(err)
	}
	got := ReadTags(p)
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("tags = %+v", got)
	}
	if c := TagColors(p); len(c) != 2 || c[0] != TagRed || c[1] != TagBlue {
		t.Fatalf("colours = %v", c)
	}
	if err := WriteTags(p, nil); err != nil || ReadTags(p) != nil {
		t.Fatalf("clearing: %v, %v", err, ReadTags(p))
	}
	if err := WriteTags(p, nil); err != nil {
		t.Fatalf("clearing twice: %v", err)
	}
}

func TestStringArrayPlistLongNames(t *testing.T) {
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a'
	}
	items := []string{string(long), "b", "ünïcode"}
	got, err := parseStringArray(encodeStringArray(items))
	if err != nil || len(got) != 3 || got[0] != items[0] || got[2] != items[2] {
		t.Fatalf("round trip = %v, %v", got, err)
	}
}

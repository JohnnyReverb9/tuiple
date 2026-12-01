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

// Finder writes a tag's colour as a number in the order of its old
// labels: "Orange\n1", "Red\n2" … "Gray\n7". Its own colour tags are also
// known by name, which repairs those tuiple once wrote with the wrong
// numbers ("Red\n6").
func TestTagColourNumbers(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Finder tags are a macOS attribute")
	}
	p := filepath.Join(t.TempDir(), "f.txt")
	os.WriteFile(p, []byte("x"), 0o644)
	raw := func(items ...string) {
		t.Helper()
		if err := setTagsAttr(p, encodeStringArray(items)); err != nil {
			t.Fatal(err)
		}
	}
	raw("Orange\n1", "Проект\n4", "Red\n6", "Оранжевый\n1", "Неизвестный\n7")
	got := ReadTags(p)
	want := []TagColor{TagOrange, TagBlue, TagRed, TagOrange, TagGray}
	for i, w := range want {
		if got[i].Color != w {
			t.Errorf("%q: colour %d, want %d", got[i].Name, got[i].Color, w)
		}
	}

	// What tuiple writes is what Finder writes.
	if err := WriteTags(p, []Tag{{"Red", TagRed}, {"Green", TagGreen}}); err != nil {
		t.Fatal(err)
	}
	names, err := parseStringArray(readTagsAttr(t, p))
	if err != nil || len(names) != 2 || names[0] != "Red\n2" || names[1] != "Green\n6" {
		t.Fatalf("written %q, %v", names, err)
	}
}

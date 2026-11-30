package filesystem

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Finder remembers where each item in the Trash came from in the Trash's
// .DS_Store: per file name a "ptbL" record (the folder, relative to the
// volume root) and a "ptbN" record (the name it had there). That is all
// Put Back needs. The file is Finder's "Bud1" format — a buddy-allocated
// block store holding a B-tree of records — read here just far enough to
// collect those two kinds of record.

// TrashDir is the current user's Trash on the startup disk.
func TrashDir() string { return filepath.Join(HomeDir(), ".Trash") }

// TrashOrigin returns where a Trash item came from: its original full
// path. ok is false when Finder kept no record of it (an item moved there
// by something other than Finder).
func TrashOrigin(trashedPath string) (string, bool) {
	origins, err := ReadTrashOrigins(filepath.Dir(trashedPath))
	if err != nil {
		return "", false
	}
	p, ok := origins[filepath.Base(trashedPath)]
	return p, ok
}

// ReadTrashOrigins maps each recorded name in a Trash folder to the path
// it was trashed from.
func ReadTrashOrigins(trashDir string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(trashDir, ".DS_Store"))
	if err != nil {
		return nil, err
	}
	recs, err := parseDSStore(data)
	if err != nil {
		return nil, err
	}
	folder, name := map[string]string{}, map[string]string{}
	for _, r := range recs {
		switch r.kind {
		case "ptbL":
			folder[r.file] = r.str
		case "ptbN":
			name[r.file] = r.str
		}
	}
	out := map[string]string{}
	for file, dir := range folder {
		orig := name[file]
		if orig == "" {
			orig = file
		}
		out[file] = "/" + strings.TrimPrefix(filepath.Join(dir, orig), "/")
	}
	return out, nil
}

type dsRecord struct {
	file string // the item the record is about
	kind string // four-letter record code, e.g. "ptbL"
	str  string // the value when it is a string ("ustr")
}

var errDSStore = errors.New("not a .DS_Store file")

func parseDSStore(b []byte) ([]dsRecord, error) {
	// Header: 4 bytes of 1, "Bud1", then the root block's offset and size
	// (offsets in the file are 4 bytes off, the header's first word).
	if len(b) < 36 || binary.BigEndian.Uint32(b) != 1 || string(b[4:8]) != "Bud1" {
		return nil, errDSStore
	}
	at := func(off, n int) ([]byte, bool) {
		off += 4
		if off < 0 || n < 0 || off+n > len(b) {
			return nil, false
		}
		return b[off : off+n], true
	}
	u32 := func(p []byte, i int) int { return int(binary.BigEndian.Uint32(p[i:])) }

	rootOff, rootSize := u32(b, 8), u32(b, 12)
	root, ok := at(rootOff, rootSize)
	if !ok || len(root) < 8 {
		return nil, errDSStore
	}
	// Root block: block count, then that many addresses (padded to a
	// multiple of 256), then the table of contents naming "DSDB".
	count := u32(root, 0)
	addrs := make([]int, 0, count)
	pos := 8
	for i := 0; i < count; i++ {
		if pos+4 > len(root) {
			return nil, errDSStore
		}
		addrs = append(addrs, u32(root, pos))
		pos += 4
	}
	pos = 8 + ((count+255)/256)*256*4
	if pos+4 > len(root) {
		return nil, errDSStore
	}
	tocCount := u32(root, pos)
	pos += 4
	dsdb := -1
	for i := 0; i < tocCount && pos < len(root); i++ {
		n := int(root[pos])
		if pos+1+n+4 > len(root) {
			return nil, errDSStore
		}
		name := string(root[pos+1 : pos+1+n])
		val := u32(root, pos+1+n)
		pos += 1 + n + 4
		if name == "DSDB" {
			dsdb = val
		}
	}
	block := func(id int) ([]byte, bool) {
		if id < 0 || id >= len(addrs) {
			return nil, false
		}
		addr := addrs[id]
		return at(addr&^0x1f, 1<<(addr&0x1f))
	}
	master, ok := block(dsdb)
	if !ok || len(master) < 20 {
		return nil, errDSStore
	}
	var recs []dsRecord
	seen := map[int]bool{}
	var walk func(id, depth int) bool
	walk = func(id, depth int) bool {
		if depth > 32 || seen[id] {
			return false
		}
		seen[id] = true
		node, ok := block(id)
		if !ok || len(node) < 8 {
			return false
		}
		right, n := u32(node, 0), u32(node, 4)
		p := 8
		for i := 0; i < n; i++ {
			if right != 0 { // internal node: a child before each record
				if p+4 > len(node) || !walk(u32(node, p), depth+1) {
					return false
				}
				p += 4
			}
			r, next, ok := readDSRecord(node, p)
			if !ok {
				return false
			}
			recs = append(recs, r)
			p = next
		}
		if right != 0 {
			return walk(right, depth+1)
		}
		return true
	}
	if !walk(u32(master, 0), 0) {
		return nil, errDSStore
	}
	return recs, nil
}

// readDSRecord reads one record at p: the file name (UTF-16), the record
// code, the value type and the value.
func readDSRecord(b []byte, p int) (dsRecord, int, bool) {
	str := func(p int) (string, int, bool) {
		if p+4 > len(b) {
			return "", 0, false
		}
		n := int(binary.BigEndian.Uint32(b[p:]))
		p += 4
		if n < 0 || p+2*n > len(b) {
			return "", 0, false
		}
		u := make([]uint16, n)
		for i := range u {
			u[i] = binary.BigEndian.Uint16(b[p+2*i:])
		}
		return string(utf16.Decode(u)), p + 2*n, true
	}
	file, p, ok := str(p)
	if !ok || p+8 > len(b) {
		return dsRecord{}, 0, false
	}
	r := dsRecord{file: file, kind: string(b[p : p+4])}
	typ := string(b[p+4 : p+8])
	p += 8
	switch typ {
	case "ustr":
		s, next, ok := str(p)
		if !ok {
			return dsRecord{}, 0, false
		}
		r.str, p = s, next
	case "bool":
		p++
	case "long", "shor", "type":
		p += 4
	case "comp", "dutc":
		p += 8
	case "blob":
		if p+4 > len(b) {
			return dsRecord{}, 0, false
		}
		p += 4 + int(binary.BigEndian.Uint32(b[p:]))
	default:
		return dsRecord{}, 0, false
	}
	if p > len(b) {
		return dsRecord{}, 0, false
	}
	return r, p, true
}

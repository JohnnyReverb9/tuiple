package filesystem

import (
	"encoding/binary"
	"unicode/utf16"
)

// BuildDSStoreForTest writes a minimal Bud1 file: a root block naming DSDB, the
// DSDB master block, and one leaf node holding recs (file, code, ustr).
// Tests use it to stand in for Finder's Trash records.
func BuildDSStoreForTest(recs [][3]string) []byte {
	be := binary.BigEndian
	u32 := func(v int) []byte { b := make([]byte, 4); be.PutUint32(b, uint32(v)); return b }
	ustr := func(s string) []byte {
		u := utf16.Encode([]rune(s))
		out := u32(len(u))
		for _, c := range u {
			out = append(out, byte(c>>8), byte(c))
		}
		return out
	}
	leaf := append(u32(0), u32(len(recs))...)
	for _, r := range recs {
		leaf = append(leaf, ustr(r[0])...)
		leaf = append(leaf, r[1]...)
		leaf = append(leaf, "ustr"...)
		leaf = append(leaf, ustr(r[2])...)
	}
	master := append(append(append(append(u32(1), u32(0)...), u32(len(recs))...), u32(1)...), u32(0x1000)...)

	const masterOff, leafOff, rootOff, rootSize = 0x20, 0x400, 0x800, 0x800
	root := append(u32(2), u32(0)...)
	root = append(root, u32(masterOff|5)...)
	root = append(root, u32(leafOff|10)...)
	for len(root) < 8+256*4 {
		root = append(root, 0)
	}
	root = append(root, u32(1)...)
	root = append(root, 4)
	root = append(root, "DSDB"...)
	root = append(root, u32(0)...)

	file := make([]byte, 4+rootOff+rootSize)
	be.PutUint32(file[0:], 1)
	copy(file[4:], "Bud1")
	be.PutUint32(file[8:], rootOff)
	be.PutUint32(file[12:], rootSize)
	be.PutUint32(file[16:], rootOff)
	copy(file[4+masterOff:], master)
	copy(file[4+leafOff:], leaf)
	copy(file[4+rootOff:], root)
	return file
}

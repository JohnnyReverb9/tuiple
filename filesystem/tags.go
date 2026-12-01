package filesystem

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/sys/unix"
)

// Finder tags live in the extended attribute below as a binary property
// list: an array of strings, each "Name" or "Name\nColour". They are read
// and written here directly, without a process per file. Off macOS the
// attribute does not exist and every file simply has no tags.

const tagsAttr = "com.apple.metadata:_kMDItemUserTags"

// TagColor is Finder's colour number for a tag, as it writes it after
// the name ("Orange\n1"): the order of the old Finder labels.
type TagColor int

const (
	TagNone TagColor = iota
	TagOrange
	TagRed
	TagYellow
	TagBlue
	TagPurple
	TagGreen
	TagGray
)

// Tag is one Finder tag.
type Tag struct {
	Name  string
	Color TagColor
}

// StandardTags are Finder's seven colour tags, in its menu order.
var StandardTags = []Tag{
	{"Red", TagRed}, {"Orange", TagOrange}, {"Yellow", TagYellow}, {"Green", TagGreen},
	{"Blue", TagBlue}, {"Purple", TagPurple}, {"Gray", TagGray},
}

// ReadTags returns the Finder tags of path (nil when it has none). One
// system call covers the usual case, which matters when a whole
// directory is listed.
func ReadTags(path string) []Tag {
	buf := make([]byte, 512)
	n, err := unix.Lgetxattr(path, tagsAttr, buf)
	if errors.Is(err, unix.ERANGE) {
		size, err := unix.Lgetxattr(path, tagsAttr, nil)
		if err != nil || size <= 0 {
			return nil
		}
		buf = make([]byte, size)
		n, err = unix.Lgetxattr(path, tagsAttr, buf)
		if err != nil {
			return nil
		}
	} else if err != nil || n <= 0 {
		return nil
	}
	names, err := parseStringArray(buf[:n])
	if err != nil {
		return nil
	}
	tags := make([]Tag, 0, len(names))
	for _, s := range names {
		name, color, _ := strings.Cut(s, "\n")
		c, _ := strconv.Atoi(color)
		if std, ok := standardColor(name); ok {
			// Finder's own colour tags are known by name — which also
			// repairs the ones tuiple wrote with the wrong numbers before
			// v4.1.2 ("Red\n6").
			c = int(std)
		}
		tags = append(tags, Tag{Name: name, Color: TagColor(c)})
	}
	return tags
}

// standardNames are Finder's colour tags by name, in English and in
// Russian (Finder names them in the system language).
var standardNames = map[string]TagColor{
	"red": TagRed, "orange": TagOrange, "yellow": TagYellow, "green": TagGreen,
	"blue": TagBlue, "purple": TagPurple, "gray": TagGray, "grey": TagGray,
	"красный": TagRed, "оранжевый": TagOrange, "желтый": TagYellow, "жёлтый": TagYellow,
	"зеленый": TagGreen, "зелёный": TagGreen, "синий": TagBlue, "фиолетовый": TagPurple,
	"серый": TagGray,
}

func standardColor(name string) (TagColor, bool) {
	c, ok := standardNames[strings.ToLower(name)]
	return c, ok
}

// TagColors is the colours of path's tags that have one, for the dots in
// the file list.
func TagColors(path string) []TagColor {
	var out []TagColor
	for _, t := range ReadTags(path) {
		if t.Color != TagNone {
			out = append(out, t.Color)
		}
	}
	return out
}

// WriteTags replaces the Finder tags of path; no tags removes the
// attribute.
func WriteTags(path string, tags []Tag) error {
	if len(tags) == 0 {
		err := unix.Removexattr(path, tagsAttr)
		if errors.Is(err, errNoAttr) {
			return nil
		}
		return err
	}
	names := make([]string, len(tags))
	for i, t := range tags {
		names[i] = t.Name
		if t.Color != TagNone {
			names[i] += "\n" + strconv.Itoa(int(t.Color))
		}
	}
	return unix.Setxattr(path, tagsAttr, encodeStringArray(names), 0)
}

// ── A binary property list of strings ──────────────────────────────────
//
// Just enough of the bplist00 format for an array of strings: the
// header, objects, an offset table and the 32-byte trailer.

var errBadPlist = errors.New("not a string-array property list")

func parseStringArray(b []byte) ([]string, error) {
	if len(b) < 40 || string(b[:8]) != "bplist00" {
		return nil, errBadPlist
	}
	tr := b[len(b)-32:]
	offSize, refSize := int(tr[6]), int(tr[7])
	numObjects := int(binary.BigEndian.Uint64(tr[8:16]))
	top := int(binary.BigEndian.Uint64(tr[16:24]))
	table := int(binary.BigEndian.Uint64(tr[24:32]))
	if offSize < 1 || offSize > 8 || refSize < 1 || refSize > 8 || table+numObjects*offSize > len(b) {
		return nil, errBadPlist
	}
	readInt := func(p []byte) int {
		v := 0
		for _, c := range p {
			v = v<<8 | int(c)
		}
		return v
	}
	offset := func(obj int) int { return readInt(b[table+obj*offSize : table+(obj+1)*offSize]) }

	// length reads an object's count, which may spill into an int object.
	length := func(at int) (n, start int, ok bool) {
		n = int(b[at] & 0x0f)
		start = at + 1
		if n == 0x0f {
			if start >= len(b) || b[start]>>4 != 0x1 {
				return 0, 0, false
			}
			w := 1 << (b[start] & 0x0f)
			if start+1+w > len(b) {
				return 0, 0, false
			}
			n = readInt(b[start+1 : start+1+w])
			start += 1 + w
		}
		return n, start, true
	}

	at := offset(top)
	if at >= len(b) || b[at]>>4 != 0xA {
		return nil, errBadPlist
	}
	count, refs, ok := length(at)
	if !ok || refs+count*refSize > len(b) {
		return nil, errBadPlist
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		obj := readInt(b[refs+i*refSize : refs+(i+1)*refSize])
		if obj >= numObjects {
			return nil, errBadPlist
		}
		p := offset(obj)
		if p >= len(b) {
			return nil, errBadPlist
		}
		n, start, ok := length(p)
		if !ok {
			return nil, errBadPlist
		}
		switch b[p] >> 4 {
		case 0x5: // ASCII
			if start+n > len(b) {
				return nil, errBadPlist
			}
			out = append(out, string(b[start:start+n]))
		case 0x6: // UTF-16BE
			if start+2*n > len(b) {
				return nil, errBadPlist
			}
			u := make([]uint16, n)
			for j := range u {
				u[j] = binary.BigEndian.Uint16(b[start+2*j:])
			}
			out = append(out, string(utf16.Decode(u)))
		default:
			return nil, errBadPlist
		}
	}
	return out, nil
}

func encodeStringArray(items []string) []byte {
	var objs [][]byte
	marker := func(kind byte, n int) []byte {
		if n < 15 {
			return []byte{kind<<4 | byte(n)}
		}
		// The count goes in a following two-byte int object.
		return []byte{kind<<4 | 0x0f, 0x11, byte(n >> 8), byte(n)}
	}
	// Object 0 is the array; its refs are the strings, objects 1..n.
	arr := marker(0xA, len(items))
	for i := range items {
		arr = append(arr, byte(i+1))
	}
	objs = append(objs, arr)
	for _, s := range items {
		ascii := true
		for _, r := range s {
			if r > 127 {
				ascii = false
				break
			}
		}
		if ascii {
			objs = append(objs, append(marker(0x5, len(s)), s...))
			continue
		}
		u := utf16.Encode([]rune(s))
		o := marker(0x6, len(u))
		for _, c := range u {
			o = append(o, byte(c>>8), byte(c))
		}
		objs = append(objs, o)
	}

	var buf bytes.Buffer
	buf.WriteString("bplist00")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = buf.Len()
		buf.Write(o)
	}
	table := buf.Len()
	offSize := 1
	if table > 0xff {
		offSize = 2
	}
	for _, off := range offsets {
		if offSize == 2 {
			buf.WriteByte(byte(off >> 8))
		}
		buf.WriteByte(byte(off))
	}
	trailer := make([]byte, 32)
	trailer[6], trailer[7] = byte(offSize), 1
	binary.BigEndian.PutUint64(trailer[8:], uint64(len(objs)))
	binary.BigEndian.PutUint64(trailer[16:], 0)
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	buf.Write(trailer)
	return buf.Bytes()
}

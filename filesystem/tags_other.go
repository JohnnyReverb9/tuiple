//go:build !darwin

package filesystem

import "golang.org/x/sys/unix"

// errNoAttr is what removing a missing extended attribute fails with.
var errNoAttr = unix.ENODATA

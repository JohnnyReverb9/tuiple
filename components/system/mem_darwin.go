package system

import "golang.org/x/sys/unix"

// totalMemory is the machine's RAM in bytes.
func totalMemory() int64 {
	n, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0
	}
	return int64(n)
}

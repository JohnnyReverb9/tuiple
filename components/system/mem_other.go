//go:build !darwin && !linux

package system

func totalMemory() int64 { return 0 }

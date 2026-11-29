//go:build !darwin && !linux

package watch

import "errors"

// New is not available here: the app keeps polling.
func New() (Watcher, error) { return nil, errors.New("no directory watching on this system") }

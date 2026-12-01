//go:build !darwin

package app

// currentLayoutCyrillic cannot ask the system here; the last letter typed
// decides, as before.
func currentLayoutCyrillic() (cyrillic, known bool) { return false, false }

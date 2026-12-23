package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JohnnyReverb9/tuiple/config"
)

// TestMain points the settings file — and with it the action log, the
// recent list and the saved session, which all live beside it — at a
// throwaway directory for the whole package. No test here may touch the
// state of whoever runs it.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "tuiple-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot create a temp dir:", err)
		os.Exit(1)
	}
	os.Setenv("TUIPLE_CONFIG", filepath.Join(dir, "config.json"))
	// Undo and overwriting pastes use the Trash: never the real one.
	os.Setenv("HOME", filepath.Join(dir, "home"))
	// Never the real iTerm2 profile.
	os.Setenv("TUIPLE_ITERM_PROFILE", filepath.Join(dir, "iterm-profile.json"))
	os.Setenv("TUIPLE_BOOKOKRAT_CONFIG", filepath.Join(dir, "bookokrat.yaml"))
	os.Setenv("TUIPLE_BOOKOKRAT_KEYS", filepath.Join(dir, "bookokrat-keys.toml"))
	_ = config.Load()

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

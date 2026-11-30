package system

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JohnnyReverb9/tuiple/config"
)

// TestMain points the settings file — and the folder-size cache kept
// beside it — at a throwaway directory, so tests never touch the user's.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "tuiple-system-test")
	if err != nil {
		panic(err)
	}
	os.Setenv("TUIPLE_CONFIG", filepath.Join(dir, "config.json"))
	_ = config.Load()
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

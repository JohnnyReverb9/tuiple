package app

import (
	"os"
	"os/exec"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/components/git"
	"github.com/JohnnyReverb9/tuiple/config"
)

// runExternal hands the terminal to cmd — the editor, the shell, a
// reader such as bookokrat — and takes it back when cmd exits.
//
// Bubble Tea restores the alternate screen and bracketed paste after an
// exec, but not mouse reporting, and full-screen programs (nvim among
// them) switch mouse reporting off when they quit. Without switching it
// back on here the mouse would stay dead until tuiple restarts.
func runExternal(cmd *exec.Cmd, fn tea.ExecCallback) tea.Cmd {
	// The real terminal, not the wrapper Bubble Tea reads from (see
	// terminal.Router), which exec would connect through a pipe.
	cmd.Stdin = os.Stdin
	return tea.Sequence(tea.ExecProcess(cmd, fn), tea.EnableMouseCellMotion)
}

// editorCmd opens path in the editor, started in the file's project: the
// folder an editor starts in is where its tree, git and search work.
func editorCmd(path string, args ...string) *exec.Cmd {
	cmd := exec.Command(config.Get().Editor(), append(args, path)...)
	if filepath.IsAbs(path) {
		dir := filepath.Dir(path)
		if root, err := git.FindRoot(dir); err == nil && root != "" {
			dir = root
		}
		cmd.Dir = dir
	}
	return cmd
}

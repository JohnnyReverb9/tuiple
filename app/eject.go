package app

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JohnnyReverb9/tuiple/tasks"
)

// ejectDoneMsg reports how an eject went.
type ejectDoneMsg struct {
	path string
	err  error
}

// ejectTask ejects the volume at path in the background: diskutil on
// macOS, umount elsewhere. A busy disk can take a while to refuse.
func ejectTask(path string) tea.Cmd {
	name := filepath.Base(path)
	var result ejectDoneMsg
	return tasks.Run("Eject "+name,
		func(report tasks.Report) (string, error) {
			args := []string{"umount", path}
			if runtime.GOOS == "darwin" {
				args = []string{"diskutil", "eject", path}
			}
			report(-1, strings.Join(args, " "))
			out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
			result = ejectDoneMsg{path: path}
			if err != nil {
				msg := strings.TrimSpace(string(out))
				if msg == "" {
					msg = err.Error()
				}
				result.err = errors.New(msg)
				return "", result.err
			}
			return name + " ejected", nil
		},
		func(string, error) tea.Msg { return result })
}

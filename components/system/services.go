package system

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JohnnyReverb9/tuiple/display"
	"github.com/JohnnyReverb9/tuiple/tasks"
	"github.com/JohnnyReverb9/tuiple/theme"
)

// Service is a Docker container or a Homebrew service.
type Service struct {
	Kind    string // "docker" or "brew"
	Name    string
	ID      string // container id
	Image   string
	Status  string // "Up 3 hours", "Exited (0) …", "started", "none"
	Running bool
}

type services struct {
	list      []Service
	cursor    int
	dockerErr string
	brewErr   string
	loaded    bool
	logs      []string
	logsFor   string
}

type servicesMsg struct {
	list      []Service
	dockerErr string
	brewErr   string
}

type logsMsg struct {
	name  string
	lines []string
}

type actionDoneMsg struct {
	status string
	err    bool
}

func (s services) count() int { return len(s.list) }

func (s *services) load() tea.Cmd {
	return func() tea.Msg {
		var msg servicesMsg
		list, err := dockerList()
		msg.list = append(msg.list, list...)
		if err != nil {
			msg.dockerErr = err.Error()
		}
		list, err = brewList()
		msg.list = append(msg.list, list...)
		if err != nil {
			msg.brewErr = err.Error()
		}
		msg.list = append(msg.list, agentList()...)
		return msg
	}
}

func (s *services) apply(msg servicesMsg) {
	s.list, s.dockerErr, s.brewErr, s.loaded = msg.list, msg.dockerErr, msg.brewErr, true
	s.cursor = clampIdx(s.cursor, len(s.list))
}

func dockerList() ([]Service, error) {
	if _, err := exec.LookPath("docker"); err != nil {
		return nil, errors.New("docker is not installed")
	}
	out, err := exec.Command("docker", "ps", "-a", "--format", "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}").Output()
	if err != nil {
		return nil, errors.New("docker is not running")
	}
	var list []Service
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.SplitN(line, "\t", 4)
		if len(f) < 4 {
			continue
		}
		list = append(list, Service{Kind: "docker", ID: f[0], Name: f[1], Image: f[2], Status: f[3],
			Running: strings.HasPrefix(f[3], "Up")})
	}
	return list, nil
}

func brewList() ([]Service, error) {
	if _, err := exec.LookPath("brew"); err != nil {
		return nil, errors.New("Homebrew is not installed")
	}
	out, err := exec.Command("brew", "services", "list").Output()
	if err != nil {
		return nil, errors.New("brew services: " + err.Error())
	}
	var list []Service
	for i, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if i == 0 || len(f) < 2 { // the first line is the header
			continue
		}
		list = append(list, Service{Kind: "brew", Name: f[0], Status: f[1],
			Running: f[1] == "started" || f[1] == "scheduled"})
	}
	return list, nil
}

// agentList lists launchd agents (macOS's background services) installed
// for this user or for all users, with whether each runs now. Homebrew's
// own agents are left out: they are listed as brew services already.
func agentList() []Service {
	if runtime.GOOS != "darwin" {
		return nil
	}
	running := map[string]string{} // label → pid
	if out, err := exec.Command("launchctl", "list").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n")[1:] {
			if f := strings.Fields(line); len(f) == 3 {
				running[f[2]] = f[0]
			}
		}
	}
	var list []Service
	for _, dir := range []string{filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents"), "/Library/LaunchAgents"} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			label := strings.TrimSuffix(e.Name(), ".plist")
			if label == e.Name() || strings.HasPrefix(label, "homebrew.mxcl.") {
				continue
			}
			status, pid := "not loaded", ""
			if p, ok := running[label]; ok {
				status, pid = "loaded", p
				if p != "-" {
					status = "running (pid " + p + ")"
				}
			}
			list = append(list, Service{Kind: "agent", Name: label, Status: status, Running: pid != "" && pid != "-"})
		}
	}
	return list
}

func (s services) view(w, h int) []string {
	lines := []string{theme.ListHeader.Width(w).Render(fmt.Sprintf(" %-7s %-28s %-24s %s", "KIND", "NAME", "IMAGE", "STATUS"))}
	if !s.loaded {
		return append(lines, theme.Dim.Render("  reading…"))
	}
	listH := h - 1
	if len(s.logs) > 0 {
		listH = max(3, (h-1)/2)
	}
	start, end := window(s.cursor, len(s.list), listH)
	for i := start; i < end; i++ {
		sv := s.list[i]
		dot := theme.Muted.Render("○")
		if sv.Running {
			dot = lipgloss.NewStyle().Foreground(theme.AccentGreen).Render("●")
		}
		text := fmt.Sprintf(" %-7s %s %-26s %-24s %s", sv.Kind, dot, cut(sv.Name, 26), cut(sv.Image, 24), sv.Status)
		lines = append(lines, row(i == s.cursor, text, w))
	}
	for _, note := range []string{s.dockerErr, s.brewErr} {
		if note != "" {
			lines = append(lines, theme.Dim.Render("  "+note))
		}
	}
	if len(s.logs) > 0 {
		lines = append(lines, theme.Separator.Render(strings.Repeat("─", w)),
			theme.Dim.Render(" logs: "+s.logsFor))
		tail := s.logs
		if room := h - len(lines); len(tail) > room {
			tail = tail[len(tail)-max(0, room):]
		}
		for _, l := range tail {
			lines = append(lines, pad(theme.PreviewContent.Render(" "+display.Line(l, w-2)), w))
		}
	}
	return lines
}

func (m Model) svcKey(key string) (Model, tea.Cmd) {
	s := &m.svc
	switch key {
	case "up", "k":
		m.move(-1)
		return m, nil
	case "down", "j":
		m.move(1)
		return m, nil
	case "ctrl+r":
		return m, s.load()
	}
	if s.cursor >= len(s.list) {
		return m, nil
	}
	sv := s.list[s.cursor]
	switch key {
	case "s", "enter":
		verb := "start"
		if sv.Running {
			verb = "stop"
		}
		return m, serviceTask(sv, verb)
	case "r":
		return m, serviceTask(sv, "restart")
	case "e":
		if sv.Kind != "docker" || !sv.Running {
			m.status, m.statusErr = "e opens a shell in a running Docker container", true
			return m, nil
		}
		return m, containerShell(sv)
	case "l":
		if sv.Kind != "docker" {
			m.status, m.statusErr = "logs are for Docker containers", true
			return m, nil
		}
		return m, func() tea.Msg {
			out, _ := exec.Command("docker", "logs", "--tail", "200", sv.ID).CombinedOutput()
			return logsMsg{name: sv.Name, lines: display.Lines(string(out))}
		}
	}
	return m, nil
}

// shellMsg reports how a shell in a container ended.
type shellMsg struct {
	name string
	err  error
}

// containerShellScript picks the best shell the image has: bash where it
// is installed, the POSIX sh every other image with a shell carries.
const containerShellScript = `if command -v bash >/dev/null 2>&1; then exec bash -l; else exec sh; fi`

// containerShellCmd is `docker exec -it <container> <shell>`.
func containerShellCmd(sv Service) *exec.Cmd {
	cmd := exec.Command("docker", "exec", "-it", sv.ID, "sh", "-c", containerShellScript)
	cmd.Stdin = os.Stdin // the terminal itself, not what Bubble Tea reads through
	return cmd
}

// containerShell hands the terminal to a shell inside the container, the
// way the editor gets it, and takes it back when the shell exits. Mouse
// reporting is switched back on afterwards, as for every program run
// full-screen from tuiple.
func containerShell(sv Service) tea.Cmd {
	return tea.Sequence(
		tea.ExecProcess(containerShellCmd(sv), func(err error) tea.Msg { return shellMsg{name: sv.Name, err: err} }),
		tea.EnableMouseCellMotion,
	)
}

// shellStatus words how the shell ended. A shell's exit code is that of
// the last command typed, which says nothing; only docker's own codes for
// "cannot run it" (126, 127) and a docker that would not start count.
func shellStatus(msg shellMsg) (string, bool) {
	var exit *exec.ExitError
	switch {
	case msg.err == nil:
	case errors.As(msg.err, &exit):
		if c := exit.ExitCode(); c == 126 || c == 127 {
			return msg.name + " has no shell to open (a distroless image?)", true
		}
	default:
		return "docker exec: " + msg.err.Error(), true
	}
	return "left the shell in " + msg.name, false
}

// serviceTask starts, stops or restarts a service as a background task:
// docker and brew can take several seconds, and the window stays usable.
func serviceTask(sv Service, verb string) tea.Cmd {
	var args []string
	switch sv.Kind {
	case "docker":
		args = []string{"docker", verb, sv.ID}
	case "agent":
		if verb == "restart" {
			args = []string{"launchctl", "kickstart", "-k", fmt.Sprintf("gui/%d/%s", os.Getuid(), sv.Name)}
		} else {
			args = []string{"launchctl", verb, sv.Name}
		}
	default:
		args = []string{"brew", "services", verb, sv.Name}
	}
	title := strings.ToUpper(verb[:1]) + verb[1:] + " " + sv.Name
	var result actionDoneMsg
	return tasks.Run(title,
		func(report tasks.Report) (string, error) {
			report(-1, strings.Join(args, " "))
			out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
			line := strings.TrimSpace(string(out))
			if i := strings.LastIndexByte(line, '\n'); i >= 0 {
				line = line[i+1:]
			}
			if err != nil {
				result = actionDoneMsg{status: title + " failed: " + line, err: true}
				return "", errors.New(line)
			}
			result = actionDoneMsg{status: title + ": done"}
			return "done", nil
		},
		func(string, error) tea.Msg { return result })
}

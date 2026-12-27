package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEditorStartsInTheProject(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo, sub := filepath.Join(root, "repo"), filepath.Join(root, "repo", "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Skipf("git: %v %s", err, out)
	}
	file := filepath.Join(sub, "x.go")
	cmd := editorCmd(file, "+3")
	if cmd.Dir != repo {
		t.Errorf("in a repository: started in %q, want %q", cmd.Dir, repo)
	}
	if n := len(cmd.Args); cmd.Args[n-2] != "+3" || cmd.Args[n-1] != file {
		t.Errorf("arguments %q", cmd.Args)
	}
	if cmd := editorCmd(filepath.Join(root, "y.txt")); cmd.Dir != root {
		t.Errorf("outside one: started in %q, want %q", cmd.Dir, root)
	}
}

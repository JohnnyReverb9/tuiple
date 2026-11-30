package filesystem

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// macOS guards the Trash: without Full Disk Access for the terminal, a
// program run from it can neither list ~/.Trash nor open what is inside —
// only stat the items by path. Finder can list it, and answers scripting
// requests (the user allows that once, the first time it is asked), so
// the Trash's contents are read through it then.

// finderTrashPaths asks Finder for the full path of every item in the
// Trash — of every disk and of iCloud Drive, as Finder's own Trash shows.
func finderTrashPaths() ([]string, error) { return finderList("trash") }

// finderFolderPaths asks Finder for the full paths of what a folder holds
// — for a folder inside the Trash, closed to the terminal like the Trash.
func finderFolderPaths(dir string) ([]string, error) {
	return finderList(fmt.Sprintf("(POSIX file %q as alias)", dir))
}

// finderList lists the items of a Finder container given in AppleScript.
func finderList(container string) ([]string, error) {
	script := `tell application "Finder" to set us to URL of every item of ` + container + `
set AppleScript's text item delimiters to linefeed
return us as text`
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("Finder: %s", strings.TrimSpace(string(out)))
	}
	var paths []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		u, err := url.Parse(strings.TrimSpace(line))
		if err != nil || u.Scheme != "file" || u.Path == "" {
			continue
		}
		paths = append(paths, strings.TrimSuffix(u.Path, "/"))
	}
	return paths, nil
}

// RevealInFinder opens a Finder window with the item selected.
func RevealInFinder(path string) error {
	script := fmt.Sprintf(`tell application "Finder"
reveal (POSIX file %q as alias)
activate
end tell`, path)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}

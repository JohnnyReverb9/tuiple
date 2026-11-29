package git

import (
	"strconv"
	"strings"
)

// Snapshot is everything the file list and the status bar show about the
// repository a directory is in, read with two git calls instead of the
// five separate queries it used to take.
type Snapshot struct {
	Root     string            // repository top level
	Branch   string            // current branch; "HEAD" when detached
	Upstream string            // tracking branch, "" if none
	Ahead    int               // commits ahead of Upstream
	Behind   int               // commits behind Upstream
	Files    map[string]string // path relative to Root → porcelain v1 code ("M ", " M", "??")
}

// TakeSnapshot reads the repository that dir is in. root, when not empty, is
// the known top level of that repository, which saves the first call;
// ErrNotARepo means dir is not in one.
func TakeSnapshot(dir, root string) (Snapshot, error) {
	if root == "" {
		r, err := FindRoot(dir)
		if err != nil {
			return Snapshot{}, err
		}
		root = r
	}
	out, err := runRaw(root, "status", "--porcelain=v2", "--branch", "--untracked-files=all", "-z")
	if err != nil {
		return Snapshot{}, err
	}
	snap := parseStatusV2(string(out))
	snap.Root = root
	return snap, nil
}

// parseStatusV2 reads `git status --porcelain=v2 --branch -z`.
func parseStatusV2(out string) Snapshot {
	snap := Snapshot{Files: map[string]string{}}
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if f == "" {
			continue
		}
		switch f[0] {
		case '#':
			// "# branch.head main", "# branch.upstream origin/main",
			// "# branch.ab +1 -2"
			parts := strings.Fields(f)
			if len(parts) < 3 {
				continue
			}
			switch parts[1] {
			case "branch.head":
				snap.Branch = parts[2]
				if snap.Branch == "(detached)" {
					snap.Branch = "HEAD"
				}
			case "branch.upstream":
				snap.Upstream = parts[2]
			case "branch.ab":
				snap.Ahead, _ = strconv.Atoi(strings.TrimPrefix(parts[2], "+"))
				if len(parts) > 3 {
					snap.Behind, _ = strconv.Atoi(strings.TrimPrefix(parts[3], "-"))
				}
			}
		case '1', 'u':
			// "1 XY sub mH mI mW hH hI path"; "u XY sub m1 m2 m3 mW h1 h2 h3 path"
			n := 9
			if f[0] == 'u' {
				n = 11
			}
			parts := strings.SplitN(f, " ", n)
			if len(parts) == n {
				snap.Files[parts[n-1]] = v1Code(parts[1])
			}
		case '2':
			// "2 XY sub mH mI mW hH hI Xscore path", then the old path
			// as the next NUL-separated field.
			parts := strings.SplitN(f, " ", 10)
			if len(parts) == 10 {
				snap.Files[parts[9]] = v1Code(parts[1])
			}
			i++ // skip the original path
		case '?':
			snap.Files[f[2:]] = "??"
		case '!':
			snap.Files[f[2:]] = "!!"
		}
	}
	return snap
}

// v1Code turns a v2 XY ("M.", ".M") into the v1 form (`M `, ` M`) the rest
// of the app uses.
func v1Code(xy string) string {
	return strings.ReplaceAll(xy, ".", " ")
}

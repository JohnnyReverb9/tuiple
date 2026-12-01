package git

import (
	"testing"
	"time"
)

func TestAutoFetch(t *testing.T) {
	if fetched, err := AutoFetch(newRepo(t), time.Hour); fetched || err != nil {
		t.Fatalf("no remotes: fetched %v, err %v", fetched, err)
	}

	mine := newRepo(t)
	origin := newBare(t)
	sh(t, mine, "remote", "add", "origin", origin)
	sh(t, mine, "push", "-q", "-u", "origin", "main")
	theirs := t.TempDir()
	sh(t, theirs, "clone", "-q", origin, ".")
	sh(t, theirs, "push", "-q", "origin", "main:feature")

	fetched, err := AutoFetch(mine, time.Hour)
	if !fetched || err != nil {
		t.Fatalf("first fetch: fetched %v, err %v", fetched, err)
	}
	sh(t, mine, "rev-parse", "--verify", "-q", "refs/remotes/origin/feature")

	// Fetched a moment ago — by anyone — so the next one is skipped.
	if fetched, _ := AutoFetch(mine, time.Hour); fetched {
		t.Fatal("fetched again although FETCH_HEAD is fresh")
	}
	if fetched, _ := AutoFetch(mine, 0); !fetched {
		t.Fatal("a zero minimum age should fetch")
	}

	// A remote that cannot be reached fails without hanging.
	sh(t, mine, "remote", "set-url", "origin", "/nonexistent/repo.git")
	if _, err := AutoFetch(mine, 0); err == nil {
		t.Fatal("unreachable remote: want an error")
	}
}

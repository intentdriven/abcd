package ahoy

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// behindSource is a source checkout of abcd (cmd/abcd/main.go committed) on
// main, with origin's default branch as last fetched two changes ahead of its
// HEAD, and a linked worktree at origin's tip. It returns the checkout, the
// worktree, and the time the changes landed.
func behindSource(t *testing.T) (*gittest.Repo, string, time.Time) {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write("cmd/abcd/main.go", "package main\n")
	r.Commit("base")
	base := r.Git("rev-parse", "HEAD")
	r.Git("commit", "--quiet", "--allow-empty", "-m", "landed first")
	r.Git("commit", "--quiet", "--allow-empty", "-m", "landed since")
	tip := r.Git("rev-parse", "HEAD")
	landed := time.Now()
	r.Git("remote", "add", "origin", "https://example.invalid/abcd.git")
	r.Git("update-ref", "refs/remotes/origin/main", tip)
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	r.Git("reset", "--quiet", "--hard", base)
	wt := filepath.Join(t.TempDir(), "fresh")
	r.Git("worktree", "add", "--quiet", "--detach", wt, tip)
	return r, wt, landed
}

// atClock sets the gap's clock to at for the test.
func atClock(t *testing.T, at time.Time) {
	t.Helper()
	prev := behindClock
	behindClock = func() time.Time { return at }
	t.Cleanup(func() { behindClock = prev })
}

// iss-2612022220481334: a source checkout's main working tree more than a day
// behind origin's default branch, as last fetched, is a report-only gap, named
// from the checkout itself and from any of its worktrees, however current that
// worktree is.
func TestAStaleMainCheckoutIsAGap(t *testing.T) {
	r, wt, landed := behindSource(t)
	atClock(t, landed.Add(5*24*time.Hour+time.Hour))
	// git names the checkout by its real path.
	real, err := filepath.EvalSymlinks(r.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, from := range []string{r.Root(), wt} {
		gaps := detectMainCheckoutBehind(from)
		if len(gaps) != 1 {
			t.Fatalf("from %s: want one gap, got %+v", from, gaps)
		}
		g := gaps[0]
		if g.ID != MainCheckoutBehindGapID || g.Category != UserState || g.Resolvable || g.Required || g.Scope != "repo" {
			t.Errorf("from %s: want a report-only %s gap, got %+v", from, MainCheckoutBehindGapID, g)
		}
		for _, want := range []string{displayPath(real) + " is 5 days behind origin/main as last fetched", "2 changes landed there that it lacks", "scripts/abcd.sh"} {
			if !strings.Contains(g.Detail, want) {
				t.Errorf("from %s: the detail lacks %q: %s", from, want, g.Detail)
			}
		}
		if !strings.Contains(g.FixHint, "scripts/abcd.sh ahoy worktree add") || !strings.Contains(g.FixHint, "abcd only reports it") {
			t.Errorf("from %s: the fix hint: %s", from, g.FixHint)
		}
	}
}

// Changes that landed within the day, a checkout that is not abcd's source, and
// a repository with no origin are no gap.
func TestAMainCheckoutWithinTheDayIsNoGap(t *testing.T) {
	r, _, landed := behindSource(t)
	atClock(t, landed.Add(20*time.Hour))
	if gaps := detectMainCheckoutBehind(r.Root()); len(gaps) != 0 {
		t.Errorf("changes landed within the day: %+v", gaps)
	}
	atClock(t, landed.Add(5*24*time.Hour))
	r.Git("remote", "remove", "origin")
	if gaps := detectMainCheckoutBehind(r.Root()); len(gaps) != 0 {
		t.Errorf("no origin: %+v", gaps)
	}

	other := gittest.NewRepo(t)
	other.Write("README.md", "not abcd\n")
	other.Commit("base")
	base := other.Git("rev-parse", "HEAD")
	other.Git("commit", "--quiet", "--allow-empty", "-m", "landed")
	other.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	other.Git("remote", "add", "origin", "https://example.invalid/other.git")
	other.Git("reset", "--quiet", "--hard", base)
	if gaps := detectMainCheckoutBehind(other.Root()); len(gaps) != 0 {
		t.Errorf("a checkout that is not abcd's source: %+v", gaps)
	}
}

// The gap is read only by the passes a person starts (bare ahoy, install,
// doctor), never by the pass the hooks run.
func TestAStaleMainCheckoutIsReadOnlyOnAPersonsPass(t *testing.T) {
	r, _, landed := behindSource(t)
	atClock(t, landed.Add(3*24*time.Hour))
	hook, err := detect(r.Root(), false)
	if err != nil {
		t.Fatal(err)
	}
	if hasGapID(hook.Gaps, MainCheckoutBehindGapID) {
		t.Errorf("the hooks' pass read the main checkout's age")
	}
	person, err := detect(r.Root(), true)
	if err != nil {
		t.Fatal(err)
	}
	if !hasGapID(person.Gaps, MainCheckoutBehindGapID) {
		t.Errorf("a person's pass does not list the stale main checkout: %+v", person.Gaps)
	}
}

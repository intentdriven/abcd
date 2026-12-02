package autonomy

import (
	"errors"
	"strings"
	"testing"
)

// TestStackedPullRequestWaitsOnItsBaseInAQueue (iss-2611262226253325): where
// a merge queue guards the default branch, a pull request into it that is
// behind and not armed is owed its arming, unless its branch carries commits
// of another queued or armed pull request that are not on the default branch.
// land refuses to arm that one (internal/core/landing, stacked.go), so the
// stop check owes nothing for it and names it as waiting on its base; once the
// base's commits are on the default branch it is owed the arming again, and a
// base head this checkout does not hold cannot prove it stacked, so the arming
// stays owed as before, said in a note.
func TestStackedPullRequestWaitsOnItsBaseInAQueue(t *testing.T) {
	const armIt = ": arm it"
	// stackedInto is feat/top cut from feat/base, both pull requests into
	// main: #1 (feat/base) queued, #2 (feat/top) behind and not armed.
	stackedInto := func(t *testing.T) *fx {
		f := newFx(t)
		f.forge.rules = queueRules
		f.stack()
		base := pr(1, "feat/base", "main", "alice")
		base.HeadRefOid = f.head("feat/base")
		top := pr(2, "feat/top", "main", "alice")
		top.HeadRefOid = f.head("feat/top")
		top.MergeStateStatus = "BEHIND"
		f.forge.prs = []fakePR{base, top}
		f.forge.queued = []int{1}
		f.forge.queuedHeads = map[int]string{1: f.head("feat/base")}
		f.forge.defHead = f.head("main")
		return f
	}
	// siblingsOffMerged is feat/x and feat/y each cut from feat/z, whose
	// commits origin's main now holds while this checkout's origin/main
	// still stands where it was last fetched: #11 (feat/x) queued, #12
	// (feat/y) behind and not armed. land fetches, finds the shared commits
	// on main, and arms #12.
	siblingsOffMerged := func(t *testing.T) *fx {
		f := newFx(t)
		f.forge.rules = queueRules
		stale := f.head("main")
		f.git("branch", "feat/z")
		f.commitOn("feat/z", "z work", "")
		f.push("feat/z")
		for _, b := range []string{"feat/x", "feat/y"} {
			f.git("branch", b, "feat/z")
			f.commitOn(b, b+" work", "")
			f.push(b)
			f.own(b)
		}
		f.git("push", "-q", "origin", "feat/z:main")
		f.git("update-ref", "refs/remotes/origin/main", stale)
		x := pr(11, "feat/x", "main", "alice")
		x.HeadRefOid = f.head("feat/x")
		y := pr(12, "feat/y", "main", "alice")
		y.HeadRefOid = f.head("feat/y")
		y.MergeStateStatus = "BEHIND"
		f.forge.prs = []fakePR{x, y}
		f.forge.queued = []int{11}
		f.forge.queuedHeads = map[int]string{11: f.head("feat/x")}
		f.forge.defHead = f.head("feat/z")
		return f
	}

	t.Run("stacked on a queued pull request: waiting on its base", func(t *testing.T) {
		f := stackedInto(t)
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/top"); ok {
			t.Fatalf("a pull request land refuses to arm is owed an act land forbids: %q (%s)", it.Reason, describe(owed))
		}
		if has(owed, OwedStacked, "feat/top") {
			t.Fatalf("a stacked pull request needing nothing now is owed nothing: %s", describe(owed))
		}
		notes := strings.Join(owed.Notes, " | ")
		if !strings.Contains(notes, "pull request #2 (feat/top) is waiting on its base") || !strings.Contains(notes, "carries commits of #1 (") {
			t.Fatalf("the stop check names it as waiting on its base, and which: %s", describe(owed))
		}
	})

	t.Run("unstacked beside a queued pull request: arm it", func(t *testing.T) {
		f := newFx(t)
		f.forge.rules = queueRules
		f.git("branch", "feat/b")
		f.commitOn("feat/b", "other work", "")
		f.push("feat/b")
		f.git("branch", "feat/a")
		f.commitOn("feat/a", "work", "")
		f.push("feat/a")
		f.own("feat/a")
		p := pr(2, "feat/a", "main", "alice")
		p.HeadRefOid = f.head("feat/a")
		p.MergeStateStatus = "BEHIND"
		f.forge.prs = []fakePR{p}
		f.forge.queued = []int{1}
		f.forge.queuedHeads = map[int]string{1: f.head("feat/b")}
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/a"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("a pull request sharing no commit with a queued one is owed its arming: %+v (%s)", it, describe(owed))
		}
	})

	t.Run("base's commits on the default branch: arm it again", func(t *testing.T) {
		f := stackedInto(t)
		f.git("push", "-q", "origin", "feat/base:main")
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/top"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("once its base's commits are on the default branch it is owed its arming: %+v (%s)", it, describe(owed))
		}
	})

	t.Run("default branch stale here, the forge's head held: arm it", func(t *testing.T) {
		f := siblingsOffMerged(t)
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/y"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("commits on the forge's default branch are not a base to wait on, however stale the fetch: %+v (%s)", it, describe(owed))
		}
		if n := f.forge.apiCount("repos/{owner}/{repo}/git/ref/heads/main"); n != 1 {
			t.Fatalf("the default branch's head is read from the forge once, read %d times: %v", n, f.forge.api)
		}
	})

	t.Run("default branch stale here, the forge's head not held: arm it, and said", func(t *testing.T) {
		f := siblingsOffMerged(t)
		f.forge.defHead = strings.Repeat("b", 40)
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/y"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("a share judged against a default branch the forge has moved past proves nothing: %+v (%s)", it, describe(owed))
		}
		if !strings.Contains(strings.Join(owed.Notes, " | "), "does not hold") {
			t.Fatalf("a forge head the checkout does not hold is said: %s", describe(owed))
		}
	})

	t.Run("default branch's head not read from the forge: arm it, and said", func(t *testing.T) {
		f := stackedInto(t)
		f.forge.defHead = ""
		f.forge.defHeadErr = errors.New("gh: HTTP 502")
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/top"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("a share not checked against the forge's default branch proves nothing: %+v (%s)", it, describe(owed))
		}
		if !strings.Contains(strings.Join(owed.Notes, " | "), "HTTP 502") {
			t.Fatalf("the failed read of the default branch's head is said: %s", describe(owed))
		}
	})

	t.Run("base head the forge names as no commit: arm it, and said", func(t *testing.T) {
		f := stackedInto(t)
		f.forge.queuedHeads[1] = "not-a-commit"
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/top"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("a base head the forge did not name as a commit proves nothing: %+v (%s)", it, describe(owed))
		}
		if !strings.Contains(strings.Join(owed.Notes, " | "), "#1's head") {
			t.Fatalf("a base head the forge did not name as a commit is said: %s", describe(owed))
		}
	})

	t.Run("base head not held here: arm it, as before, and said", func(t *testing.T) {
		f := stackedInto(t)
		delete(f.forge.queuedHeads, 1)
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/top"); !ok || !strings.HasSuffix(it.Reason, armIt) {
			t.Fatalf("a base head the checkout does not hold proves nothing, so the arming stays owed: %+v (%s)", it, describe(owed))
		}
		if !strings.Contains(strings.Join(owed.Notes, " | "), "does not hold") {
			t.Fatalf("a share the check could not read is said: %s", describe(owed))
		}
	})
}

package release_test

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The cut's freeze (iss-2612022218224985): the v0.18.0 cut set for 01:00 waited
// until 04:07 for two pull requests, and nothing made it take the default
// branch as it stood when the release was reserved.

// freezeRepo is a clone whose origin's default branch, as last fetched, is its
// one commit; it returns the clone, that commit and the local branch's name.
func freezeRepo(t *testing.T) (*gittest.Repo, string, string) {
	t.Helper()
	r := gittest.NewRepo(t)
	// The local tier is ignored, as a managed repository's .gitignore has it,
	// so a fixture's commits never carry the note.
	r.Write(".gitignore", ".abcd/.work.local/\n")
	r.Write("a.txt", "a\n")
	r.Commit("base")
	frozen := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", frozen)
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	return r, frozen, r.Git("rev-parse", "--abbrev-ref", "HEAD")
}

// mergeOnOrigin commits a change on branch as a merged pull request would land
// on origin's default branch, moves origin's tracking ref to it, and returns it.
func mergeOnOrigin(t *testing.T, r *gittest.Repo, branch, file string) string {
	t.Helper()
	back := r.Git("rev-parse", "--abbrev-ref", "HEAD")
	r.Git("switch", branch)
	r.Write(file, file+"\n")
	r.Commit("a pull request merged after the freeze")
	merged := r.Git("rev-parse", "HEAD")
	r.Git("update-ref", "refs/remotes/origin/main", merged)
	r.Git("switch", back)
	return merged
}

func TestNoteFreezeTakesOriginsDefaultBranchAndKeepsItUntilReleased(t *testing.T) {
	r, frozen, branch := freezeRepo(t)
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)

	f, kept, err := release.NoteFreeze(r.Root(), "v1.0.0", at)
	if err != nil {
		t.Fatal(err)
	}
	if f.Release != "v1.0.0" || f.Commit != frozen || !f.At.Equal(at) || f.Branch != "refs/remotes/origin/main" || kept {
		t.Fatalf("a reservation freezes origin's default branch %s at %s, noted now; got %+v, kept %v", frozen, at, f, kept)
	}

	// A renewal, a take-over or a cut resumed after its lease lapsed keeps
	// the freeze it finds (dcn-2612022305274369), and says it was kept.
	later := mergeOnOrigin(t, r, branch, "b.txt")
	if g, kept, err := release.NoteFreeze(r.Root(), "v1.0.0", at.Add(25*time.Hour)); err != nil || g.Commit != frozen || !g.At.Equal(at) || !kept {
		t.Errorf("a later reservation keeps the freeze it found (%s at %s) and says so, got %+v, kept %v, %v", frozen, at, g, kept, err)
	}
	got, ok, err := release.ReadFreeze(r.Root(), "v1.0.0")
	if err != nil || !ok || got.Commit != frozen {
		t.Errorf("the freeze reads back as %s, got %+v, %v, %v", frozen, got, ok, err)
	}

	// A release clears it, and the next reservation takes its own.
	if err := release.ForgetFreeze(r.Root(), "v1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := release.ForgetFreeze(r.Root(), "v1.0.0"); err != nil {
		t.Errorf("clearing a freeze already cleared is no error, got %v", err)
	}
	if h, kept, err := release.NoteFreeze(r.Root(), "v1.0.0", at.Add(26*time.Hour)); err != nil || h.Commit != later || kept {
		t.Errorf("a reservation after a release takes a new freeze at %s, got %+v, kept %v, %v", later, h, kept, err)
	}
	if _, ok, err := release.ReadFreeze(r.Root(), "v1.0.1"); ok || err != nil {
		t.Errorf("another release has no freeze, got %v, %v", ok, err)
	}
	if _, _, err := release.ReadFreeze(r.Root(), "../v1.0.0"); err == nil {
		t.Errorf("a release that is not vX.Y.Z must be refused, not read as a path")
	}
}

func TestNoteFreezeRefusesACloneWithNoDefaultBranch(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	if _, _, err := release.NoteFreeze(r.Root(), "v1.0.0", time.Now()); err == nil || !strings.Contains(err.Error(), "default branch") {
		t.Errorf("with no origin default branch there is nothing to freeze; got %v", err)
	}
}

func TestJudgeFreezeHoldsTheFreezeAndNamesALaterBase(t *testing.T) {
	r, frozen, branch := freezeRepo(t)
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	f, _, err := release.NoteFreeze(r.Root(), "v1.0.0", at)
	if err != nil {
		t.Fatal(err)
	}
	r.Git("switch", "-c", "release")
	r.Write("fix.md", "a fix\n")
	r.Commit("a fix on the release branch")

	now := at.Add(3*time.Hour + 7*time.Minute)
	c, err := release.JudgeFreeze(r.Root(), f, now)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Held || c.Base != frozen || c.Later != 0 {
		t.Errorf("a release branch cut from the freeze, with its own fix on top, holds it; got %+v", c)
	}
	if c.Waited != 3*time.Hour+7*time.Minute || c.WaitedSeconds != int64((3*time.Hour+7*time.Minute)/time.Second) {
		t.Errorf("the wait since the freeze is 3h07m, got %v (%d s)", c.Waited, c.WaitedSeconds)
	}

	// A pull request merged after the freeze stays out of the cut until the
	// release branch takes the later default branch.
	merged := mergeOnOrigin(t, r, branch, "pr.md")
	if c, _ = release.JudgeFreeze(r.Root(), f, now); !c.Held {
		t.Errorf("a merge on the default branch the cut does not carry leaves the freeze held, got %+v", c)
	}
	r.Git("merge", "--no-edit", "-q", branch)
	c, err = release.JudgeFreeze(r.Root(), f, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.Held || c.Base != merged || c.Later != 1 {
		t.Errorf("a cut that took the default branch past the freeze is on %s, one commit later; got %+v", merged, c)
	}
}

func TestJudgeFreezeNamesABaseOlderThanTheFreeze(t *testing.T) {
	r, frozen, branch := freezeRepo(t)
	r.Git("switch", "-c", "old")
	r.Git("switch", branch)
	frozen = mergeOnOrigin(t, r, branch, "c.txt")
	f, _, err := release.NoteFreeze(r.Root(), "v1.0.0", time.Now())
	if err != nil || f.Commit != frozen {
		t.Fatalf("freeze at %s, got %+v, %v", frozen, f, err)
	}
	r.Git("switch", "old")
	c, err := release.JudgeFreeze(r.Root(), f, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c.Held || c.Later != 0 || c.Base == frozen {
		t.Errorf("a branch cut before the freeze does not hold it, got %+v", c)
	}
}

// TestJudgeFreezeNamesTheBranchsCommitItJudgedAgainst: the judgement never
// fetches, so it names the commit the freeze's branch held as this copy last
// fetched it. It pins what a stale read does (dcn-2612030049145636): it passes
// a cut that took later default-branch commits by a route that left the
// tracking branch at the freeze, and refuses a cut on the freeze in a copy
// whose tracking branch predates the freeze. The named commit shows both, and
// a fetch ends both.
func TestJudgeFreezeNamesTheBranchsCommitItJudgedAgainst(t *testing.T) {
	r, before, branch := freezeRepo(t)
	frozen := mergeOnOrigin(t, r, branch, "f.txt")
	at := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	f, _, err := release.NoteFreeze(r.Root(), "v1.0.0", at)
	if err != nil || f.Commit != frozen {
		t.Fatalf("freeze at %s, got %+v, %v", frozen, f, err)
	}
	r.Git("switch", "-c", "release")

	// A pull request lands on the default branch after the freeze, and the
	// cut takes it by merging a local branch: the tracking branch, last
	// fetched at the freeze, does not hold it.
	r.Git("switch", branch)
	r.Write("pr.md", "pr\n")
	r.Commit("a pull request merged after the freeze")
	landed := r.Git("rev-parse", "HEAD")
	r.Git("switch", "release")
	r.Git("merge", "--no-edit", "-q", branch)
	c, err := release.JudgeFreeze(r.Root(), f, at)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Held || c.Tip != frozen || !strings.Contains(c.Line(), "judged against origin/main at "+frozen[:12]+", as this copy last fetched it") {
		t.Errorf("read stale, the branch passes a cut past the freeze, and the line names the commit judged against, %s; got %+v\n%s", frozen, c, c.Line())
	}

	// A fetch moves the tracking branch, and the same cut reads as past it.
	r.Git("update-ref", "refs/remotes/origin/main", landed)
	if c, err = release.JudgeFreeze(r.Root(), f, at); err != nil {
		t.Fatal(err)
	}
	if c.Held || c.Base != landed || c.Later != 1 || c.Tip != landed || !strings.Contains(c.Line(), "origin/main at "+landed[:12]) {
		t.Errorf("fetched, the cut is one commit past the freeze, judged against %s; got %+v\n%s", landed, c, c.Line())
	}

	// A copy whose tracking branch was last fetched before the freeze, holding
	// a note copied in from the copy that took it, refuses a cut on the freeze.
	r.Git("reset", "--hard", "-q", frozen)
	r.Git("update-ref", "refs/remotes/origin/main", before)
	if c, err = release.JudgeFreeze(r.Root(), f, at); err != nil {
		t.Fatal(err)
	}
	if c.Held || c.Base != before || c.Tip != before || !strings.Contains(c.Line(), "origin/main at "+before[:12]) {
		t.Errorf("a branch read before the freeze puts a cut on it before it, judged against %s; got %+v\n%s", before, c, c.Line())
	}
	r.Git("update-ref", "refs/remotes/origin/main", landed)
	if c, err = release.JudgeFreeze(r.Root(), f, at); err != nil || !c.Held || c.Tip != landed {
		t.Errorf("fetched, the cut on the freeze holds it; got %+v, %v", c, err)
	}
}

// A note's branch is handed to git as a positional argument, so a note that
// names a revision expression or an option instead of a plain
// remote-tracking branch is refused, never judged.
func TestReadFreezeRefusesABranchThatIsNotAPlainName(t *testing.T) {
	r, frozen, _ := freezeRepo(t)
	if _, _, err := release.NoteFreeze(r.Root(), "v1.0.0", time.Now()); err != nil {
		t.Fatal(err)
	}
	const note = ".abcd/.work.local/release/freeze/v1.0.0.json"
	for _, branch := range []string{
		"refs/remotes/origin/main~1",
		"refs/remotes/origin/main^",
		"refs/remotes/origin/main@{1}",
		"refs/remotes/origin/main..HEAD",
		"refs/remotes/origin/main:a.txt",
		"refs/remotes/origin/-main",
		"-refs/remotes/origin/main",
		"--output=refs/remotes/origin/main",
	} {
		r.Write(note, `{"release":"v1.0.0","commit":"`+frozen+`","branch":"`+branch+`","at":"2026-12-03T01:00:00Z"}`+"\n")
		if f, ok, err := release.ReadFreeze(r.Root(), "v1.0.0"); err == nil || ok {
			t.Errorf("a note naming %q must be refused, got %+v, %v, %v", branch, f, ok, err)
		}
		f := release.Freeze{Release: "v1.0.0", Commit: frozen, Branch: branch, At: time.Now()}
		if _, err := release.JudgeFreeze(r.Root(), f, time.Now()); err == nil {
			t.Errorf("a freeze naming %q must not be judged", branch)
		}
	}
}

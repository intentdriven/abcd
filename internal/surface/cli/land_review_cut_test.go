package cli

import (
	"strings"
	"testing"
)

// A diff cut at the read's cap is refused as over the cap, even when the cut
// lands in a run of blanks that trimming would take off, so the shortened text
// would look small enough: a cut-short read is judged by git's overflow, not by
// the length of what is left.
func TestLandReviewRefusesADiffCutInABlankRun(t *testing.T) {
	dir, _ := landWorld(t)
	gitCmd(t, dir, "checkout", "-q", "main")
	writeRel(t, dir, "wide.txt", strings.Repeat(" ", 1_000_000))
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a wide file on the default branch")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	gitCmd(t, dir, "rebase", "-q", "main")
	gitCmd(t, dir, "rm", "-q", "wide.txt")
	gitCommit(t, dir, "commit", "-q", "-m", "the wide file goes")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 2 || !strings.Contains(stderr, "over the cap") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
}

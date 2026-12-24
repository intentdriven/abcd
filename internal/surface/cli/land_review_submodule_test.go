package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// A submodule the repository's .gitmodules says to ignore is still a touched
// file no text of which is sent: a branch commit that only moves its gitlink
// is listed, and the review is refused by name, not passed for a change the
// model never saw.
func TestLandReviewRefusesAMovedGitlinkEvenWhereGitmodulesIgnoresIt(t *testing.T) {
	dir, _ := landWorld(t)
	upstream := filepath.Join(t.TempDir(), "upstream")
	gitInitAt(t, upstream)
	writeRel(t, upstream, "lib.txt", "one\n")
	gitCmd(t, upstream, "add", "-A")
	gitCommit(t, upstream, "commit", "-q", "-m", "lib")

	gitCmd(t, dir, "-c", "protocol.file.allow=always", "submodule", "add", "-q", upstream, "sub")
	gitCmd(t, dir, "config", "-f", ".gitmodules", "submodule.sub.ignore", "all")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "add the submodule, ignored")

	writeRel(t, upstream, "lib.txt", "two\n")
	gitCmd(t, upstream, "add", "-A")
	gitCommit(t, upstream, "commit", "-q", "-m", "lib again")
	gitCmd(t, filepath.Join(dir, "sub"), "-c", "protocol.file.allow=always", "pull", "-q")
	// Stage the moved gitlink by hand: newer git (2.56 on CI) no longer stages
	// a gitlink through `git add sub` when .gitmodules sets ignore=all, so the
	// commit would be empty there. update-index stages it on every git. The
	// commit overrides the ignore too, in case git's own "anything staged?"
	// check honours it, and --allow-empty is the fallback; the diff below
	// then refuses an empty commit, so the fallback can never pass silently.
	moved := gitCmd(t, filepath.Join(dir, "sub"), "rev-parse", "HEAD")
	gitCmd(t, dir, "update-index", "--cacheinfo", "160000,"+moved+",sub")
	gitCommit(t, dir, "-c", "submodule.sub.ignore=none", "commit", "-q", "--allow-empty", "-m", "move the gitlink")
	// The diff must override the same ignore setting, or it hides the move.
	if names := gitCmd(t, dir, "diff", "--ignore-submodules=none", "--name-only", "HEAD~1", "HEAD"); names != "sub" {
		t.Fatalf("the gitlink commit changed %q, want only sub", names)
	}

	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, `"sub"`) {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
	noReturns(t, dir)
}

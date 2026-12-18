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
	gitCmd(t, dir, "add", "sub")
	gitCommit(t, dir, "commit", "-q", "-m", "move the gitlink")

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

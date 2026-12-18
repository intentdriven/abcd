package cli

import (
	"strings"
	"testing"
)

// A text file the repository marks -diff is still sent as the text it is:
// the diff section carries its hunk, not git's "Binary files differ".
func TestLandReviewSendsTheHunkOfAFileMarkedNoDiff(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, ".gitattributes", "tool.sh -diff\n")
	writeRel(t, dir, "tool.sh", "echo hello from the tool\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a tool")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if strings.Contains(sent, "Binary files") || !strings.Contains(sent, "+echo hello from the tool") {
		t.Fatalf("the diff section does not carry the file's hunk:\n%s", sent)
	}
}

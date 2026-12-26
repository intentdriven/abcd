package cli

import (
	"strings"
	"testing"
)

// A file read from git is read whole: an added file just over the per-file
// limit whose byte at the limit is whitespace reaches the provider entire, in
// the diff and not repeated, and a file sent whole keeps its trailing newline.
func TestLandReviewReadsAFileWholeOrNotAtAll(t *testing.T) {
	dir, _ := landWorld(t)
	over := strings.Repeat("x", 204800) + "\n" + strings.Repeat("y", 5000) + "\n"
	writeRel(t, dir, "over.txt", over)
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a long file")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if !strings.Contains(sent, "+"+strings.Repeat("y", 5000)+"\n") || !strings.Contains(sent, "FILE NOT REPEATED over.txt") {
		t.Fatal("the added file did not reach the provider whole, in the diff alone")
	}

	gitCmd(t, dir, "rm", "-q", "over.txt")
	writeRel(t, dir, "short.txt", "line one\nline two\n\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a short file")
	head = headOf(t, dir)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(sentText(t, f), "line two\n\n\n=== ") {
		t.Fatalf("the file's trailing blank lines were lost:\n%s", sentText(t, f))
	}
}

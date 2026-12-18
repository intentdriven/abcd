package cli

import (
	"strings"
	"testing"
)

// A file read from git is read whole: one just over the cap whose byte at the
// cap is whitespace is refused, not sent cut short, and a sent file keeps its
// trailing newline.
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
	if code != 1 || !strings.Contains(stderr, "over.txt") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("a cut-short file reached the provider")
	}

	gitCmd(t, dir, "rm", "-q", "over.txt")
	writeRel(t, dir, "short.txt", "line one\nline two\n\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a short file")
	head = headOf(t, dir)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(sentText(t, f), "line two\n\n\n=== END FILE short.txt ===") {
		t.Fatalf("the file's trailing blank lines were lost:\n%s", sentText(t, f))
	}
}

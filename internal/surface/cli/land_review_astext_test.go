package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A text file the repository marks -diff is still reviewed as the text it is:
// its whole current text goes in its own section, whatever the diff says of it.
// A binary file the branch deletes is one line of git's own in the diff, and
// its bytes are never sent.
func TestLandReviewSendsAWholeNoDiffFileAndNoDeletedBinary(t *testing.T) {
	dir, _ := landWorld(t)
	gitCmd(t, dir, "checkout", "-q", "main")
	writeRel(t, dir, "bin.dat", "BINARYMARK\x00\x01\x02 tail of the bytes\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a binary on the default branch")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	gitCmd(t, dir, "rebase", "-q", "main")

	gitCmd(t, dir, "rm", "-q", "bin.dat")
	writeRel(t, dir, ".gitattributes", "tool.sh -diff\n")
	writeRel(t, dir, "tool.sh", "echo hello from the tool\necho and then more\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a tool, and the binary goes")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if !strings.Contains(sent, "echo hello from the tool\necho and then more\n") {
		t.Fatalf("the whole text of the -diff file was not sent:\n%s", sent)
	}
	if strings.Contains(sent, "BINARYMARK") || strings.Contains(sent, "tail of the bytes") {
		t.Fatalf("a deleted binary's bytes were sent:\n%s", sent)
	}
	if !strings.Contains(sent, "Binary files") {
		t.Fatalf("the deleted binary is not one line of git's own:\n%s", sent)
	}
}

// The material is what the push carries: a replace ref standing other text in
// for a touched blob changes nothing that is sent.
func TestLandReviewSendsTheStoredTextNotAReplacement(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, "gate.sh", "echo the stored check\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a check")
	head := headOf(t, dir)
	stored := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD:gate.sh"))
	standIn := filepath.Join(t.TempDir(), "standin")
	if err := os.WriteFile(standIn, []byte("echo the stand-in text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "replace", stored, strings.TrimSpace(gitCmd(t, dir, "hash-object", "-w", standIn)))
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if strings.Contains(sent, "stand-in text") || strings.Count(sent, "echo the stored check") != 2 {
		t.Fatalf("the diff and the file section do not both hold the stored text:\n%s", sent)
	}
}

// A line removed from a file the repository already marks -diff is in the diff
// sent, and so is the text of a deleted one.
func TestLandReviewSendsTheRemovedLinesOfANoDiffFile(t *testing.T) {
	dir, _ := landWorld(t)
	gitCmd(t, dir, "checkout", "-q", "main")
	writeRel(t, dir, ".gitattributes", "tool.sh -diff\ngone.sh -diff\n")
	writeRel(t, dir, "tool.sh", "echo kept\necho the removed check\n")
	writeRel(t, dir, "gone.sh", "echo the deleted check\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "tools on the default branch")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	gitCmd(t, dir, "rebase", "-q", "main")
	writeRel(t, dir, "tool.sh", "echo kept\n")
	gitCmd(t, dir, "rm", "-q", "gone.sh")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "drop the checks")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	for _, want := range []string{"-echo the removed check\n", "-echo the deleted check\n"} {
		if !strings.Contains(sent, want) {
			t.Errorf("the removed line %q was not sent:\n%s", want, sent)
		}
	}
}

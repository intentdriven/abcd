package cli

import (
	"os"
	"strings"
	"testing"
)

// A name on the private names list in the material refuses the send before any
// call, naming the place and never the name.
func TestLandReviewSendsNoNameOnThePrivateList(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, ".abcd/.work.local/private-names.txt", "zebrafish-tool\n")
	writeRel(t, dir, "notes.txt", "one line\nbuilt with Zebrafish-Tool here\n")
	writeRel(t, dir, "zebrafish-tool.txt", "a file named so\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "use zebrafish-tool")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "private names list") || !strings.Contains(stderr, "nothing was sent") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"of the commit messages", "of notes.txt", "the diff"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the refusal does not name the place %q: %q", want, stderr)
		}
	}
	if strings.Contains(strings.ToLower(stderr), "zebrafish") {
		t.Errorf("the refusal shows the matched name: %q", stderr)
	}
	if n := f.calls.Load(); n != 0 {
		t.Fatalf("the provider was called %d times", n)
	}
}

// The id of an advisory under embargo in the material refuses the send before
// any call, naming the place and never the id.
func TestLandReviewSendsNothingUnderEmbargo(t *testing.T) {
	embargoSurfaceRepo(t)
	seedEmbargo(t)
	home := os.Getenv("HOME")
	dir, _ := landWorld(t)
	t.Setenv("HOME", home)
	writeRel(t, dir, "notes.txt", "see "+surfaceGHSA+" for it\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a note")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "embargo check refuses") || !strings.Contains(stderr, "of notes.txt") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if strings.Contains(strings.ToLower(stderr), strings.ToLower(surfaceGHSA)) {
		t.Errorf("the refusal shows the matched id: %q", stderr)
	}
	if n := f.calls.Load(); n != 0 {
		t.Fatalf("the provider was called %d times", n)
	}
}

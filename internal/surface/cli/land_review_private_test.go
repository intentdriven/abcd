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

// An advisory id of another project is refused until the person names it: the
// refusal says how, and carries the check's note.
func TestLandReviewAllowsAPublicAdvisoryIDWhenNamed(t *testing.T) {
	embargoSurfaceRepo(t)
	seedEmbargo(t)
	home := os.Getenv("HOME")
	dir, _ := landWorld(t)
	t.Setenv("HOME", home)
	// Assembled at run time, so this file carries no id the check refuses over
	// the commit that adds it.
	other := "GHSA-" + strings.Join([]string{"2c3f", "4g5h", "6j7m"}, "-")
	writeRel(t, dir, "notes.txt", "upstream "+other+"\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a note")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || f.calls.Load() != 0 {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	for _, want := range []string{"of notes.txt", "--allow <GHSA-id>", "note: ", "GitHub could not be asked"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the refusal lacks %q: %q", want, stderr)
		}
	}

	code, _, stderr = reserveRun(t, dir, "land", "review", "work-gemini", "--allow", other)
	if code != 0 || f.calls.Load() != 1 {
		t.Fatalf("with --allow: exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
}

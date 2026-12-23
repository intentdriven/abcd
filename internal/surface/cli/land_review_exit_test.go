package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A failure after the material was sent exits 1, as an answer that cannot be
// used does; exit 2 stays for a refusal made before any call.
func TestLandReviewExitsOneForAFailureAfterTheSend(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	// The provider answers 500 from here on.
	f.fail.Store(true)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "500") {
		t.Fatalf("a provider failure: exit %d, stderr %q", code, stderr)
	}
	f.fail.Store(false)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = reserveRun(t, dir, "land", "review", "work-gemini", "--out", filepath.Join(blocker, "return.md"))
	if code != 1 {
		t.Fatalf("a return that cannot be written: exit %d, stderr %q", code, stderr)
	}
}

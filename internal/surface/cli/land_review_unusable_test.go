package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A paid answer that is not a usable return is kept beside where the return
// would stand, as <name>.unusable.md, and the refusal names it; it is no
// return, so --record-review never counts it unless it is named.
func TestLandReviewKeepsAnUnusableAnswer(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "Looks fine to me.\n" })
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "not a usable return") || !strings.Contains(stderr, ".unusable.md") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	m, _ := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "reviews", "*", "*.unusable.md"))
	if len(m) != 1 {
		t.Fatalf("want one kept answer, got %v", m)
	}
	if b, _ := os.ReadFile(m[0]); !strings.Contains(string(b), "Looks fine to me.") {
		t.Fatalf("the kept answer lost the model's text:\n%s", b)
	}

	out := filepath.Join(t.TempDir(), "r.md")
	code, _, stderr = reserveRun(t, dir, "land", "review", "work-gemini", "--out", out)
	kept := strings.TrimSuffix(out, ".md") + ".unusable.md"
	if code != 1 || !strings.Contains(stderr, kept) {
		t.Fatalf("--out: exit %d, stderr %q", code, stderr)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("the answer is not kept beside --out: %v", err)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatalf("a return was written at %s", out)
	}
}

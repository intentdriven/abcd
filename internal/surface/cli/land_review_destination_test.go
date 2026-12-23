package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landreview"
)

// The answer is paid for, so a place it cannot be written is refused before
// anything is sent.
func TestLandReviewProvesTheReturnCanBeWrittenBeforeSending(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)

	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(plain, []byte("a file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", filepath.Join(plain, "r.md"))
	if code != 2 || !strings.Contains(stderr, "nothing was sent") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if n := f.calls.Load(); n != 0 {
		t.Fatalf("the provider was called %d times", n)
	}
}

// A second unusable answer beside one --out takes the next free name.
func TestLandReviewKeepsASecondUnusableAnswerBesideTheFirst(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "Looks fine to me.\n" })
	reviewHome(t, f, false)

	tmp := t.TempDir()
	first := filepath.Join(tmp, "r.unusable.md")
	if err := os.WriteFile(first, []byte("an earlier answer\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(tmp, "r-2.unusable.md")
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", filepath.Join(tmp, "r.md"))
	if code != 1 || !strings.Contains(stderr, second) {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if b, _ := os.ReadFile(second); !strings.Contains(string(b), "Looks fine to me.") {
		t.Fatalf("the second answer was not kept:\n%s", b)
	}
	if b, _ := os.ReadFile(first); string(b) != "an earlier answer\n" {
		t.Fatalf("the first answer was changed:\n%s", b)
	}
}

// A refusal names the kept answer by its own file name, which holds the
// provider's name the person typed: a part replaced is a path nobody can open.
func TestLandReviewNamesTheKeptAnswerByItsOwnName(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "Looks fine to me.\n" })
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	kept, _ := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "reviews", "feat-x", "*.unusable.md"))
	if code != 1 || len(kept) != 1 || !strings.Contains(stderr, filepath.Base(kept[0])) {
		t.Fatalf("exit %d, kept %v, stderr %q", code, kept, stderr)
	}
}

// Text abcd made stays whole, whatever was typed, a bare digit included; the
// same word outside it is still withheld, and nothing else is left behind.
func TestWithholdArgumentsAroundOwnTextKeepsThePath(t *testing.T) {
	args := []string{"land", "review", "work-gemini", "--model", "0"}
	own := "~/work/return-work-gemini-0.md"
	got := withholdAroundOwn(NewRootCommand(), args, "work-gemini failed; kept at "+own+", by work-gemini", []string{own, own})
	stand := "(argument 3, not repeated here)"
	if want := stand + " failed; kept at " + own + ", by " + stand; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// An answer over the size limit is kept, cut at the limit, and says so at its
// top.
func TestLandReviewKeepsAnOverLongAnswerCutAtTheLimit(t *testing.T) {
	dir, _ := landWorld(t)
	long := strings.Repeat("é", landreview.MaxAnswerBytes/2+100)
	f := newReviewFake(t, func() string { return long })
	reviewHome(t, f, false)

	out := filepath.Join(t.TempDir(), "r.md")
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", out)
	kept := strings.TrimSuffix(out, ".md") + ".unusable.md"
	if code != 1 || !strings.Contains(stderr, kept) {
		t.Fatalf("exit %d, stderr %.400q", code, stderr)
	}
	b, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	top := string(b[:min(len(b), 600)])
	if !strings.Contains(top, "cut there") {
		t.Fatalf("the kept answer does not say at its top that it is cut:\n%s", top)
	}
	if n := strings.Count(string(b), "é"); n != landreview.MaxAnswerBytes/2 {
		t.Fatalf("the kept answer holds %d characters, want %d", n, landreview.MaxAnswerBytes/2)
	}
}

// Where --out cannot be written after the send, the paid answer is kept in the
// local tier and the path is named.
func TestLandReviewKeepsTheAnswerInTheLocalTierWhenOutFailsLate(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	out := filepath.Join(t.TempDir(), "r.md")
	f := newReviewFake(t, func() string {
		_ = os.WriteFile(out, []byte("taken\n"), 0o600)
		return shipAnswer("SHIP", head)
	})
	reviewHome(t, f, false)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", out)
	kept, _ := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "reviews", "feat-x", "return-*.md"))
	if code != 1 || len(kept) != 1 || !strings.Contains(stderr, filepath.Base(kept[0])) {
		t.Fatalf("exit %d, kept %v, stderr %q", code, kept, stderr)
	}
	if b, _ := os.ReadFile(kept[0]); !strings.Contains(string(b), "### Verdict") {
		t.Fatalf("the kept return lost the answer:\n%s", b)
	}
	if b, _ := os.ReadFile(out); string(b) != "taken\n" {
		t.Fatalf("--out was replaced:\n%s", b)
	}
}

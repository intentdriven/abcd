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

// --record-review never counts a kept unusable answer, by its name or by what
// its first lines say, whatever verdict it states.
func TestRecordReviewRefusesAKeptUnusableAnswer(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	tmp := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	verdict := "\n### Verdict\n\n**SHIP** " + head + "\n"
	good := write("return-opus.md", "Reviewed head: "+head+"\n\nNothing found.\n"+verdict)
	for _, bad := range []string{
		write("return-work.unusable.md", "Reviewed head: "+head+"\n\nFine.\n"+verdict),
		write("return-work.md", "Reviewed head: "+head+"\n\nUnusable answer: it is cut\n\nFine.\n"+verdict),
	} {
		code, out, stderr := reserveRun(t, dir, "land", "--record-review", good, "--record-review", bad)
		if code == 0 || !strings.Contains(stderr, "kept as unusable") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", filepath.Base(bad), code, out, stderr)
		}
	}
}

// The verdict line is the last line of a usable answer.
func TestLandReviewRefusesTextAfterTheVerdictLine(t *testing.T) {
	for name, after := range map[string]string{
		"a sentence":      "One more thing to check.\n",
		"a closing fence": "\n```\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			head := headOf(t, dir)
			f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) + after })
			reviewHome(t, f, false)
			code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
			if code != 1 || !strings.Contains(stderr, "text after the verdict line") || !strings.Contains(stderr, ".unusable.md") {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
		})
	}
}

// A kept answer repaired as the refusal says keeps its header, so the model
// behind it is still named: with a return of the same model it is one reviewer
// twice.
func TestRecordReviewNamesTheModelOfARepairedAnswer(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	answer := shipAnswer("SHIP", head)
	f := newReviewFake(t, func() string { return answer })
	reviewHome(t, f, false)

	good := filepath.Join(t.TempDir(), "return-first.md")
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", good); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	answer = "Looks fine to me.\n"
	out := filepath.Join(t.TempDir(), "return-second.md")
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", out)
	if code != 1 || !strings.Contains(stderr, "remove its Unusable answer line") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	kept, err := os.ReadFile(strings.TrimSuffix(out, ".md") + ".unusable.md")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	removed := 0
	for _, line := range strings.Split(string(kept), "\n") {
		if strings.HasPrefix(line, "Unusable answer: ") {
			removed++
			continue
		}
		lines = append(lines, line)
	}
	if removed != 1 {
		t.Fatalf("the kept answer has %d label lines:\n%s", removed, kept)
	}
	repaired := strings.Join(lines, "\n") + "\n### Verdict\n\n**SHIP** " + head + "\n"
	if err := os.WriteFile(out, []byte(repaired), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := reserveRun(t, dir, "land", "--record-review", good, "--record-review", out)
	if code == 0 || !strings.Contains(stderr, "name the same model") {
		t.Fatalf("record-review: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

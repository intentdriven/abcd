package landing

import (
	"strings"
	"testing"
)

// fillBrief fills a review brief as a reviewer would: its findings, and the
// verdict word in place of the choice.
func fillBrief(t *testing.T, brief, findings, verdict string) string {
	t.Helper()
	if !strings.Contains(brief, briefFindings) || !strings.Contains(brief, briefVerdict) {
		t.Fatalf("the brief leaves no findings or verdict to fill:\n%s", brief)
	}
	return strings.Replace(strings.Replace(brief, briefFindings, findings, 1), briefVerdict, verdict, 1)
}

// A brief filled in with a passing verdict is a return --record-review records: the
// brief is the shape the reading holds a return to, for a full pair and a delta.
func TestAReviewBriefFilledInWithAShipVerdictIsRecorded(t *testing.T) {
	t.Run("a full pair", func(t *testing.T) {
		w := newDeltaWorld(t)
		head := w.fix()
		brief, err := ReviewBrief(w.repo.Root(), head, "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(brief, reviewedHeadLabel+head+"\n") {
			t.Fatalf("the brief does not open naming the head:\n%s", brief)
		}
		returns := []ReviewReturn{
			{Name: "ruthless.md", Text: fillBrief(t, brief, "Nothing survived.", "SHIP")},
			{Name: "security.md", Text: fillBrief(t, brief, "No finding.", "APPROVE")},
		}
		if _, err := recordReview(w.repo.Root(), head, returns); err != nil {
			t.Fatalf("a filled brief was refused: %v\n%s", err, returns[0].Text)
		}
	})
	t.Run("a delta", func(t *testing.T) {
		w := newDeltaWorld(t)
		head := w.fix()
		brief, err := ReviewBrief(w.repo.Root(), head, w.base)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(brief, reviewedDeltaLabel+w.base+".."+head+"\n") || strings.Contains(brief, reviewedHeadLabel) {
			t.Fatalf("the brief does not open naming the delta alone:\n%s", brief)
		}
		returns := []ReviewReturn{
			{Name: "ruthless.md", Text: fillBrief(t, brief, "Nothing survived.", "SHIP")},
			{Name: "security.md", Text: fillBrief(t, brief, "No finding.", "APPROVE")},
		}
		if _, err := recordDeltaReview(w.repo.Root(), head, w.base, returns); err != nil {
			t.Fatalf("a filled delta brief was refused: %v\n%s", err, returns[0].Text)
		}
	})
}

// A brief left unfilled states no verdict, so it records nothing, and a brief
// filled with a verdict that does not pass is refused naming it.
func TestAReviewBriefLeftUnfilledOrFailingIsRefused(t *testing.T) {
	w := newDeltaWorld(t)
	head := w.fix()
	brief, err := ReviewBrief(w.repo.Root(), head, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadVerdict(brief, head); err == nil {
		t.Fatal("an unfilled brief states a verdict")
	}
	for _, word := range knownVerdicts {
		if !strings.Contains(brief, word) {
			t.Errorf("the brief does not offer the verdict %s", word)
		}
	}
	returns := []ReviewReturn{
		{Name: "ruthless.md", Text: fillBrief(t, brief, "A major finding.", "FIX FIRST")},
		{Name: "security.md", Text: fillBrief(t, brief, "No finding.", "APPROVE")},
	}
	if _, err := recordReview(w.repo.Root(), head, returns); err == nil || !strings.Contains(err.Error(), "FIX FIRST") {
		t.Fatalf("err = %v; want a refusal naming FIX FIRST", err)
	}
}

// The verdict heading a brief writes is one the reading reads.
func TestAReviewBriefsHeadingIsTheOneRead(t *testing.T) {
	if !verdictHeading.MatchString(verdictHeadingLine) {
		t.Fatalf("%q is not a heading the reading takes", verdictHeadingLine)
	}
}

// A brief names commits the repository holds, by their full names, and a head
// resting on itself is refused.
func TestAReviewBriefRefusesWhatItCannotName(t *testing.T) {
	w := newDeltaWorld(t)
	head := w.fix()
	for name, c := range map[string]struct{ head, base, want string }{
		"an abbreviated head":     {head[:12], "", "full object name"},
		"a head it does not hold": {strings.Repeat("ab", 20), "", "not a commit"},
		"an abbreviated base":     {head, w.base[:12], "full object name"},
		"a base it does not hold": {head, strings.Repeat("ab", 20), "not a commit"},
		"a head on itself":        {head, head, restsOnItself},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ReviewBrief(w.repo.Root(), c.head, c.base); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v; want %q", err, c.want)
			}
		})
	}
}

// A delta brief is not printed for a change --record-review would refuse for
// its path: the form is refused in the recording's own words, naming the full
// pair (iss-2612250053461569).
func TestAReviewBriefIsNotPrintedForADeltaPathItDoesNotCover(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for name, path := range map[string]string{
		"a decision": ".abcd/work/decisions/dcn-1-x.md",
		"a spec":     ".abcd/development/specs/open/spc-1-x.md",
		"an issue":   ".abcd/work/issues/open/iss-3-x.md",
	} {
		t.Run(name, func(t *testing.T) {
			w := newDeltaWorld(t)
			w.repo.Write(path, "a record\n")
			w.repo.Commit("a record")
			w.fix() // a covered change on top does not hide the one beneath it
			head := w.head()
			_, recorded := recordDeltaReview(w.repo.Root(), head, w.base, deltaPair(w.base, head))
			if recorded == nil || !strings.Contains(recorded.Error(), "outside what a delta review covers") {
				t.Fatalf("the recording = %v; want the path refused", recorded)
			}
			brief, err := ReviewBrief(w.repo.Root(), head, w.base)
			if err == nil || err.Error() != recorded.Error() {
				t.Fatalf("ReviewBrief = %q, %v; want the recording's refusal %q", brief, err, recorded)
			}
			if !strings.Contains(err.Error(), "full review pair") {
				t.Fatalf("the refusal %q does not name the full pair", err)
			}
			if _, err := ReviewBrief(w.repo.Root(), head, ""); err != nil {
				t.Fatalf("the full pair's brief was refused: %v", err)
			}
		})
	}
}

// A delta brief is not printed where the recording would refuse the delta for
// what the change does to a covered file, or for a base with no full pair, in
// the recording's own words (iss-2612250053461569).
func TestAReviewBriefIsNotPrintedForADeltaTheRecordingRefuses(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for name, c := range map[string]struct {
		build func(w *deltaWorld) (base, head string)
		says  string
	}{
		"an added file": {func(w *deltaWorld) (string, string) {
			w.repo.Write("docs/how-to/new.md", "new\n")
			w.repo.Commit("a new page")
			return w.base, w.head()
		}, "docs/how-to/new.md"},
		"a base with no full pair": {func(w *deltaWorld) (string, string) {
			base := w.fix()
			w.fixLines(20, 1)
			return base, w.head()
		}, "no full review pair recorded"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newDeltaWorld(t)
			base, head := c.build(w)
			_, recorded := recordDeltaReview(w.repo.Root(), head, base, deltaPair(base, head))
			if recorded == nil || !strings.Contains(recorded.Error(), c.says) {
				t.Fatalf("the recording = %v; want a refusal saying %q", recorded, c.says)
			}
			brief, err := ReviewBrief(w.repo.Root(), head, base)
			if err == nil || err.Error() != recorded.Error() {
				t.Fatalf("ReviewBrief = %q, %v; want the recording's refusal %q", brief, err, recorded)
			}
		})
	}
}

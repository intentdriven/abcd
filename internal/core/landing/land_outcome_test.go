package landing

import (
	"strings"
	"testing"
)

// After arming, land says what the forge did with the pull request: merged it
// already, holds it armed, or neither (iss-2612231314447367). The forge client
// merges at once a pull request that can merge now.

const (
	viewArmed  = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"BLOCKED","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":{"mergeMethod":"MERGE"},"headRefOid":"@HEAD@"}`
	viewMerged = `{"state":"MERGED","mergeable":"UNKNOWN","mergeStateStatus":"UNKNOWN","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":null,"headRefOid":"@HEAD@"}`
)

const viewUnstable = `{"state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"UNSTABLE","isInMergeQueue":false,"mergeQueueEntry":null,"autoMergeRequest":null,"headRefOid":"@HEAD@"}`

// wantSays asserts note says each of says.
func wantSays(t *testing.T, note string, says ...string) {
	t.Helper()
	for _, w := range says {
		if !strings.Contains(note, w) {
			t.Errorf("enqueue note %q does not say %q", note, w)
		}
	}
}

// noStateAs is view with its state taken out.
func noStateAs(view string) string { return strings.Replace(view, `"state":"OPEN",`, "", 1) }

func TestAfterArmingLandSaysWhatTheForgeDid(t *testing.T) {
	for _, c := range []struct {
		name, ruleset, after string
		says, not            []string
	}{
		{"merged at once", noQueueRuleset, viewMerged, []string{"the forge merged it into main at once", "no check the forge lists is required"}, []string{"once its required checks pass", "nothing was merged"}},
		{"armed", noQueueRuleset, viewArmed, []string{"the forge merges it once its required checks pass"}, []string{"at once"}},
		{"neither", noQueueRuleset, viewUnstable, []string{"no merge and no arming", "at present", "gh pr view 7"}, []string{"once its required checks pass", "nothing was merged"}},
		{"a queue the mirror does not show", noQueueRuleset, viewQueued, []string{"a merge queue the ruleset mirror", "does not show"}, []string{"once its required checks pass"}},
		{"merged through a queue", queueRuleset, viewMerged, []string{"the forge merged it into main at once"}, []string{"not in the merge queue yet"}},
		{"armed, not yet in the queue", queueRuleset, viewArmed, []string{"auto-merge armed through main's merge queue", "it is not in the merge queue yet"}, []string{"no merge and no arming"}},
		{"neither, with a queue", queueRuleset, viewUnstable, []string{"no merge and no arming", "at present", "gh pr view 7"}, []string{"auto-merge armed", "not in the merge queue yet"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.ruleset)
			f.forge.prs = f.prFor(f.head())
			f.forge.views = []string{viewUnstable, c.after}
			res, err := f.land(f.options())
			if err != nil {
				t.Fatal(err)
			}
			s := step(t, res, "enqueue")
			if f.forge.called("pr", "merge", "7", "--auto", "--merge") != 1 || s.Status != StatusDone {
				t.Fatalf("enqueue step %+v, calls %v: want one arming", s, f.forge.calls)
			}
			wantSays(t, s.Note, c.says...)
			for _, w := range c.not {
				if strings.Contains(s.Note, w) {
					t.Errorf("enqueue note %q says %q", s.Note, w)
				}
			}
		})
	}
}

// After the one toggle of an arming that sat CLEAN outside the queue, the
// note says what the forge reports then.
func TestAfterAToggleLandSaysWhatTheForgeDid(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	old := strings.Replace(viewCleanUn, `{"mergeMethod":"MERGE"}`, `{"mergeMethod":"MERGE","enabledAt":"2026-10-15T09:00:00Z","enabledBy":{"login":"alice"}}`, 1)
	for _, c := range []struct {
		name, after string
		says        []string
	}{
		{"merged", viewMerged, []string{"toggled once", "the forge merged it into main at once", "was armed"}},
		{"neither", viewUnstable, []string{"toggled once", "no merge and no arming", "was armed"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			at(t, "12:00:00")
			f := newFixture(t, queueRuleset)
			f.forge.prs = f.prFor(f.head())
			f.forge.views = []string{old, c.after}
			res, err := f.land(f.options())
			if err != nil {
				t.Fatal(err)
			}
			if f.forge.called("pr", "merge", "7", "--disable-auto") != 1 {
				t.Fatalf("forge calls %v: want one toggle", f.forge.calls)
			}
			s := step(t, res, "enqueue")
			wantSays(t, s.Note, c.says...)
			for _, w := range []string{"is already armed", "not in the merge queue yet"} {
				if strings.Contains(s.Note, w) {
					t.Errorf("enqueue note %q says %q", s.Note, w)
				}
			}
		})
	}
}

// A required check is listed, so the note does not say that none held it.
func TestAMergeAtOncePastARequiredCheckDoesNotCallNoneRequired(t *testing.T) {
	f := newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	merged := strings.Replace(viewMerged, `"headRefOid"`, `"statusCheckRollup":{"state":"SUCCESS","contexts":{"pageInfo":{"hasNextPage":false},"nodes":[{"name":"check","status":"COMPLETED","conclusion":"SUCCESS","isRequired":true}]}},"headRefOid"`, 1)
	f.forge.views = []string{viewUnstable, merged}
	res, err := f.land(f.options())
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, res, "enqueue")
	wantSays(t, s.Note, "the forge merged it into main at once")
	if strings.Contains(s.Note, "required, so none") {
		t.Fatalf("enqueue note %q: a required check is listed", s.Note)
	}
}

// An answer with no state is refused, before the arming and after it, and is
// never read as an open pull request.
func TestAStateAnswerWithNoStateIsRefused(t *testing.T) {
	f := newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{noStateAs(viewUnstable)}
	_, err := f.land(f.options())
	wantRefusal(t, err, "gives no state")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("forge calls %v, want nothing armed", f.forge.calls)
	}

	f = newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewUnstable, noStateAs(viewArmed)}
	_, err = f.land(f.options())
	wantRefusal(t, err, "gives no state")
	wantRefusal(t, err, "gh pr view 7")
}

// A pull request the forge reports merged or closed before the arming is said,
// and nothing is armed.
func TestAPullRequestNoLongerOpenIsNotArmed(t *testing.T) {
	for view, says := range map[string]string{
		viewMerged: "already merged",
		strings.Replace(viewMerged, `"MERGED"`, `"CLOSED"`, 1): "closed",
	} {
		f := newFixture(t, noQueueRuleset)
		f.forge.prs = f.prFor(f.head())
		f.forge.views = []string{view}
		res, err := f.land(f.options())
		if err != nil {
			t.Fatal(err)
		}
		if f.forge.called("pr", "merge") != 0 {
			t.Fatalf("forge calls %v, want nothing armed", f.forge.calls)
		}
		wantSays(t, step(t, res, "enqueue").Note, says)
	}
}

// Once land has asked for an arming, a failed read of the state cannot tell
// what happened, so the refusal must not claim that no arming was made.
func TestAReadThatFailsAfterTheArmingDoesNotSayNothingWasArmed(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	answer := func(view string) string {
		return `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":` + view + `}}}`
	}
	withErrors := `{"data":{"repository":{"pullRequest":null}},"errors":[{"message":"boom"}]}`
	sat := strings.Replace(viewCleanUn, `{"mergeMethod":"MERGE"}`, `{"mergeMethod":"MERGE","enabledAt":"2026-10-15T09:00:00Z","enabledBy":{"login":"alice"}}`, 1)
	for _, c := range []struct{ name, ruleset, before, after string }{
		{"errors", noQueueRuleset, viewUnstable, withErrors},
		{"errors, with a queue", queueRuleset, viewUnstable, withErrors},
		{"the forge client fails", noQueueRuleset, viewUnstable, "!gh: timed out"},
		{"no parse", noQueueRuleset, viewUnstable, "<html>"},
		{"no pull request", noQueueRuleset, viewUnstable, `{"data":{"repository":{"pullRequest":null}}}`},
		{"after a toggle", queueRuleset, sat, withErrors},
	} {
		t.Run(c.name, func(t *testing.T) {
			at(t, "12:00:00")
			f := newFixture(t, c.ruleset)
			f.forge.prs = f.prFor(f.head())
			f.forge.answers = []string{answer(c.before), c.after}
			_, err := f.land(f.options())
			if f.forge.called("pr", "merge", "7", "--auto") != 1 {
				t.Fatalf("forge calls %v: want one arming asked for", f.forge.calls)
			}
			wantRefusal(t, err, "may now be armed or merged")
			wantRefusal(t, err, "gh pr view 7")
			if strings.Contains(err.Error(), "nothing was armed") {
				t.Fatalf("refusal %q says nothing was armed after land asked for the arming", err)
			}
		})
	}
	// The same bad answer ahead of any arming may still report none made.
	f := newFixture(t, noQueueRuleset)
	f.forge.prs = f.prFor(f.head())
	f.forge.answers = []string{withErrors}
	_, err := f.land(f.options())
	wantRefusal(t, err, "so nothing was armed")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("forge calls %v, want nothing armed", f.forge.calls)
	}
}

// A failed arming command does not prove that no arming happened. Land reads
// the state again, and claims that much only for a pull request that is still
// open and unarmed.
func TestAFailedArmingSaysNothingWasArmedOnlyWhereTheForgeShowsSo(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	closed := strings.Replace(viewMerged, `"MERGED"`, `"CLOSED"`, 1)
	for _, c := range []struct {
		name, ruleset, after string
		says                 []string
	}{
		{"merged", noQueueRuleset, viewMerged, []string{"the forge merged it into main at once"}},
		{"armed", noQueueRuleset, viewArmed, []string{"the forge merges it once its required checks pass"}},
		{"queued", queueRuleset, viewQueued, []string{"it is in the merge queue"}},
		{"closed", noQueueRuleset, closed, []string{"no merge and no arming"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.ruleset)
			f.forge.prs = f.prFor(f.head())
			f.forge.views = []string{viewUnstable, c.after}
			f.forge.failArm = 1
			res, err := f.land(f.options())
			if err != nil {
				t.Fatal(err)
			}
			s := step(t, res, "enqueue")
			wantSays(t, s.Note, c.says...)
			if strings.Contains(s.Note, "nothing was armed") {
				t.Fatalf("enqueue note %q says nothing was armed", s.Note)
			}
		})
	}
	// Where the read after it fails, what became of the arming is not known.
	t.Run("unread", func(t *testing.T) {
		f := newFixture(t, noQueueRuleset)
		f.forge.prs = f.prFor(f.head())
		f.forge.answers = []string{`{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":` + viewUnstable + `}}}`, "!gh: timed out"}
		f.forge.failArm = 1
		_, err := f.land(f.options())
		wantRefusal(t, err, "may now be armed or merged")
		wantRefusal(t, err, "gh pr view 7")
		if strings.Contains(err.Error(), "nothing was armed") {
			t.Fatalf("refusal %q says nothing was armed", err)
		}
	})
}

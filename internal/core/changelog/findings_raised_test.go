package changelog

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// findings_raised_test.go: which of the records the anchor already knew are the
// standing backlog (iss-2612251647043819). Only one that stood open there with a
// grade that already held a cut is.

const found = "iss-2-found.md"

// anchoredRepo is findingsRepo with a second anchor, v0.2.0, at which iss-2 sits
// in dir under severity.
func anchoredRepo(t *testing.T, dir, severity string) *fixtureRepo {
	t.Helper()
	r := findingsRepo(t)
	r.issue(dir+found, "iss-2", severity)
	r.commit("record iss-2 before the anchor")
	r.git("tag", "v0.2.0")
	return r
}

// cutHolds asks CutHold about iss-2 as the working tree holds it.
func cutHolds(t *testing.T, r *fixtureRepo, severity string) bool {
	t.Helper()
	h, err := NewCutHold(context.Background(), r.root)
	if err != nil {
		t.Fatalf("NewCutHold: %v", err)
	}
	return h.Holds(openDir+found, "---\nid: \"iss-2\"\nseverity: \""+severity+"\"\n---\n")
}

// assertHoldsFor requires a refusal naming iss-2 alone, with note on its line.
func assertHoldsFor(t *testing.T, r *fixtureRepo, note string) {
	t.Helper()
	g, err := GuardFindings(r.root, "v0.2.0")
	if err != nil {
		t.Fatalf("GuardFindings: %v", err)
	}
	if g.Status != FindingGuardFailed || !slices.Equal(findingIDs(g.Unfixed), []string{"iss-2"}) {
		t.Fatalf("status = %q, unfixed = %v, want the cut held for iss-2 alone", g.Status, findingIDs(g.Unfixed))
	}
	if !strings.Contains(g.Reason, openDir+found+" ("+note+")") {
		t.Errorf("the refusal does not say %q of iss-2:\n%s", note, g.Reason)
	}
	if strings.Contains(g.Reason, "captured during this cycle") {
		t.Errorf("the refusal says every record was captured this cycle:\n%s", g.Reason)
	}
}

func TestAGradeRaisedSinceTheAnchorHoldsTheRelease(t *testing.T) {
	for _, tc := range []struct{ from, to string }{
		{"minor", "major"},
		{"minor", "critical"},
		{"nitpick", "major"},
		{"major", "critical"},
	} {
		t.Run(tc.from+" to "+tc.to, func(t *testing.T) {
			r := anchoredRepo(t, openDir, tc.from)
			r.issue(openDir+found, "iss-2", tc.to)
			r.commit("raise the grade")

			assertHoldsFor(t, r, "raised from "+tc.from+" since v0.2.0")
			if !cutHolds(t, r, tc.to) {
				t.Errorf("CutHold does not hold the record the guard holds")
			}
		})
	}
}

func TestAFindingReopenedSinceTheAnchorHoldsTheRelease(t *testing.T) {
	for name, dir := range map[string]string{"resolved": resolvedDir, "wontfix": wontfixDir} {
		t.Run(name, func(t *testing.T) {
			r := anchoredRepo(t, dir, "major")
			r.remove(dir + found)
			r.issue(openDir+found, "iss-2", "major")
			r.commit("reopen the finding")

			assertHoldsFor(t, r, "reopened since v0.2.0")
			if !cutHolds(t, r, "major") {
				t.Errorf("CutHold does not hold the record the guard holds")
			}
		})
	}
}

// A record that already held a cut at the anchor stays out, whatever was done to
// its text since: re-judging it would refuse every release on the backlog.
func TestAFindingThatHeldAtTheAnchorStaysStandingBacklog(t *testing.T) {
	for _, tc := range []struct{ name, then, now string }{
		{"major, body edited", "major", "major"},
		{"critical", "critical", "critical"},
		{"critical lowered to major", "critical", "major"},
		{"no grade, graded since", "", "major"},
		{"unknown grade, graded since", "showstopper", "critical"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := anchoredRepo(t, openDir, tc.then)
			r.issue(openDir+found, "iss-2", tc.now, "found_during: \"edited after the anchor\"")
			r.commit("edit the standing finding")

			g, err := GuardFindings(r.root, "v0.2.0")
			if err != nil {
				t.Fatalf("GuardFindings: %v", err)
			}
			if g.Status != FindingGuardPassed {
				t.Fatalf("status = %q, want passed\n%s", g.Status, g.Reason)
			}
			if cutHolds(t, r, tc.now) {
				t.Errorf("CutHold holds a standing backlog record")
			}
		})
	}
}

func TestARaisedFindingDeferredPastTheAnchorIsListed(t *testing.T) {
	r := anchoredRepo(t, openDir, "minor")
	r.issue(openDir+found, "iss-2", "critical",
		"deferred_after: \"v0.2.0\"",
		"deferral_reason: \"the fix waits for the next cut\"")
	r.commit("raise the grade and defer it")

	g, err := GuardFindings(r.root, "v0.2.0")
	if err != nil {
		t.Fatalf("GuardFindings: %v", err)
	}
	if g.Status != FindingGuardPassed {
		t.Fatalf("status = %q, want passed\n%s", g.Status, g.Reason)
	}
	if !slices.Equal(findingIDs(g.Waived), []string{"iss-2"}) || g.Waived[0].Reason != "the fix waits for the next cut" {
		t.Fatalf("waived = %+v, want iss-2 with its reason", g.Waived)
	}
}

// One refusal can list all three kinds, and each line says which it is.
func TestTheRefusalSaysWhyEachFindingIsListed(t *testing.T) {
	r := findingsRepo(t)
	r.issue(openDir+"iss-3-low.md", "iss-3", "minor")
	r.issue(resolvedDir+"iss-4-closed.md", "iss-4", "major")
	r.commit("the ledger as the anchor holds it")
	r.git("tag", "v0.2.0")
	r.issue(openDir+"iss-2-new.md", "iss-2", "major")
	r.issue(openDir+"iss-3-low.md", "iss-3", "major")
	r.remove(resolvedDir + "iss-4-closed.md")
	r.issue(openDir+"iss-4-closed.md", "iss-4", "major")
	r.commit("capture, raise and reopen")

	g, err := GuardFindings(r.root, "v0.2.0")
	if err != nil {
		t.Fatalf("GuardFindings: %v", err)
	}
	for _, want := range []string{
		openDir + "iss-2-new.md\n",
		openDir + "iss-3-low.md (raised from minor since v0.2.0)\n",
		openDir + "iss-4-closed.md (reopened since v0.2.0)\n",
	} {
		if !strings.Contains(g.Reason, want) {
			t.Errorf("the refusal lacks the line ending %q:\n%s", want, g.Reason)
		}
	}
	if strings.Contains(g.Reason, "iss-1") {
		t.Errorf("the refusal names the standing backlog:\n%s", g.Reason)
	}
	for _, want := range []string{"A grade lowered only to get under the cut answers nothing", "where a line stops at its path"} {
		if !strings.Contains(g.Reason, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, g.Reason)
		}
	}
}

// gitFetching runs git in dir with lazy fetching allowed, as a person's own
// shell has it.
func gitFetching(t *testing.T, dir string, args ...string) {
	t.Helper()
	var env []string
	for _, kv := range gittest.Env(t) {
		if !strings.HasPrefix(kv, "GIT_NO_LAZY_FETCH=") {
			env = append(env, kv)
		}
	}
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// A partial clone may lack the anchor's copy of a record. The error says so and
// how to fetch it, and the advice it gives clears it.
func TestABloblessCloneSaysItLacksTheRecord(t *testing.T) {
	if ok, version := gitutil.GitAtLeast(2, 44); !ok {
		t.Skipf("git %s is below the lazy-fetch floor", version)
	}
	src := findingsRepo(t)
	src.issue(openDir+"iss-1-standing.md", "iss-1", "major", "found_during: \"edited since\"")
	src.commit("edit the standing finding")
	src.git("config", "uploadpack.allowfilter", "true")

	dir := filepath.Join(t.TempDir(), "clone")
	src.git("clone", "-q", "--no-checkout", "--filter=blob:none", "file://"+src.root, dir)
	gitFetching(t, dir, "checkout", "-q", "HEAD", "--", ".")
	if out, err := gitutil.Run(dir, "cat-file", "-e", "v0.1.0:"+openDir+"iss-1-standing.md"); err == nil {
		t.Skipf("the clone holds the anchor's blob (%q), so it is not the partial clone this test needs", out)
	}

	_, guardErr := GuardFindings(dir, "v0.1.0")
	_, holdErr := NewCutHold(context.Background(), dir)
	for name, err := range map[string]error{"GuardFindings": guardErr, "NewCutHold": holdErr} {
		if err == nil || !strings.Contains(err.Error(), "does not hold the content") ||
			!strings.Contains(err.Error(), "git fetch --refetch --no-filter") || strings.Contains(err.Error(), "byte cap") {
			t.Errorf("%s: %v, want an error saying what the clone lacks and how to fetch it", name, err)
		}
	}

	gitFetching(t, dir, "fetch", "-q", "--refetch", "--no-filter")
	g, err := GuardFindings(dir, "v0.1.0")
	if err != nil || g.Status != FindingGuardPassed {
		t.Fatalf("after the fetch: %q %v", g.Status, err)
	}
}

// A record past the cap at the anchor alone: closing it clears the refusal, and
// the error says so.
func TestAnOversizedRecordAtTheAnchorClearsWhenClosed(t *testing.T) {
	r := findingsRepo(t)
	r.issue(openDir+found, "iss-2", "major", "note: \""+strings.Repeat("x", maxRecordBytes)+"\"")
	r.commit("a record past the cap")
	r.git("tag", "v0.2.0")
	r.issue(openDir+found, "iss-2", "major")
	r.commit("cut it down")

	if _, err := GuardFindings(r.root, "v0.2.0"); err == nil || !strings.Contains(err.Error(), "resolving or closing this one clears") {
		t.Fatalf("err = %v, want it to say that closing the record clears it", err)
	}
	r.remove(openDir + found)
	r.issue(resolvedDir+found, "iss-2", "major", "impact: fix")
	r.commit("resolve it")
	g, err := GuardFindings(r.root, "v0.2.0")
	if err != nil || g.Status != FindingGuardPassed {
		t.Fatalf("after closing: %q %v", g.Status, err)
	}
}

// The hold reads every open record as the release tag holds it, so closing one
// past the cap changes nothing it reads. Its refusal does not say otherwise,
// and what it does say clears it: a newer release tag.
func TestAnOversizedRecordAtTheAnchorTellsTheHoldWhatClearsIt(t *testing.T) {
	r := findingsRepo(t)
	r.issue(openDir+found, "iss-2", "major", "note: \""+strings.Repeat("x", maxRecordBytes)+"\"")
	r.commit("a record past the cap")
	r.git("tag", "v0.2.0")
	r.remove(openDir + found)
	r.issue(resolvedDir+found, "iss-2", "major", "impact: fix")
	r.commit("resolve it")

	_, err := NewCutHold(context.Background(), r.root)
	if err == nil {
		t.Fatal("the hold read a tag's tree holding a record past the cap")
	}
	if strings.Contains(err.Error(), "closing this one clears") {
		t.Errorf("the refusal says closing the record clears it, and it has been closed: %v", err)
	}
	for _, want := range []string{"nothing changed in the checkout", "a newer release tag"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}

	r.git("tag", "v0.3.0")
	if _, err := NewCutHold(context.Background(), r.root); err != nil {
		t.Fatalf("after a newer release tag: %v", err)
	}
}

// A record past the read cap is an error, never a verdict on part of it.
func TestAnOversizedOpenRecordIsAnError(t *testing.T) {
	r := findingsRepo(t)
	r.issue(openDir+found, "iss-2", "major", "note: \""+strings.Repeat("x", maxRecordBytes)+"\"")
	r.commit("a record past the cap")

	if g, err := GuardFindings(r.root, "v0.1.0"); err == nil {
		t.Fatalf("GuardFindings judged an oversized record: %q", g.Status)
	}
}

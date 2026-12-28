package capture

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/gittest"
)

// auditholds_test.go: a failed audit links only to an issue the release gate
// stops the next cut for, and an ingest that overlaps another still ends with
// the check carried by an open issue.

// assertFiledAfreshForTheGate ingests a failed re-run and requires a new major
// the gate stops for, with old declined as its duplicate.
func assertFiledAfreshForTheGate(t *testing.T, r *gittest.Repo, rcp, old string) {
	t.Helper()
	root := r.Root()
	res := ingestAs(t, root, rcp, "NOT_MET")
	major := onlyMajorCarrier(t, root)
	if major.ID == old || res.OwedIssue != major.ID || res.OwedIssueLinked {
		t.Fatalf("a failed re-run must not link to %s: %+v, open %+v", old, res, major)
	}
	assertDeclinedAs(t, root, major.ID, old)
	assertFlagCarriedBy(t, root, major.ID)
	if !strings.Contains(major.Body, "It replaces "+old) {
		t.Fatalf("%s must name %s, which it replaces:\n%s", major.ID, old, major.Body)
	}
	r.Commit("the failed re-run")
	g, err := changelog.GuardFindings(root, "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if g.Status != changelog.FindingGuardFailed || len(g.Unfixed) != 1 || g.Unfixed[0].ID != major.ID {
		t.Fatalf("the release gate must stop for %s: %+v", major.ID, g)
	}
}

// editRecord replaces old with new in the open record of id.
func editRecord(t *testing.T, root, id, old, new string) {
	t.Helper()
	for _, iss := range openIssues(t, root) {
		if iss.ID != id {
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(iss.Path))
		body, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(body, []byte(old)) {
			t.Fatalf("fixture: %s holds no %q:\n%s", id, old, body)
		}
		writeTree(t, root, iss.Path, strings.Replace(string(body), old, new, 1))
		return
	}
	t.Fatalf("fixture: %s is not open", id)
}

func TestAFailedReRunAfterTheReleaseFilesAMajorTheGateStopsFor(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	old := ingestAs(t, r.Root(), rcp, "NOT_MET").OwedIssue
	r.Commit("a failed audit")
	r.Git("tag", "v0.1.0")
	plan, err := intent.PlanVerdictIngest(context.Background(), r.Root(), auditVerdict(t, r.Root(), rcp, "NOT_MET"))
	if err != nil {
		t.Fatal(err)
	}
	if words := plan.Plan.Effects; len(words) != 2 || !strings.Contains(words[0].Effect, "file a new major issue") || words[1].Target != old {
		t.Fatalf("the plan must say what the real run does: %+v", words)
	}
	assertFiledAfreshForTheGate(t, r, rcp, old)
}

func TestAFailedAuditDoesNotLinkToADeferredIssue(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	r.Git("tag", "v0.1.0")
	old := ingestAs(t, r.Root(), rcp, "NOT_MET").OwedIssue
	editRecord(t, r.Root(), old, "severity:", "deferred_after: v0.1.0\ndeferral_reason: \"the next cut\"\nseverity:")
	r.Commit("a failed audit, deferred for this cut")
	assertFiledAfreshForTheGate(t, r, rcp, old)
}

// A carrier raised to major since the tag holds the next cut, so a failed
// re-run links to it and files no second issue.
func TestAFailedAuditLinksToABacklogMinorRaisedToMajor(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	old := ingestAs(t, r.Root(), rcp, "INCONCLUSIVE").OwedIssue
	r.Commit("an undecided audit")
	r.Git("tag", "v0.1.0")
	editRecord(t, r.Root(), old, `severity: "minor"`, `severity: "major"`)
	r.Commit("regraded by hand")
	res := ingestAs(t, r.Root(), rcp, "NOT_MET")
	open := openIssues(t, r.Root())
	if !res.OwedIssueLinked || res.OwedIssue != old || len(open) != 1 || open[0].ID != old {
		t.Fatalf("the failed re-run must link to %s and file nothing: %+v, open %+v", old, res, open)
	}
	assertFlagCarriedBy(t, r.Root(), old)
	r.Commit("the failed re-run")
	g, err := changelog.GuardFindings(r.Root(), "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if g.Status != changelog.FindingGuardFailed || len(g.Unfixed) != 1 || g.Unfixed[0].ID != old {
		t.Fatalf("the release gate must stop for %s: %+v", old, g)
	}
}

// A carrier filed since the tag holds the next cut before it is committed.
func TestAMajorNotYetCommittedStillCarriesTheNextFailure(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	r.Git("tag", "v0.1.0")
	first := ingestAs(t, r.Root(), rcp, "NOT_MET").OwedIssue
	again := ingestAs(t, r.Root(), rcp, "NOT_MET")
	if !again.OwedIssueLinked || again.OwedIssue != first || onlyMajorCarrier(t, r.Root()).ID != first {
		t.Fatalf("the second failure must link to %s and file nothing: %+v", first, again)
	}
}

// A tag whose ledger cannot be read answers nothing, so no open issue is
// linked on a guess: here the newest tag names a blob, not a tree.
func TestAnUnreadableReleaseTagRefusesAFailedReRunBeforeAnythingMoves(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	ingestAs(t, r.Root(), rcp, "NOT_MET")
	r.Commit("a failed audit")
	r.Git("tag", "v0.1.0", r.Git("rev-parse", "HEAD:"+aoShipped))
	raw := bytes.Replace(auditVerdict(t, r.Root(), rcp, "NOT_MET"),
		[]byte("judged against the delivered code"), []byte("read again"), 1)
	assertIngestMovedNothing(t, r.Root(), raw, "release tag")
}

// The read of what holds the next release ends with the ingest's context: the
// refusal leaves the failure on the open issue that carries it.
func TestAnEndedContextLeavesTheFailureOnItsIssue(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	r.Git("tag", "v0.1.0")
	first := ingestAs(t, r.Root(), rcp, "NOT_MET").OwedIssue
	raw := bytes.Replace(auditVerdict(t, r.Root(), rcp, "NOT_MET"),
		[]byte("judged against the delivered code"), []byte("read again"), 1)
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := intent.IngestVerdictBytes(ended, r.Root(), raw); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v; want the ended context", err)
	}
	if got := onlyMajorCarrier(t, r.Root()).ID; got != first {
		t.Fatalf("the failure must stay on %s, the open major is %s", first, got)
	}
	assertFlagCarriedBy(t, r.Root(), first)
}

// afterTheFirstAsk runs then once, between the first ask of the ledger for an
// owed check and the write that follows it.
func afterTheFirstAsk(t *testing.T, then func()) {
	t.Helper()
	ran := false
	intent.SetAuditLedger(func(ctx context.Context, o intent.AuditOwed) (intent.AuditFiling, error) {
		f, err := fileAuditOwed(ctx, o)
		if !ran {
			ran = true
			then()
		}
		return f, err
	}, clearAuditOwed)
	t.Cleanup(func() { intent.SetAuditLedger(fileAuditOwed, clearAuditOwed) })
}

// A files a major; B links to it and records its own verdict; A's write then
// fails. B's flag names the major, so A's undo keeps it.
func TestAFiledCarrierAnotherVerdictNamesSurvivesTheUndo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into an unwritable directory")
	}
	root, rcp := auditOwedRepo(t)
	first := auditVerdict(t, root, rcp, "NOT_MET")
	second := bytes.Replace(first, []byte("judged against the delivered code"), []byte("the second reading"), 1)
	dir := filepath.Dir(filepath.Join(root, aoShipped))
	var named string
	afterTheFirstAsk(t, func() {
		res, err := intent.IngestVerdictBytes(context.Background(), root, second)
		if err != nil {
			t.Fatalf("the second ingest: %v", err)
		}
		named = res.OwedIssue
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	})
	_, err := intent.IngestVerdictBytes(context.Background(), root, first)
	if err == nil || !strings.Contains(err.Error(), "except an issue another run's flag names") {
		t.Fatalf("the refusal must say what stays, got %v", err)
	}
	if got := onlyMajorCarrier(t, root).ID; got != named {
		t.Fatalf("the recorded verdict names %s, the open major is %s", named, got)
	}
	assertFlagCarriedBy(t, root, named)
}

// A files a major; a passing ingest resolves it and records; A's write must not
// then name a resolved issue as the carrier.
func TestAFailureWhoseCarrierAPassResolvedIsFiledAgain(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	failed := auditVerdict(t, root, rcp, "NOT_MET")
	passed := auditVerdict(t, root, rcp, "MET")
	var resolved []Issue
	afterTheFirstAsk(t, func() {
		if _, err := intent.IngestVerdictBytes(context.Background(), root, passed); err != nil {
			t.Fatalf("the passing ingest: %v", err)
		}
		l, err := List(ListRequest{RepoRoot: root, State: StateResolved})
		if err != nil {
			t.Fatal(err)
		}
		resolved = l.Issues
	})
	res, err := intent.IngestVerdictBytes(context.Background(), root, failed)
	if err != nil {
		t.Fatalf("the failing ingest: %v", err)
	}
	if len(resolved) != 1 {
		t.Fatalf("fixture: the pass must resolve the first carrier, resolved %+v", resolved)
	}
	major := onlyMajorCarrier(t, root)
	if major.ID == resolved[0].ID || res.OwedIssue != major.ID {
		t.Fatalf("the failure must be carried by an open issue: %+v, open %s, resolved %s", res, major.ID, resolved[0].ID)
	}
	assertFlagCarriedBy(t, root, major.ID)
}

// A critical issue the gate passes over is replaced by one of its own grade.
func TestAReplacementKeepsTheHighestGradeItReplaces(t *testing.T) {
	r, rcp := auditOwedGitRepo(t)
	const old = "iss-2609010000000001"
	plantCarrier(t, r.Root(), rcp, old, SeverityCritical)
	r.Commit("a critical carrier")
	r.Git("tag", "v0.1.0")
	res := ingestAs(t, r.Root(), rcp, "NOT_MET")
	open := openIssues(t, r.Root())
	if len(open) != 1 || open[0].ID != res.OwedIssue || open[0].ID == old || open[0].Severity != SeverityCritical ||
		!strings.Contains(open[0].Body, "It replaces "+old) {
		t.Fatalf("want one new critical naming %s, found %+v", old, open)
	}
}

// A deferral naming a release this clone does not hold says the clone's newest
// tag may not be the newest release, so what holds cannot be judged.
func TestACarrierDeferredPastATagThisCloneLacksRefusesAFailedReRun(t *testing.T) {
	for _, tc := range []struct{ name, local, deferred string }{
		{"the newest tag is missing", "v0.1.0", "v0.2.0"},
		{"no tag was fetched", "", "v0.1.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, rcp := auditOwedGitRepo(t)
			if tc.local != "" {
				r.Git("tag", tc.local)
			}
			old := ingestAs(t, r.Root(), rcp, "NOT_MET").OwedIssue
			editRecord(t, r.Root(), old, "severity:", "deferred_after: "+tc.deferred+"\ndeferral_reason: \"a later cut\"\nseverity:")
			r.Commit("a failed audit, deferred")
			raw := bytes.Replace(auditVerdict(t, r.Root(), rcp, "NOT_MET"),
				[]byte("judged against the delivered code"), []byte("read again"), 1)
			assertIngestMovedNothing(t, r.Root(), raw, "git fetch --tags")
		})
	}
}

// afterTheFirstClear runs then once, between a passing verdict's first ask of
// the ledger and the write that follows it.
func afterTheFirstClear(t *testing.T, then func()) {
	t.Helper()
	ran := false
	intent.SetAuditLedger(fileAuditOwed, func(c intent.AuditCleared) (func() error, error) {
		undo, err := clearAuditOwed(c)
		if !ran {
			ran = true
			then()
		}
		return undo, err
	})
	t.Cleanup(func() { intent.SetAuditLedger(fileAuditOwed, clearAuditOwed) })
}

// A pass resolves the carrier; a failure files another and records before the
// pass writes. The pass writes last, so it must not call that one resolved
// while it is open.
func TestAPassOverAFailureRecordedMeanwhileLeavesNoCarrierOpen(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	first := ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
	passed := auditVerdict(t, root, rcp, "MET")
	failed := auditVerdict(t, root, rcp, "NOT_MET")
	var second string
	afterTheFirstClear(t, func() {
		res, err := intent.IngestVerdictBytes(context.Background(), root, failed)
		if err != nil {
			t.Fatalf("the failing ingest: %v", err)
		}
		second = res.OwedIssue
	})
	res, err := intent.IngestVerdictBytes(context.Background(), root, passed)
	if err != nil {
		t.Fatalf("the passing ingest: %v", err)
	}
	if second == "" || second == first {
		t.Fatalf("fixture: the failure must file its own carrier, got %q after %q", second, first)
	}
	body, err := os.ReadFile(filepath.Join(root, aoShipped))
	if err != nil {
		t.Fatal(err)
	}
	if open := openIssues(t, root); len(open) != 0 || res.FlagCleared != second ||
		strings.Contains(string(body), "Audit owed (receipt") || !strings.Contains(string(body), "and "+second+" is resolved.") {
		t.Fatalf("a pass must record %s resolved only once it is: %+v, open %+v\n%s", second, res, open, body)
	}
}

// Two passes overlap and the first one's write fails: the second recorded the
// carrier resolved, so putting the first back does not reopen it.
func TestAFailedPassDoesNotReopenWhatAnotherPassRecorded(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into an unwritable directory")
	}
	root, rcp := auditOwedRepo(t)
	ingestAs(t, root, rcp, "INCONCLUSIVE")
	first := auditVerdict(t, root, rcp, "MET")
	second := bytes.Replace(first, []byte("judged against the delivered code"), []byte("the second reading"), 1)
	dir := filepath.Dir(filepath.Join(root, aoShipped))
	afterTheFirstClear(t, func() {
		if _, err := intent.IngestVerdictBytes(context.Background(), root, second); err != nil {
			t.Fatalf("the second pass: %v", err)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	})
	_, err := intent.IngestVerdictBytes(context.Background(), root, first)
	if err == nil || !strings.Contains(err.Error(), "another run cleared") {
		t.Fatalf("the refusal must say what stays, got %v", err)
	}
	if open := openIssues(t, root); len(open) != 0 {
		t.Fatalf("the carrier the second pass recorded resolved must stay so, open %+v", open)
	}
}

// The declined issue is gone when the write fails, so nothing can be reopened:
// the filed one stays, and the check is still carried.
func TestTheFiledCarrierStaysWhereTheDeclinedOneCannotBeReopened(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into an unwritable directory")
	}
	root, rcp := auditOwedRepo(t)
	minor := ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
	dir := filepath.Dir(filepath.Join(root, aoShipped))
	afterTheFirstAsk(t, func() {
		gone, err := filepath.Glob(filepath.Join(root, ".abcd", "work", "issues", "wontfix", minor+"-*.md"))
		if err != nil || len(gone) != 1 {
			t.Fatalf("fixture: want the declined record, found %v (%v)", gone, err)
		}
		if err := os.Remove(gone[0]); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	})
	_, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET"))
	if err == nil || !strings.Contains(err.Error(), "could not all be put back") {
		t.Fatalf("the refusal must say the ledger was not put back, got %v", err)
	}
	onlyMajorCarrier(t, root)
}

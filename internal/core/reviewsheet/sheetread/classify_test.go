package sheetread

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
)

// kind is the checks of one kind a landed change carries.
func kind(l Landed, k string) []Check {
	var out []Check
	for _, c := range l.Checks {
		if c.Kind == k {
			out = append(out, c)
		}
	}
	return out
}

// oneCI is the single CI check of a landing, failing the test for any other
// number.
func oneCI(t *testing.T, l Landed) Check {
	t.Helper()
	cs := kind(l, KindCI)
	if len(cs) != 1 {
		t.Fatalf("want one CI check, got %+v", l.Checks)
	}
	return cs[0]
}

// passedAt makes a loop lane whose first round passed head a, with a CI run of
// "ci" that failed on it at +1m.
func passedAt(t *testing.T, branch string) (*fx, string) {
	f := newFx(t)
	f.start(branch)
	a := f.commit("a.go", "feat: a")
	f.loopRound(branch, 1, a, first, true, pass())
	return f, a
}

func finish(f *fx, branch string, pr int, tip string) landings.Row {
	m := f.land(pr, branch)
	f.merged(pr, branch, tip, m, 30*time.Minute)
	return f.row(m, pr)
}

func TestACuringFixThatTouchedTheChargedRangeIsAConfirmedEscape(t *testing.T) {
	f, a := passedAt(t, "b1")
	f.addRun("b1", "ci", a, "failure", time.Minute)
	b := f.commit("a.go", "fix: a again")
	f.loopRound("b1", 2, b, reviewsheet.CauseFix, true, pass())
	f.addRun("b1", "ci", b, "success", 2*time.Minute)
	l := f.join(finish(f, "b1", 1, b)).Landings[0]
	c := oneCI(t, l)
	if c.Class != ClassConfirmed || c.Round != "1" || c.Cure != b || c.Head != a {
		t.Fatalf("check %+v", c)
	}
	if l.FullRounds != 2 {
		t.Fatalf("two full rounds passed, read %d", l.FullRounds)
	}
	// and the round that cured it reads as the fix of a failed CI run
	if l.Sheet.Rounds[1].CauseShown != reviewsheet.CauseCIFix || l.Sheet.Rounds[1].Cause != reviewsheet.CauseFix {
		t.Fatalf("round 2 shows %q over %q", l.Sheet.Rounds[1].CauseShown, l.Sheet.Rounds[1].Cause)
	}
	if l.Rounds.Fix != 0 {
		t.Fatalf("a round that cured a failed CI run is not a fix of the last round's findings: %d", l.Rounds.Fix)
	}
}

func TestAFixInTwoCommitsIsRead(t *testing.T) {
	f, a := passedAt(t, "b2")
	f.addRun("b2", "ci", a, "failure", time.Minute)
	f.commit("other.go", "chore: unrelated")
	b := f.commit("a.go", "fix: a")
	f.addRun("b2", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b2", 1, b)).Landings[0])
	if c.Class != ClassConfirmed {
		t.Fatalf("a cure spread over two commits, one touching the range: %+v", c)
	}
}

func TestAFixElsewhereIsUnattributed(t *testing.T) {
	f, a := passedAt(t, "b3")
	f.addRun("b3", "ci", a, "failure", time.Minute)
	b := f.commit("elsewhere.go", "fix: ci config")
	f.addRun("b3", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b3", 1, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyElsewhere {
		t.Fatalf("%+v", c)
	}
}

func TestAFailureOnARecordsCommitIsChargedToTheLastFullRound(t *testing.T) {
	// cured in a file the round read: confirmed
	f, a := passedAt(t, "b4")
	rec := f.recordsCommit()
	f.addRun("b4", "ci", rec, "failure", time.Minute)
	b := f.commit("a.go", "fix: a")
	f.loopRound("b4", 2, b, reviewsheet.CauseFix, true, pass())
	f.addRun("b4", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b4", 1, b)).Landings[0])
	if c.Class != ClassConfirmed || c.Round != "1" || c.Head != rec {
		t.Fatalf("%+v", c)
	}

	// cured only in a file the records commit brought in: no full round read it
	g, _ := passedAt(t, "b5")
	rec = g.recordsCommit()
	g.addRun("b5", "ci", rec, "failure", time.Minute)
	g.r.Write(".abcd/work/records.md", "edited\n")
	g.r.Commit("fix: records")
	b = g.head()
	g.addRun("b5", "ci", b, "success", 2*time.Minute)
	c = oneCI(t, g.join(finish(g, "b5", 1, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyElsewhere {
		t.Fatalf("a cure in what the records commit brought in: %+v", c)
	}
	_ = a
}

func TestAFailureOnADeltaReviewedHeadIsChargedToTheLastFullRound(t *testing.T) {
	f, _ := passedAt(t, "b6")
	d := f.commit("d.go", "feat: delta")
	f.loopRound("b6", 2, d, reviewsheet.CauseDelta, false, pass())
	f.addRun("b6", "ci", d, "failure", time.Minute)
	b := f.commit("a.go", "fix: a")
	f.addRun("b6", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b6", 1, b)).Landings[0])
	if c.Class != ClassConfirmed || c.Round != "1" {
		t.Fatalf("%+v", c)
	}
	// a head above the round that no review read at all is not covered
	g, _ := passedAt(t, "b7")
	u := g.commit("u.go", "feat: unreviewed")
	g.addRun("b7", "ci", u, "failure", time.Minute)
	b = g.commit("a.go", "fix: a")
	g.addRun("b7", "ci", b, "success", 2*time.Minute)
	c = oneCI(t, g.join(finish(g, "b7", 1, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyUnreviewed {
		t.Fatalf("%+v", c)
	}
}

func TestARerunTheRebaseCureAndANotYetCuredFailureAreUnattributed(t *testing.T) {
	// a re-run of the same head passed
	f, a := passedAt(t, "b8")
	f.addRun("b8", "ci", a, "failure", time.Minute)
	f.addRun("b8", "ci", a, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b8", 1, a)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyRerun {
		t.Fatalf("%+v", c)
	}

	// nothing has cured it
	g, a := passedAt(t, "b9")
	g.addRun("b9", "ci", a, "failure", time.Minute)
	c = oneCI(t, g.join(finish(g, "b9", 1, a)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyNoCure {
		t.Fatalf("%+v", c)
	}

	// a cure on a head that does not descend from the failing one: the lane
	// holds both lines, and the fix cannot be told from what the default
	// branch carried
	h := newFx(t)
	h.start("b10")
	a = h.commit("a.go", "feat: a")
	h.loopRound("b10", 1, a, first, true, pass())
	h.r.Git("checkout", "-q", "-b", "b10-alt", "main")
	alt := h.commit("alt.go", "feat: a rebuilt")
	h.r.Git("checkout", "-q", "b10")
	h.r.Git("merge", "-q", "--no-ff", "-m", "merge the rebuilt line", alt)
	h.addRun("b10", "ci", a, "failure", time.Minute)
	h.addRun("b10", "ci", alt, "success", 2*time.Minute)
	c = oneCI(t, h.join(finish(h, "b10", 1, h.head())).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyDescend {
		t.Fatalf("%+v", c)
	}
}

func TestAChargedHeadGoneFromTheObjectStoreIsUnattributed(t *testing.T) {
	f := newFx(t)
	f.start("b11")
	a := f.commit("a.go", "feat: a")
	gone := strings.Repeat("ab", 20)
	f.loopRound("b11", 1, gone, first, true, pass())
	f.addRun("b11", "ci", a, "failure", time.Minute)
	b := f.commit("a.go", "fix: a")
	f.loopRound("b11", 2, b, fixing, true, pass())
	f.addRun("b11", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b11", 1, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyChargedGone {
		t.Fatalf("%+v", c)
	}
}

func TestACureThatMergedTheDefaultBranchInIsUnattributed(t *testing.T) {
	f, a := passedAt(t, "b12")
	f.addRun("b12", "ci", a, "failure", time.Minute)
	f.mainCommit("main.go", "feat: elsewhere on main")
	f.r.Git("checkout", "-q", "b12")
	f.r.Git("merge", "-q", "--no-ff", "-m", "Merge branch 'main' into b12", "main")
	f.commit("a.go", "fix: a")
	b := f.head()
	f.addRun("b12", "ci", b, "success", 2*time.Minute)
	c := oneCI(t, f.join(finish(f, "b12", 1, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyCureMerged {
		t.Fatalf("%+v", c)
	}
}

// baseLane is a lane reviewed at a, then a main commit arrives, then a CI run
// on a fails and a fix lands.
func TestThePullRequestRunsDerivedBaseDecidesWhetherItIsConfirmed(t *testing.T) {
	// main moves on before the lane is cut, so the base is in the lane's history
	f := newFx(t)
	f.mainCommit("m1.go", "feat: first on main (#1)")
	m1 := f.head()
	f.merged(1, "other", m1, m1, 10*time.Minute) // arrived before the run
	f.start("b13")
	a := f.commit("a.go", "feat: a")
	f.loopRound("b13", 1, a, first, true, pass())
	f.addRun("b13", "ci", a, "failure", 20*time.Minute)
	b := f.commit("a.go", "fix: a")
	f.addRun("b13", "ci", b, "success", 25*time.Minute)
	c := oneCI(t, f.join(finish(f, "b13", 2, b)).Landings[0])
	if c.Class != ClassConfirmed {
		t.Fatalf("a base inside the reviewed head's history: %+v", c)
	}

	// a commit reached main before the run but is not in the reviewed head:
	// the run tested a merge the review did not read
	g := newFx(t)
	g.start("b14")
	a = g.commit("a.go", "feat: a")
	g.loopRound("b14", 1, a, first, true, pass())
	g.mainCommit("m2.go", "feat: second on main (#3)")
	m2 := g.head()
	g.merged(3, "other", m2, m2, 10*time.Minute)
	g.addRun("b14", "ci", a, "failure", 20*time.Minute)
	g.r.Git("checkout", "-q", "b14")
	b = g.commit("a.go", "fix: a")
	g.addRun("b14", "ci", b, "success", 25*time.Minute)
	c = oneCI(t, g.join(finish(g, "b14", 4, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyBaseNotIn || c.Base != m2 {
		t.Fatalf("a base outside the reviewed head's history: %+v", c)
	}

	// the same commit arrived after the run: the run did not test it
	h := newFx(t)
	h.start("b15")
	a = h.commit("a.go", "feat: a")
	h.loopRound("b15", 1, a, first, true, pass())
	h.mainCommit("m3.go", "feat: third on main (#5)")
	m3 := h.head()
	h.merged(5, "other", m3, m3, 40*time.Minute)
	h.addRun("b15", "ci", a, "failure", 20*time.Minute)
	h.r.Git("checkout", "-q", "b15")
	b = h.commit("a.go", "fix: a")
	h.addRun("b15", "ci", b, "success", 25*time.Minute)
	c = oneCI(t, h.join(finish(h, "b15", 6, b)).Landings[0])
	if c.Class != ClassConfirmed {
		t.Fatalf("a base from before the arrival: %+v", c)
	}

	// a direct push, whose arrival the forge does not give, needs an arrival
	// that is not known
	k := newFx(t)
	k.start("b16")
	a = k.commit("a.go", "feat: a")
	k.loopRound("b16", 1, a, first, true, pass())
	k.mainCommit("m4.go", "chore: pushed straight to main")
	k.addRun("b16", "ci", a, "failure", 20*time.Minute)
	k.r.Git("checkout", "-q", "b16")
	b = k.commit("a.go", "fix: a")
	k.addRun("b16", "ci", b, "success", 25*time.Minute)
	c = oneCI(t, k.join(finish(k, "b16", 7, b)).Landings[0])
	if c.Class != ClassUnattributed || c.Why != whyBaseUnknown {
		t.Fatalf("a direct push: %+v", c)
	}
}

func TestAMergeGroupFailureAndACapLandedLaneAreUnattributed(t *testing.T) {
	f, a := passedAt(t, "b17")
	b := f.commit("a.go", "fix: a")
	f.addRun("b17", "ci", a, "failure", time.Minute)
	f.addRun("b17", "ci", b, "success", 2*time.Minute)
	f.forge.mg = []runFact{{id: 900, name: "ci", event: "merge_group", head: strings.Repeat("c", 40),
		branch: "gh-readonly-queue/main/pr-1-" + strings.Repeat("c", 40), conclusion: "failure", created: f.t0.Add(3 * time.Minute)}}
	f.event("b17", reviewsheet.RouteLoop, reviewsheet.EventInput{Name: reviewsheet.EventCapLanded, ChangedFiles: 2,
		Builder: reviewsheet.Builder{Model: "claude-sonnet-5-5", Status: reviewsheet.StatusReported}})
	l := f.join(finish(f, "b17", 1, b)).Landings[0]
	if !l.CapLanded || l.Builder.Model != "claude-sonnet-5-5" {
		t.Fatalf("%+v", l)
	}
	if c := oneCI(t, l); c.Class != ClassUnattributed || c.Why != whyCap {
		t.Fatalf("a cap-landed lane: %+v", c)
	}
	mg := kind(l, KindMergeGroup)
	if len(mg) != 1 || mg[0].Class != ClassUnattributed || mg[0].Why != whyMergeGroup {
		t.Fatalf("merge group %+v", mg)
	}
}

func TestALaneWhoseRoundsDeclareNoCauseHasItsFailuresUnattributed(t *testing.T) {
	f := newFx(t)
	f.start("b18")
	a := f.commit("a.go", "feat: a")
	f.handRound("b18", a, "", pass())
	f.addRun("b18", "ci", a, "failure", time.Minute)
	b := f.commit("a.go", "fix: a")
	f.addRun("b18", "ci", b, "success", 2*time.Minute)
	l := f.join(finish(f, "b18", 1, b)).Landings[0]
	if c := oneCI(t, l); c.Class != ClassUnattributed || c.Why != whyNoFullRound {
		t.Fatalf("%+v", c)
	}
	if l.FullRounds != 0 || l.Sheet.Rounds[0].Full || l.Sheet.Rounds[0].CauseDeclared {
		t.Fatalf("a round with no cause is a full round: %+v", l.Sheet.Rounds[0])
	}
}

func TestAnUnreadableForgeReadsUnreadNeverNone(t *testing.T) {
	f, a := passedAt(t, "b19")
	f.addRun("b19", "ci", a, "failure", time.Minute)
	row := finish(f, "b19", 1, a)
	f.forge.down = true
	l := f.join(row).Landings[0]
	if l.CIRead || l.CIWhy == "" || len(l.Checks) != 0 || l.Join != JoinMerge {
		t.Fatalf("an unreadable forge read as %+v", l)
	}
}

func TestAFailedRunNothingHasCuredIsNotKeptAndACuredOneIs(t *testing.T) {
	f, a := passedAt(t, "b20")
	f.addRun("b20", "ci", a, "failure", time.Minute)
	row := finish(f, "b20", 1, a)
	f.join(row)
	f.join(row)
	if f.forge.runCalls != 2 {
		t.Fatalf("a failed run nothing had cured was kept: %d reads of the runs", f.forge.runCalls)
	}
	g, a := passedAt(t, "b21")
	g.addRun("b21", "ci", a, "failure", time.Minute)
	b := g.commit("a.go", "fix: a")
	g.addRun("b21", "ci", b, "success", 2*time.Minute)
	row = finish(g, "b21", 1, b)
	g.join(row)
	g.join(row)
	if g.forge.runCalls != 1 {
		t.Fatalf("a settled read was asked again: %d reads of the runs", g.forge.runCalls)
	}
}

func TestSettledJudgesWhetherAFailureIsCured(t *testing.T) {
	t0 := time.Now()
	failing := landings.CIRun{Name: "ci", Status: "completed", Conclusion: "failure", Created: t0}
	cure := landings.CIRun{Name: "ci", Status: "completed", Conclusion: "success", Created: t0.Add(time.Minute)}
	other := landings.CIRun{Name: "lint", Status: "completed", Conclusion: "success", Created: t0.Add(time.Minute)}
	if settled([]landings.CIRun{failing}) || settled([]landings.CIRun{failing, other}) || !settled([]landings.CIRun{failing, cure}) {
		t.Fatal("a failure is settled only by a later pass of its own workflow")
	}
	if settled([]landings.CIRun{{Name: "ci", Status: "in_progress"}}) || !settled(nil) {
		t.Fatal("a run still going is not settled")
	}
}

func TestAFailedFullCheckIsReadFromTheLogTheSheetNames(t *testing.T) {
	log := filepath.Join(t.TempDir(), "preflight.log")
	body := "go test ./...\nFAIL\tx\nmake: *** [Makefile:212: vulncheck] Error 1\nmake: *** [Makefile:50: fmt-check] Error 2\n"
	if err := os.WriteFile(log, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	build := func(t *testing.T, branch, logPath string, fixFile string) Landed {
		f, _ := passedAt(t, branch)
		rec := f.recordsCommit()
		f.event(branch, reviewsheet.RouteLoop, reviewsheet.EventInput{Name: reviewsheet.EventFullCheckFailed, Head: rec, LogPath: logPath})
		fix := f.commit(fixFile, "fix: the full check")
		f.loopRound(branch, 2, fix, reviewsheet.CauseFullCheckFix, true, pass())
		l := f.join(finish(f, branch, 1, fix)).Landings[0]
		if l.FullCheck != "read" {
			t.Fatalf("a loop lane's full check is %q", l.FullCheck)
		}
		fc := kind(l, KindFullCheck)
		if len(fc) != 1 {
			t.Fatalf("checks %+v", l.Checks)
		}
		return l
	}
	l := build(t, "fc1", log, "a.go")
	c := kind(l, KindFullCheck)[0]
	if c.Name != "fmt-check" || c.Class != ClassConfirmed || c.Round != "1" || l.Sheet.Rounds[1].CauseShown != reviewsheet.CauseFullCheckFix {
		t.Fatalf("%+v", c)
	}
	// the cure touched only what the records commit brought in
	if c := kind(build(t, "fc2", log, ".abcd/work/records.md"), KindFullCheck)[0]; c.Class != ClassUnattributed || c.Why != whyElsewhere {
		t.Fatalf("%+v", c)
	}
	// a log that is gone, a path recorded relative to another checkout and a
	// log that names no target read the check as unknown, never guessed
	gone := filepath.Join(t.TempDir(), "preflight.log")
	empty := filepath.Join(t.TempDir(), "preflight.log")
	if err := os.WriteFile(empty, []byte("all fine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, p := range []string{gone, "preflight-fix/1/preflight.log", empty} {
		c := kind(build(t, "fcu"+string(rune('a'+i)), p, "a.go"), KindFullCheck)[0]
		if c.Name != "unknown" || c.Class != ClassConfirmed {
			t.Fatalf("log %q read as %+v", p, c)
		}
	}
}

func TestPossibleEscapesAreARevertAndALaterIssueOnATouchedLine(t *testing.T) {
	f, a := passedAt(t, "b22")
	row := finish(f, "b22", 1, a)
	row.Reverted = &landings.Revert{}
	issues := []Issue{
		{ID: "iss-1", FoundAt: "a.go:1", Captured: row.When.Add(time.Hour)},
		{ID: "iss-2", FoundAt: "a.go:99", Captured: row.When.Add(time.Hour)},
		{ID: "iss-3", FoundAt: "a.go:1", Captured: row.When.Add(time.Hour), FromReview: true},
		{ID: "iss-4", FoundAt: "a.go:1", Captured: row.When.Add(-time.Hour)},
		{ID: "iss-5", FoundAt: "untouched.go:1", Captured: row.When.Add(time.Hour)},
	}
	f.rd.Issues = func(context.Context) ([]Issue, error) { return issues, nil }
	l := f.join(row).Landings[0]
	if !l.IssuesRead || len(kind(l, KindRevert)) != 1 || kind(l, KindRevert)[0].Class != ClassPossible {
		t.Fatalf("%+v", l)
	}
	got := kind(l, KindIssue)
	if len(got) != 2 || got[0].Name != "iss-1" || got[0].Level != "line" || got[1].Name != "iss-2" || got[1].Level != "file" {
		t.Fatalf("issues %+v", got)
	}
	for _, c := range l.Checks {
		if c.Class != ClassPossible {
			t.Fatalf("a possible escape was classed %s", c.Class)
		}
	}
	// a ledger that cannot be read is said, and no issue is read
	f.rd.Issues = func(context.Context) ([]Issue, error) { return nil, errors.New("ledger down") }
	j := f.join(row)
	if j.Landings[0].IssuesRead || len(j.Notices) == 0 {
		t.Fatalf("an unreadable ledger read as %+v %q", j.Landings[0].IssuesRead, j.Notices)
	}
}

func TestStruckFindingsLeaveTheSeverityCounts(t *testing.T) {
	f := newFx(t)
	f.start("b23")
	a := f.commit("a.go", "feat: a")
	revs := []reviewsheet.Reviewer{reviewer(reviewsheet.RoleRuthless, "claude-opus-4-8", reviewsheet.VerdictFail)}
	revs[0].ID = "ruth"
	_, err := f.store.WriteRound(reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: "b23", Route: reviewsheet.RouteHand},
		Head: a, Cause: first, Reviewers: revs, Findings: []reviewsheet.Finding{
			{Reviewer: "ruth", Location: "a.go:1", Severity: reviewsheet.SeverityMajor, Disposition: reviewsheet.DispFixed, DispositionStatus: reviewsheet.StatusDeclared},
			{Reviewer: "ruth", Location: "a.go:2", Severity: reviewsheet.SeverityMajor, Disposition: reviewsheet.DispStruck, DispositionStatus: reviewsheet.StatusDeclared},
			{Reviewer: "ruth", Location: "a.go:3", Severity: reviewsheet.SeverityNote, Security: true},
		}})
	if err != nil {
		t.Fatal(err)
	}
	sheets, _, err := f.rd.readStore(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	by, sec := sheets[0].SeverityCounts()
	if by[reviewsheet.SeverityMajor] != 1 || by[reviewsheet.SeverityNote] != 1 || sec != 1 {
		t.Fatalf("counts %v security %d", by, sec)
	}
}

func TestAFullCheckLogUnderTheHomeDirectoryIsStillRead(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, "proj", "preflight-fix", "1")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "preflight.log")
	if err := os.WriteFile(log, []byte("make: *** [Makefile:50: fmt-check] Error 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, _ := passedAt(t, "fch")
	rec := f.recordsCommit()
	f.event("fch", reviewsheet.RouteLoop, reviewsheet.EventInput{Name: reviewsheet.EventFullCheckFailed, Head: rec, LogPath: log})
	fix := f.commit("a.go", "fix: the full check")
	f.loopRound("fch", 2, fix, reviewsheet.CauseFullCheckFix, true, pass())
	l := f.join(finish(f, "fch", 1, fix)).Landings[0]
	fc := kind(l, KindFullCheck)
	if len(fc) != 1 || fc[0].Name != "fmt-check" {
		t.Fatalf("a log under the home directory read as %+v", fc)
	}
	for _, ev := range l.Sheet.Events {
		if strings.Contains(ev.LogPath, home) {
			t.Fatalf("the shown log path carries the home directory: %q", ev.LogPath)
		}
	}
}

func TestACheckNameSkipsTheWrappersOfASubMake(t *testing.T) {
	write := func(body string) string {
		p := filepath.Join(t.TempDir(), "preflight.log")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// the shape a failing preflight leaves: the sub-make's lines, then the outer
	got := checkName(write("make[1]: *** [Makefile:50: fmt-check] Error 2\nmake[1]: *** [preflight-stages] Error 2\nmake: *** [preflight] Error 2\n"))
	if got != "fmt-check" {
		t.Fatalf("read %q", got)
	}
	// a records-only run's sub-make is a wrapper too
	got = checkName(write("make[1]: *** [Makefile:50: docs-lint] Error 2\nmake[1]: *** [preflight-records] Error 2\nmake: *** [preflight] Error 2\n"))
	if got != "docs-lint" {
		t.Fatalf("read %q", got)
	}
	// a log naming only the wrappers names no gate
	if got := checkName(write("make[1]: *** [preflight-stages] Error 1\nmake: *** [preflight] Error 1\n")); got != "unknown" {
		t.Fatalf("read %q", got)
	}
}

func TestAMergeGroupReadThatDidNotComeBackWholeReadsUnread(t *testing.T) {
	f, a := passedAt(t, "mgu")
	b := f.commit("a.go", "fix: a")
	f.addRun("mgu", "ci", a, "failure", time.Minute)
	f.addRun("mgu", "ci", b, "success", 2*time.Minute)
	f.forge.mgTotal = 500
	j := f.join(finish(f, "mgu", 1, b))
	l := j.Landings[0]
	if l.MergeGroupWhy == "" || len(kind(l, KindMergeGroup)) != 0 || !l.CIRead {
		t.Fatalf("an unread merge group read as %+v", l)
	}
	if !slices.ContainsFunc(j.Notices, func(n string) bool { return strings.Contains(n, "merge-group") }) {
		t.Fatalf("no notice: %q", j.Notices)
	}
}

func TestFilesAndLinesAreReadFromTheMergeBaseNotTheDefaultBranchTip(t *testing.T) {
	f, a := passedAt(t, "mb")
	f.mainCommit("z.go", "chore: z")
	row := finish(f, "mb", 1, a)
	issues := []Issue{
		{ID: "iss-1", FoundAt: "z.go:1", Captured: row.When.Add(time.Hour)},
		{ID: "iss-2", FoundAt: "a.go:1", Captured: row.When.Add(time.Hour)},
	}
	f.rd.Issues = func(context.Context) ([]Issue, error) { return issues, nil }
	got := kind(f.join(row).Landings[0], KindIssue)
	if len(got) != 1 || got[0].Name != "iss-2" {
		t.Fatalf("a file the lane never touched was listed: %+v", got)
	}
}

func TestUnreadWindowFactsAreSaid(t *testing.T) {
	f, a := passedAt(t, "wf")
	f.mainCommit("m.go", "feat: m (#9)")
	f.r.Git("checkout", "-q", "wf")
	f.addRun("wf", "ci", a, "failure", time.Minute)
	b := f.commit("a.go", "fix: a")
	f.loopRound("wf", 2, b, reviewsheet.CauseFix, true, pass())
	f.addRun("wf", "ci", b, "success", 2*time.Minute)
	f.forge.failFacts = 9
	j := f.join(finish(f, "wf", 1, b))
	if !slices.ContainsFunc(j.Notices, func(n string) bool { return strings.Contains(n, "base window") }) {
		t.Fatalf("no notice: %q", j.Notices)
	}
}

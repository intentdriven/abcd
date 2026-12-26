package sheetread

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const (
	first  = reviewsheet.CauseFirst
	fixing = reviewsheet.CauseFix
)

func TestAPassingLaneJoinsItsMergeAndARecordsCommitAboveItStillJoins(t *testing.T) {
	f := newFx(t)
	f.start("build/x")
	a := f.commit("a.go", "feat: a")
	f.loopRound("build/x", 1, a, first, true, pass())
	rec := f.recordsCommit()
	m := f.land(10, "build/x")
	f.merged(10, "build/x", rec, m, 10*time.Minute)

	j := f.join(f.row(m, 10))
	l := j.Landings[0]
	if l.Join != JoinMerge || l.Sheet == nil || len(l.Sheet.Rounds) != 1 || l.Sheet.Rounds[0].Head != a {
		t.Fatalf("the landing read as %+v", l)
	}
	if !l.Rounds.Known || l.Rounds.Count != 1 || l.Rounds.LowerBound || l.Rounds.Fix != 0 {
		t.Fatalf("rounds %+v: the records commit took no round, so the head before it is the one read", l.Rounds)
	}
	if !l.CIRead || len(l.Checks) != 0 || l.FullCheck != "read" {
		t.Fatalf("no failure was recorded: %+v", l)
	}
	if len(j.Unlanded) != 0 {
		t.Fatalf("the sheet landed but %d are listed as without a landing", len(j.Unlanded))
	}
}

func TestTheSheetOfAnEarlierChangeOnAReusedBranchNameNeverJoinsTheLater(t *testing.T) {
	f := newFx(t)
	f.start("feat")
	a := f.commit("a.go", "feat: a")
	f.loopRound("feat", 1, a, first, true, pass())
	m1 := f.land(1, "feat")
	f.merged(1, "feat", a, m1, time.Minute)

	// the same name, a second change that wrote no sheet
	f.start("feat")
	b := f.commit("b.go", "feat: b")
	m2 := f.land(2, "feat")
	f.merged(2, "feat", b, m2, 2*time.Minute)
	j := f.join(f.row(m2, 2), f.row(m1, 1))
	if j.Landings[0].Join != JoinNone || j.Landings[0].Sheet != nil {
		t.Fatalf("the first change's sheet joined the second change's landing: %+v", j.Landings[0])
	}
	if j.Landings[1].Join != JoinMerge || j.Landings[1].Sheet == nil {
		t.Fatalf("the first change's sheet lost its landing: %+v", j.Landings[1])
	}

	// a third change that does write one opens a sheet of its own
	f.start("feat")
	c := f.commit("c.go", "feat: c")
	f.loopRound("feat", 1, c, first, true, pass())
	m3 := f.land(3, "feat")
	f.merged(3, "feat", c, m3, 3*time.Minute)
	j = f.join(f.row(m3, 3), f.row(m2, 2), f.row(m1, 1))
	if j.Landings[0].Sheet == nil || j.Landings[0].Sheet.Rounds[0].Head != c || j.Landings[1].Sheet != nil ||
		j.Landings[2].Sheet == nil || j.Landings[2].Sheet.Rounds[0].Head != a {
		t.Fatalf("each change keeps its own sheet: %+v", j.Landings)
	}
}

func TestASheetIsSplitAtAMergeTheForgeReportsForItsBranch(t *testing.T) {
	f := newFx(t)
	f.start("fix")
	a := f.commit("a.go", "feat: a")
	f.handRound("fix", a, first, pass())
	time.Sleep(30 * time.Millisecond)
	mergedAt := time.Now().UTC()
	time.Sleep(30 * time.Millisecond)

	// a squash of the first change; the branch name is used again
	f.r.Git("checkout", "-q", "main")
	f.r.Write("a.go", "squashed a\n")
	f.r.Commit("feat: a (#5)")
	sq := f.head()
	f.forge.prs[5] = prFact{branch: "fix", head: a, mergeCommit: sq, mergedAt: mergedAt}

	f.start("fix")
	b := f.commit("b.go", "feat: b")
	f.handRound("fix", b, first, pass())
	j := f.join(f.row(sq, 5))
	l := j.Landings[0]
	if l.Join != JoinSquash || l.Sheet == nil || len(l.Sheet.Rounds) != 1 || l.Sheet.Rounds[0].Head != a {
		t.Fatalf("the squash read as %+v", l)
	}
	if !strings.Contains(l.Why, "squash") {
		t.Fatalf("the squash is not shown as outside the join: %q", l.Why)
	}
	if len(j.Unlanded) != 1 || len(j.Unlanded[0].Rounds) != 1 || j.Unlanded[0].Rounds[0].Head != b {
		t.Fatalf("the rounds after the merge are a sheet of their own, still in review: %+v", j.Unlanded)
	}
}

func TestARebaseMergeIsFoundByThePatchOfTheLastReviewedHead(t *testing.T) {
	f := newFx(t)
	f.start("rb")
	a := f.commit("a.go", "feat: a")
	f.handRound("rb", a, first, pass())
	// main moves first, so the cherry-pick is a new commit and not the same name
	f.mainCommit("other.go", "feat: other")
	f.r.Git("cherry-pick", a)
	cp := f.head()
	row := f.row(cp, 0)
	row.Class = landings.ClassPersonPush
	if p1, p2 := f.rd.patchID(t.Context(), a), f.rd.patchID(t.Context(), cp); p1 == "" || p1 != p2 {
		t.Fatalf("the patch of %s is %q and of its cherry-pick %q", a, p1, p2)
	}
	j := f.join(row)
	l := j.Landings[0]
	if l.Join != JoinRebase || l.Sheet == nil || !strings.Contains(l.Why, "rebase") {
		t.Fatalf("the rebase read as %+v", l)
	}
	if len(j.Unlanded) != 0 {
		t.Fatalf("a sheet found by patch is without a landing: %+v", j.Unlanded)
	}
	// where neither a pull request nor a patch is found: no landing
	g := newFx(t)
	g.start("lost")
	x := g.commit("x.go", "feat: x")
	g.handRound("lost", x, first, pass())
	g.mainCommit("other.go", "feat: other")
	jj := g.join(g.row(g.head(), 0))
	if jj.Landings[0].Join != JoinNone || len(jj.Unlanded) != 1 {
		t.Fatalf("no landing was found: %+v %+v", jj.Landings[0], jj.Unlanded)
	}
}

func TestRoundsReadUnknownFromALandedHeadWithNoRoundAndFromAGap(t *testing.T) {
	// a landed head with no round, whether or not any worktree exists
	f := newFx(t)
	f.start("one")
	a := f.commit("a.go", "feat: a")
	f.loopRound("one", 1, a, first, true, pass())
	f.commit("b.go", "fix: b with no round")
	f.recordsCommit()
	m := f.land(1, "one")
	if l := f.join(f.row(m, 1)).Landings[0]; l.Rounds.Known || l.Rounds.Why == "" || l.Join != JoinMerge {
		t.Fatalf("a landed head with no round read as %+v", l.Rounds)
	}

	// a gap in a loop lane's numbers
	g := newFx(t)
	g.start("two")
	a = g.commit("a.go", "feat: a")
	g.loopRound("two", 1, a, first, true, fail())
	b := g.commit("b.go", "fix: b")
	g.loopRound("two", 3, b, fixing, true, pass())
	m = g.land(2, "two")
	if l := g.join(g.row(m, 2)).Landings[0]; l.Rounds.Known || !strings.Contains(l.Rounds.Why, "gap") {
		t.Fatalf("a gap read as %+v", l.Rounds)
	}

	// a hand-run lane: the rounds recorded, a lower bound
	h := newFx(t)
	h.start("three")
	a = h.commit("a.go", "feat: a")
	h.handRound("three", a, first, fail())
	b = h.commit("b.go", "fix: b")
	h.handRound("three", b, fixing, pass())
	m = h.land(3, "three")
	l := h.join(h.row(m, 3)).Landings[0]
	if !l.Rounds.Known || !l.Rounds.LowerBound || l.Rounds.Count != 2 || l.Rounds.Fix != 1 || l.FullCheck != "unread" {
		t.Fatalf("a hand-run lane read as %+v full check %q", l.Rounds, l.FullCheck)
	}
	// and its CI runs having been read, it counts as read
	if !l.CIRead {
		t.Fatal("a hand-run change whose CI runs were read does not count as read")
	}
}

func TestAStoredFileThatCannotBeReadMakesItsLanesRoundsUnknownAndIsSaidOnce(t *testing.T) {
	f := newFx(t)
	f.start("bad")
	a := f.commit("a.go", "feat: a")
	f.loopRound("bad", 1, a, first, true, pass())
	b := f.commit("b.go", "fix: b")
	f.loopRound("bad", 2, b, fixing, true, pass())
	m := f.land(1, "bad")

	root, err := gitutil.RootCommit(f.r.Root())
	if err != nil {
		t.Fatal(err)
	}
	store := abcdhome.Path(f.home, reviewsheet.StoreLeaf, root)
	sheets, _ := os.ReadDir(store)
	files, _ := os.ReadDir(filepath.Join(store, sheets[0].Name()))
	var round string
	for _, e := range files {
		if strings.HasPrefix(e.Name(), "round-") {
			round = e.Name()
			break
		}
	}
	if err := os.WriteFile(filepath.Join(store, sheets[0].Name(), round), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	j := f.join(f.row(m, 1))
	if l := j.Landings[0]; l.Sheet == nil || l.Rounds.Known || !strings.Contains(l.Rounds.Why, "could not be read") {
		t.Fatalf("a lost file read as %+v", j.Landings[0].Rounds)
	}

	// a sheet whose opening is lost has no lane at all, and the line says so
	if err := os.WriteFile(filepath.Join(store, sheets[0].Name(), "open.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	j = f.join(f.row(m, 1))
	if j.Landings[0].Sheet != nil || len(j.Notices) != 1 || !strings.Contains(j.Notices[0], "could not be read") {
		t.Fatalf("a lost sheet read as %+v, notices %q", j.Landings[0], j.Notices)
	}
}

func TestTheStoreRoundTripsWhatTheWriterWrote(t *testing.T) {
	f := newFx(t)
	f.start("rt")
	a := f.commit("a.go", "feat: a")
	revs := []reviewsheet.Reviewer{reviewer(reviewsheet.RoleRuthless, "claude-opus-4-8", reviewsheet.VerdictFail)}
	revs[0].ID = "ruth"
	revs[0].NamedModel = "claude-sonnet-5-5"
	_, err := f.store.WriteRound(reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: "rt", Route: reviewsheet.RouteHand},
		Head: a, Cause: first, Reviewers: revs,
		Findings: []reviewsheet.Finding{{Reviewer: "ruth", Location: "a.go:3", Severity: reviewsheet.SeverityMajor, Security: true},
			{Reviewer: "ruth", Location: "zzz not a place", Severity: "bogus"}}})
	if err != nil {
		t.Fatal(err)
	}
	// the same return again, with another cause and a disposition
	_, err = f.store.WriteRound(reviewsheet.RoundInput{Target: reviewsheet.Target{Branch: "rt", Route: reviewsheet.RouteHand},
		Head: a, Cause: reviewsheet.CauseSync, Reviewers: revs,
		Findings: []reviewsheet.Finding{{Reviewer: "ruth", Location: "a.go:3", Disposition: reviewsheet.DispFixed,
			DispositionStatus: reviewsheet.StatusDeclared}}})
	if err != nil {
		t.Fatal(err)
	}
	f.event("rt", reviewsheet.RouteHand, reviewsheet.EventInput{Name: reviewsheet.EventBuilder, Builder: reviewsheet.Builder{Model: "claude-sonnet-5-5", Status: reviewsheet.StatusCommit}})
	sheets, _, err := f.rd.readStore(t.Context())
	if err != nil || len(sheets) != 1 {
		t.Fatalf("read %d sheets: %v", len(sheets), err)
	}
	s := sheets[0]
	if len(s.Rounds) != 1 || s.Rounds[0].Label != "h1" || s.Rounds[0].Cause != reviewsheet.CauseSync || !s.Rounds[0].Full || !s.Rounds[0].Hand() {
		t.Fatalf("round %+v", s.Rounds)
	}
	rd := s.Rounds[0]
	if len(rd.Reviewers) != 1 || rd.Reviewers[0].NamedModel != "claude-sonnet-5-5" || rd.Reviewers[0].Verdict != reviewsheet.VerdictFail {
		t.Fatalf("reviewers %+v", rd.Reviewers)
	}
	if len(rd.Findings) != 2 || rd.Findings[0].Disposition != reviewsheet.DispFixed || rd.Findings[0].DispositionStatus != reviewsheet.StatusDeclared ||
		!rd.Findings[0].Security || rd.Findings[1].Location != reviewsheet.LocationUnknown || rd.Findings[1].Severity != reviewsheet.SeverityUnknown ||
		rd.Findings[1].Disposition != reviewsheet.DispUnknown {
		t.Fatalf("findings %+v", rd.Findings)
	}
	if len(s.Events) != 1 || s.Events[0].Builder.Model != "claude-sonnet-5-5" || s.Events[0].Builder.Status != reviewsheet.StatusCommit {
		t.Fatalf("events %+v", s.Events)
	}
	if s.LastHead() != a {
		t.Fatalf("last head %s", s.LastHead())
	}
}

func TestEverythingReadFromASheetIsCleanedBeforeItIsHeld(t *testing.T) {
	f := newFx(t)
	f.start("clean")
	a := f.commit("a.go", "feat: a")
	f.handRound("clean", a, first, pass())
	root, _ := gitutil.RootCommit(f.r.Root())
	store := abcdhome.Path(f.home, reviewsheet.StoreLeaf, root)
	sheets, _ := os.ReadDir(store)
	dir := filepath.Join(store, sheets[0].Name())
	// the files are the account's: a process that is not the writer may have
	// written them, so the reader holds none of it as it finds it
	files, _ := os.ReadDir(dir)
	for _, e := range files {
		p := filepath.Join(dir, e.Name())
		b, _ := os.ReadFile(p)
		s := string(b)
		switch {
		case e.Name() == "open.json":
			s = strings.Replace(s, `"branch":"clean"`, `"branch":"cl\u001b[31mean‮x"`, 1)
		case strings.HasPrefix(e.Name(), "round-"):
			s = strings.ReplaceAll(s, `"model":"claude-opus-4-8"`, `"model":"evil\u001b]0;x"`)
			s = strings.ReplaceAll(s, `"role":"ruthless"`, `"role":"nonsense"`)
		}
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, _, err := f.rd.readStore(t.Context())
	if err != nil || len(got) != 1 {
		t.Fatalf("%v %d", err, len(got))
	}
	if strings.ContainsAny(got[0].Branch, "\x1b‮") {
		t.Fatalf("the branch holds a control or bidi rune: %q", got[0].Branch)
	}
	for _, v := range got[0].Rounds[0].Reviewers {
		if v.Model != reviewsheet.ModelUnknown || v.ModelStatus != reviewsheet.StatusUnknown || v.Role == "nonsense" {
			t.Fatalf("a model or role no sheet holds was kept: %+v", v)
		}
	}
}

func TestAModelIsOneNameWhateverFormItArrivesIn(t *testing.T) {
	for in, want := range map[string]string{"Claude:claude-sonnet-5-5": "claude-sonnet-5-5", "claude-sonnet-5-5": "claude-sonnet-5-5",
		"claude-opus-4-8:thinking": "claude-opus-4-8:thinking", "unknown": "unknown"} {
		if got := canonModel(in); got != want {
			t.Errorf("canonModel(%q) = %q, want %q", in, got, want)
		}
	}
	b := cleanBuilder(reviewsheet.Builder{Model: "Claude:claude-sonnet-5-5", Status: reviewsheet.StatusCommit})
	if b.Model != "claude-sonnet-5-5" || b.Status != reviewsheet.StatusCommit {
		t.Fatalf("builder %+v", b)
	}
}

func TestAReusedBranchLandedByMergeJoinsItsOwnRoundsNotTheSquashedOnes(t *testing.T) {
	f := newFx(t)
	f.start("feat")
	a := f.commit("a.go", "feat: a")
	f.handRound("feat", a, first, pass())
	time.Sleep(30 * time.Millisecond)
	mergedAt := time.Now().UTC()
	time.Sleep(30 * time.Millisecond)
	f.r.Git("checkout", "-q", "main")
	f.r.Write("sq.go", "squashed a\n")
	f.r.Commit("feat: a (#5)")
	sq := f.head()
	f.forge.prs[5] = prFact{branch: "feat", head: a, mergeCommit: sq, mergedAt: mergedAt}

	// the branch goes on from where it was, and its second change lands by merge
	f.r.Git("checkout", "-q", "feat")
	b := f.commit("b.go", "feat: b")
	f.handRound("feat", b, first, pass())
	m := f.land(6, "feat")
	f.merged(6, "feat", b, m, 90*time.Minute)

	j := f.join(f.row(m, 6), f.row(sq, 5))
	merge, squash := j.Landings[0], j.Landings[1]
	if merge.Join != JoinMerge || merge.Sheet == nil || len(merge.Sheet.Rounds) != 1 || merge.Sheet.Rounds[0].Head != b {
		t.Fatalf("the merge joined %+v", merge)
	}
	if squash.Join != JoinSquash || squash.Sheet == nil || squash.Sheet.Rounds[0].Head != a {
		t.Fatalf("the squash joined %+v", squash)
	}
}

func TestALandedBranchTakenFromAMergeSubjectIsCleaned(t *testing.T) {
	f := newFx(t)
	f.start("esc")
	f.commit("a.go", "feat: a")
	f.r.Git("checkout", "-q", "main")
	f.r.Git("merge", "-q", "--no-ff", "-m", "Merge pull request #7 from org/x\x1b]0;title\x07", "esc")
	l := f.join(f.row(f.head(), 7)).Landings[0]
	if l.Branch == "" || strings.ContainsAny(l.Branch, "\x1b\x07") {
		t.Fatalf("branch %q", l.Branch)
	}
}

// TestARebaseJoinKeepsWhiteSpace (iss-2612240357493007): a landing that
// differs from the lane's head in indentation alone is not the lane's.
func TestARebaseJoinKeepsWhiteSpace(t *testing.T) {
	f := newFx(t)
	f.r.Write("f.py", "if x:\n    a()\n")
	f.r.Commit("chore: a condition")
	f.start("rb")
	f.r.Write("f.py", "if x:\n    a()\n    b()\n")
	f.r.Commit("feat: inside")
	a := f.head()
	f.handRound("rb", a, first, pass())
	f.r.Git("checkout", "-q", "main")
	f.r.Write("f.py", "if x:\n    a()\nb()\n")
	f.r.Commit("feat: outside")
	row := f.row(f.head(), 0)
	row.Class = landings.ClassPersonPush
	if j := f.join(row); j.Landings[0].Join != JoinNone || len(j.Unlanded) != 1 {
		t.Fatalf("another change joined as this lane's: %+v %+v", j.Landings[0], j.Unlanded)
	}
}

// TestARebaseJoinNeedsTheSameContent: the patch of an edit reads the same in
// either of two equal blocks, and a landing of the edit in the other block is
// not this lane's.
func TestARebaseJoinNeedsTheSameContent(t *testing.T) {
	const (
		block = "job:\n  a\n  b\n  c\n  d\n  e\n  f\n"
		added = "job:\n  a\n  b\n  c\n  new\n  d\n  e\n  f\n"
	)
	f := newFx(t)
	f.r.Write("j.txt", block+block+"end\n")
	f.r.Commit("chore: two jobs")
	f.start("rb")
	f.r.Write("j.txt", block+added+"end\n")
	f.r.Commit("feat: the second job")
	a := f.head()
	f.handRound("rb", a, first, pass())
	f.r.Git("checkout", "-q", "main")
	f.r.Write("j.txt", added+block+"end\n")
	f.r.Commit("feat: the first job")
	row := f.row(f.head(), 0)
	row.Class = landings.ClassPersonPush
	if j := f.join(row); j.Landings[0].Join != JoinNone || len(j.Unlanded) != 1 {
		t.Fatalf("another change joined as this lane's: %+v %+v", j.Landings[0], j.Unlanded)
	}
}

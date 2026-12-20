package reviewsheet

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

const (
	rootSHA = "0123456789abcdef0123456789abcdef01234567"
	head1   = "1111111111111111111111111111111111111111"
	head2   = "2222222222222222222222222222222222222222"
	head3   = "3333333333333333333333333333333333333333"
	dig1    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	dig2    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	dig3    = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

var t0 = time.Date(2026, 12, 19, 6, 0, 0, 0, time.UTC)

// fixture is a store under a temporary home whose clock the test moves.
type fixture struct {
	t     *testing.T
	home  string
	s     *Store
	clock time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, home: t.TempDir(), clock: t0}
	s, err := openRoot(f.home, rootSHA)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return f.clock }
	s.Reached = func(string) bool { return false }
	f.s = s
	return f
}

func (f *fixture) dir() string { return abcdhome.Path(f.home, StoreLeaf, rootSHA) }

func (f *fixture) sheets() []string {
	f.t.Helper()
	es, err := os.ReadDir(f.dir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		f.t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

func (f *fixture) files(sheet string) []string {
	f.t.Helper()
	es, err := os.ReadDir(filepath.Join(f.dir(), sheet))
	if err != nil {
		f.t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func (f *fixture) fold(sheet string) *sheetState {
	f.t.Helper()
	root, err := f.s.openStore(false)
	if err != nil {
		f.t.Fatal(err)
	}
	defer root.Close()
	st, err := readSheet(root, sheet)
	if err != nil {
		f.t.Fatal(err)
	}
	return st
}

func hand(head string, cause Cause, rs ...Reviewer) RoundInput {
	return RoundInput{Target: Target{Branch: "feat/x", Route: RouteHand}, Head: head, Cause: cause, Reviewers: rs}
}

func loop(n int, head string, cause Cause, rs ...Reviewer) RoundInput {
	return RoundInput{Target: Target{Branch: "feat/x", Route: RouteLoop, Run: "run-1"}, Number: n, Head: head,
		Cause: cause, Full: cause != CauseRecords, Reviewers: rs}
}

func rev(id, role, model, verdict, digest string) Reviewer {
	return Reviewer{ID: id, Role: Role(role), Model: model, ModelStatus: StatusReported, Verdict: Verdict(verdict), Digest: digest}
}

func (f *fixture) tick() { f.clock = f.clock.Add(time.Second) }

func TestARoundWrittenTwiceIsOneRound(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "claude-x", "pass", dig1))
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	f.tick()
	w, err := f.s.WriteRound(in)
	if err != nil {
		t.Fatal(err)
	}
	if w.Opened {
		t.Error("the second write opened a sheet of its own")
	}
	sh := f.sheets()
	if len(sh) != 1 {
		t.Fatalf("sheets = %v, want one", sh)
	}
	st := f.fold(sh[0])
	if len(st.Rounds) != 1 || len(st.Rounds[0].Reviewers) != 1 {
		t.Fatalf("folded %d rounds, %d reviewers; want one of each", len(st.Rounds), len(st.Rounds[0].Reviewers))
	}
}

func TestEachWriteIsAFileOfItsOwnAndConcurrentWritesBothSurvive(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.WriteRound(loop(1, head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := f.s.WriteRound(loop(2, head2, CauseFix, rev("a", "ruthless", "m", "pass", dig2)))
		errs <- err
	}()
	go func() {
		defer wg.Done()
		_, err := f.s.WriteRound(hand(head3, CauseFirst, rev("h", "ruthless", "m", "fail", dig3)))
		errs <- err
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	sheets := f.sheets()
	// The loop run's sheet and the hand recording may be one or two sheets; every round must be there.
	rounds := 0
	for _, sh := range sheets {
		rounds += len(f.fold(sh).Rounds)
		for _, name := range f.files(sh) {
			if name != openFile && !fileRe.MatchString(name) {
				t.Errorf("file %q is not a writer's own file", name)
			}
		}
	}
	if rounds != 3 {
		t.Fatalf("%d rounds survived, want 3", rounds)
	}
	// a round, and a disposition set, are each a file of their own
	one := f.sheets()[0]
	before := len(f.files(one))
	f.tick()
	if _, err := f.s.SetDispositions(DispositionInput{Target: Target{Branch: "feat/x", Route: RouteLoop, Run: "run-1"}, Round: "1",
		Entries: []DispositionEntry{{Reviewer: "a", Ordinal: 1, Disposition: DispFixed}}}); err != nil {
		t.Fatal(err)
	}
	if got := len(f.files(one)); got != before+1 {
		t.Errorf("a disposition set made %d new files, want 1", got-before)
	}
}

func TestAReRecordingWithANewCauseMovesTheWholeRound(t *testing.T) {
	f := newFixture(t)
	a := rev("a", "ruthless", "m", "pass", dig1)
	b := rev("b", "security", "m", "pass", dig2)
	if _, err := f.s.WriteRound(hand(head1, CauseFirst, a, b)); err != nil {
		t.Fatal(err)
	}
	f.tick()
	if _, err := f.s.WriteRound(hand(head1, CauseSync, a)); err != nil {
		t.Fatal(err)
	}
	st := f.fold(f.sheets()[0])
	if len(st.Rounds) != 1 {
		t.Fatalf("%d rounds, want 1", len(st.Rounds))
	}
	r := st.Rounds[0]
	if r.Cause != CauseSync || len(r.Reviewers) != 2 {
		t.Fatalf("cause %q, %d reviewers; want sync and two returns under it", r.Cause, len(r.Reviewers))
	}
	f.tick()
	if _, err := f.s.WriteRound(hand(head1, "", b)); err != nil {
		t.Fatal(err)
	}
	if got := f.fold(f.sheets()[0]).Rounds[0].Cause; got != CauseSync {
		t.Errorf("a recording that declared no cause moved the cause to %q", got)
	}
}

func TestAHandRoundWithNoDeclaredCauseIsUnknownAndNotFull(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.WriteRound(hand(head1, "", rev("a", "ruthless", "m", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	r := f.fold(f.sheets()[0]).Rounds[0]
	if r.Cause != CauseUnknown || r.Full {
		t.Errorf("cause %q full %v; want unknown and not full", r.Cause, r.Full)
	}
	f.tick()
	if _, err := f.s.WriteRound(hand(head2, CauseDelta, rev("a", "ruthless", "m", "pass", dig2))); err != nil {
		t.Fatal(err)
	}
	f.tick()
	if _, err := f.s.WriteRound(hand(head3, CauseFirst, rev("a", "ruthless", "m", "pass", dig3))); err != nil {
		t.Fatal(err)
	}
	st := f.fold(f.sheets()[0])
	if st.Rounds[1].Full || !st.Rounds[2].Full {
		t.Errorf("a delta round full=%v, a first round full=%v; want false, true", st.Rounds[1].Full, st.Rounds[2].Full)
	}
}

func TestASheetCarriesNoReturnText(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{
		{Reviewer: "a", Location: "internal/x/y.go:12", Severity: SeverityMajor},
		{Reviewer: "a", Location: "the loop forgets to close the file, token sk-abcdefghijklmnopqrstuvwx", Severity: SeverityMinor},
		{Reviewer: "a", Location: "criterion:ac-3", Severity: SeverityBlocking},
	}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	st := f.fold(f.sheets()[0])
	fs := st.Rounds[0].Findings
	if len(fs) != 3 || fs[0].Location != "internal/x/y.go:12" || fs[1].Location != LocationUnknown || fs[2].Location != "criterion:ac-3" {
		t.Fatalf("locations = %+v", fs)
	}
	for _, name := range f.files(f.sheets()[0]) {
		b, _ := os.ReadFile(filepath.Join(f.dir(), f.sheets()[0], name))
		if strings.Contains(string(b), "forgets") || strings.Contains(string(b), "sk-abc") {
			t.Errorf("%s carries return text: %s", name, b)
		}
	}
}

func TestAnUnrecordedModelReadsUnknown(t *testing.T) {
	f := newFixture(t)
	r := Reviewer{ID: "a", Role: "ruthless", Verdict: VerdictPass, Digest: dig1, ModelStatus: StatusReported}
	r2 := Reviewer{ID: "b", Role: "wizard", Model: "bad model with spaces", Verdict: "maybe", Digest: dig2}
	if _, err := f.s.WriteRound(hand(head1, CauseFirst, r, r2)); err != nil {
		t.Fatal(err)
	}
	for _, rv := range f.fold(f.sheets()[0]).Rounds[0].Reviewers {
		if rv.Model != ModelUnknown || rv.ModelStatus != StatusUnknown {
			t.Errorf("reviewer %s: model %q status %q; want unknown", rv.ID, rv.Model, rv.ModelStatus)
		}
	}
	rs := f.fold(f.sheets()[0]).Rounds[0].Reviewers
	if rs[1].Role != RoleUnknown || rs[1].Verdict != VerdictUnknown {
		t.Errorf("an out-of-set role or verdict was kept: %+v", rs[1])
	}
}

func TestStatusFromRunState(t *testing.T) {
	for in, want := range map[string]Status{"unsent": StatusNamed, "reported": StatusReported, "asked": StatusAsked, "": StatusUnknown, "x": StatusUnknown} {
		if got := StatusFromRunState(in); got != want {
			t.Errorf("StatusFromRunState(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestARecordedReturnKeepsOnlyItsDigest(t *testing.T) {
	f := newFixture(t)
	if got := digestOf("hello"); len(got) != 64 {
		t.Fatalf("digestOf = %q", got)
	}
	bad := rev("a", "ruthless", "m", "pass", "not-a-digest")
	if _, err := f.s.WriteRound(hand(head1, CauseFirst, bad)); err != nil {
		t.Fatal(err)
	}
	if d := f.fold(f.sheets()[0]).Rounds[0].Reviewers[0].Digest; d != "" {
		t.Errorf("a malformed digest was kept: %q", d)
	}
}

func TestASheetPastOneHundredEightyDaysIsPrunedOnTheNextWrite(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.WriteRound(hand(head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	old := f.sheets()[0]
	f.clock = t0.Add(179 * 24 * time.Hour)
	other := hand(head2, CauseFirst, rev("a", "ruthless", "m", "pass", dig2))
	other.Branch = "feat/other"
	if _, err := f.s.WriteRound(other); err != nil {
		t.Fatal(err)
	}
	if len(f.sheets()) != 2 {
		t.Fatalf("a sheet 179 days old was pruned: %v", f.sheets())
	}
	f.clock = t0.Add(181 * 24 * time.Hour)
	third := hand(head3, CauseFirst, rev("a", "ruthless", "m", "pass", dig3))
	third.Branch = "feat/third"
	if _, err := f.s.WriteRound(third); err != nil {
		t.Fatal(err)
	}
	for _, s := range f.sheets() {
		if s == old {
			t.Fatalf("the sheet last written 181 days ago stands: %v", f.sheets())
		}
	}
	if len(f.sheets()) != 2 {
		t.Errorf("sheets = %v, want the two written within 180 days", f.sheets())
	}
}

func TestPruningCountsFromTheDayASheetWasLastWritten(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.WriteRound(hand(head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	f.clock = t0.Add(120 * 24 * time.Hour)
	if _, err := f.s.WriteRound(hand(head2, CauseFix, rev("a", "ruthless", "m", "pass", dig2))); err != nil {
		t.Fatal(err)
	}
	f.clock = t0.Add(250 * 24 * time.Hour) // 130 days after its last write, 250 after it opened
	other := hand(head3, CauseFirst, rev("a", "ruthless", "m", "pass", dig3))
	other.Branch = "feat/other"
	if _, err := f.s.WriteRound(other); err != nil {
		t.Fatal(err)
	}
	if len(f.sheets()) != 2 {
		t.Errorf("a sheet written 130 days ago was pruned: %v", f.sheets())
	}
}

func TestTheStoreSitsUnderHomeKeyedOnTheRootCommitAndSurvivesAWorktree(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Commit("root")
	root := r.Git("rev-list", "--max-parents=0", "HEAD")
	home := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	r.Git("worktree", "add", "-b", "lane", wt)
	s, err := Open(home, wt)
	if err != nil {
		t.Fatal(err)
	}
	headSHA := r.Git("rev-parse", "HEAD")
	if _, err := s.WriteRound(hand(headSHA, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	want := abcdhome.Path(home, StoreLeaf, root)
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("the store is not at %s: %v", want, err)
	}
	r.Git("worktree", "remove", "--force", wt)
	es, err := os.ReadDir(want)
	if err != nil || len(es) != 1 {
		t.Fatalf("removing the worktree left %v (%v), want the sheet", es, err)
	}
}

func TestANewSheetOpensAfterALandingWithANewRunAndOnNewSheetNotOnARebase(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	// a rebase: the next head is a different commit, and the default branch reaches nothing
	f.tick()
	if _, err := f.s.WriteRound(hand(head2, CauseFix, rev("a", "ruthless", "m", "pass", dig2))); err != nil {
		t.Fatal(err)
	}
	if len(f.sheets()) != 1 {
		t.Fatalf("a rebase opened a sheet: %v", f.sheets())
	}
	// --new-sheet
	f.tick()
	ns := hand(head3, CauseFirst, rev("a", "ruthless", "m", "pass", dig3))
	ns.NewSheet = true
	w, err := f.s.WriteRound(ns)
	if err != nil || !w.Opened || len(f.sheets()) != 2 {
		t.Fatalf("--new-sheet: %+v, %v, sheets %v", w, err, f.sheets())
	}
	// the next hand write joins the newest open sheet
	f.tick()
	w2, err := f.s.WriteRound(hand(head3, CauseFix, rev("a", "ruthless", "m", "pass", dig3)))
	if err != nil || w2.Opened || w2.Sheet != w.Sheet {
		t.Fatalf("the newest sheet was not the one written: %+v, %v", w2, err)
	}
	// a landing: the default branch reaches the sheet's last head, so the next write opens a new sheet
	f.s.Reached = func(h string) bool { return h == head3 }
	f.tick()
	w3, err := f.s.WriteRound(hand("4444444444444444444444444444444444444444", CauseFirst, rev("a", "ruthless", "m", "pass", dig1)))
	if err != nil || !w3.Opened || w3.Sheet == w.Sheet {
		t.Fatalf("a write after a landing did not open a sheet: %+v, %v", w3, err)
	}
}

func TestANewLoopRunOpensANewSheetAndALoopWriteOnTheSameRunDoesNot(t *testing.T) {
	f := newFixture(t)
	w1, err := f.s.WriteRound(loop(1, head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1)))
	if err != nil {
		t.Fatal(err)
	}
	f.tick()
	w2, err := f.s.WriteRound(loop(2, head2, CauseFix, rev("a", "ruthless", "m", "pass", dig2)))
	if err != nil || w2.Opened || w2.Sheet != w1.Sheet {
		t.Fatalf("a second round of one run: %+v, %v", w2, err)
	}
	f.tick()
	next := loop(1, head3, CauseFirst, rev("a", "ruthless", "m", "pass", dig3))
	next.Run = "run-2"
	w3, err := f.s.WriteRound(next)
	if err != nil || !w3.Opened || w3.Sheet == w1.Sheet {
		t.Fatalf("a new run did not open a sheet: %+v, %v", w3, err)
	}
}

func TestALandedEventNeverClosesTheSheet(t *testing.T) {
	f := newFixture(t)
	w1, err := f.s.WriteRound(loop(1, head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1)))
	if err != nil {
		t.Fatal(err)
	}
	f.tick()
	if _, err := f.s.WriteEvent(EventInput{Target: loop(1, head1, "").Target, Name: EventLanded, Head: head1}); err != nil {
		t.Fatal(err)
	}
	f.tick()
	w2, err := f.s.WriteRound(loop(2, head2, CauseCIFix, rev("a", "ruthless", "m", "pass", dig2)))
	if err != nil || w2.Opened || w2.Sheet != w1.Sheet {
		t.Fatalf("a landed event split the sheet; only the default branch reaching the head closes one: %+v, %v", w2, err)
	}
}

func TestSetDispositionsReturnsOnlyWhatItWrote(t *testing.T) {
	f := newFixture(t)
	in := loop(1, head1, CauseFix, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "a", Location: "a.go:1", Severity: SeverityMajor}}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	f.tick()
	w, err := f.s.SetDispositions(DispositionInput{Target: in.Target, Round: "1",
		Entries: []DispositionEntry{{Location: "a.go:1", Disposition: DispFixed, Status: StatusDeclared}}})
	if err != nil {
		t.Fatal(err)
	}
	if w.Head != "" || w.Cause != "" || w.Returns != nil {
		t.Errorf("SetDispositions handed back stored content: %+v", w)
	}
}

func TestAReviewerIdIsUniqueInARoundAcrossRecordings(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("r1", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "r1", Location: "a.go:1", Severity: SeverityMajor}}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	f.tick()
	n := len(f.files(f.sheets()[0]))
	other := hand(head1, "", rev("r1", "ruthless", "m", "fail", dig2))
	other.Findings = []Finding{{Reviewer: "r1", Location: "b.go:2", Severity: SeverityMinor}}
	if _, err := f.s.WriteRound(other); err == nil {
		t.Fatal("a second return reusing a held reviewer id was accepted")
	}
	if got := len(f.files(f.sheets()[0])); got != n {
		t.Errorf("the refused recording wrote a file: %d -> %d", n, got)
	}
	// a held return recorded under another id, beside a new return taking the held id
	two := hand(head1, "", rev("x", "ruthless", "m", "fail", dig1), rev("r1", "security", "m", "pass", dig3))
	if _, err := f.s.WriteRound(two); err == nil {
		t.Fatal("a remapped held id collided with a new return and was accepted")
	}
	if got := len(f.files(f.sheets()[0])); got != n {
		t.Errorf("the refused recording wrote a file: %d -> %d", n, got)
	}
}

func TestDispositionSetsHoldNoReviewerText(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "a", Location: "a.go:1", Severity: SeverityMajor}}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	n := len(f.files(f.sheets()[0]))
	for name, e := range map[string]DispositionEntry{
		"prose location":  {Location: "the loop forgets to close the file, token sk-abc", Disposition: DispFixed},
		"prose reviewer":  {Reviewer: "some words of the return", Ordinal: 1, Disposition: DispFixed},
		"unknown keyed":   {Location: LocationUnknown, Disposition: DispFixed},
		"bare word place": {Location: "words", Disposition: DispFixed},
	} {
		f.tick()
		if _, err := f.s.SetDispositions(DispositionInput{Target: in.Target, Round: "h1", Entries: []DispositionEntry{e}}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if got := len(f.files(f.sheets()[0])); got != n {
		t.Errorf("a refused set wrote a file: %d -> %d", n, got)
	}
}

func TestADeclaredDispositionOnAnUnknownLocationIsNotKept(t *testing.T) {
	f := newFixture(t)
	loopIn := loop(1, head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	loopIn.Findings = []Finding{{Reviewer: "a", Location: "weird one", Severity: SeverityMajor}, {Reviewer: "a", Location: "weird two", Severity: SeverityMajor}}
	if _, err := f.s.WriteRound(loopIn); err != nil {
		t.Fatal(err)
	}
	f.tick()
	re := hand(head1, "", rev("x", "ruthless", "m", "fail", dig1))
	re.Findings = []Finding{{Reviewer: "x", Location: "weird one", Severity: SeverityMajor, Disposition: DispFiled, DispositionStatus: StatusDeclared}}
	if _, err := f.s.WriteRound(re); err != nil {
		t.Fatal(err)
	}
	for _, fd := range f.fold(f.sheets()[0]).Rounds[0].Findings {
		if fd.Disposition != DispUnknown {
			t.Errorf("a finding at an unknown location took a declared disposition: %+v", fd)
		}
	}
}

func TestAHandReturnTheRunStateHoldsIsThatRoundAndOtherReturnsTakeTheHSeries(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.WriteRound(loop(1, head1, CauseFirst, rev("a", "ruthless", "claude-x", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	f.tick()
	// the same return recorded by hand from the receipt: a re-recording, never a second round
	h := hand(head1, "", Reviewer{ID: "x", Role: "ruthless", Verdict: VerdictPass, Digest: dig1})
	w, err := f.s.WriteRound(h)
	if err != nil {
		t.Fatal(err)
	}
	if w.Round != "1" {
		t.Fatalf("the receipt's copy of a loop return was round %q, want the loop's 1", w.Round)
	}
	st := f.fold(f.sheets()[0])
	if len(st.Rounds) != 1 || st.Rounds[0].Reviewers[0].Model != "claude-x" {
		t.Fatalf("rounds %d, model %q; the loop's own model must stand", len(st.Rounds), st.Rounds[0].Reviewers[0].Model)
	}
	f.tick()
	w2, err := f.s.WriteRound(hand(head1, CauseFix, rev("n", "security", "m", "fail", dig2)))
	if err != nil {
		t.Fatal(err)
	}
	f.tick()
	w3, err := f.s.WriteRound(hand(head2, CauseFix, rev("n", "security", "m", "fail", dig3)))
	if err != nil {
		t.Fatal(err)
	}
	if w2.Round != "h1" || w3.Round != "h2" {
		t.Errorf("hand rounds %q, %q; want h1, h2", w2.Round, w3.Round)
	}
	if w4, _ := f.s.WriteRound(loop(2, head3, CauseFix, rev("a", "ruthless", "m", "pass", dig1))); w4.Round != "2" {
		t.Errorf("the loop's next round is %q, want 2", w4.Round)
	}
}

func TestADispositionSurvivesALaterRecordingWithNone(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "a", Location: "a.go:1", Severity: SeverityMajor, Disposition: DispFixed, DispositionStatus: StatusDeclared},
		{Reviewer: "a", Location: "b.go:2", Severity: SeverityMinor}}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	f.tick()
	in.Findings[0].Disposition, in.Findings[0].DispositionStatus = "", ""
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	fs := f.fold(f.sheets()[0]).Rounds[0].Findings
	if fs[0].Disposition != DispFixed || fs[0].DispositionStatus != StatusDeclared {
		t.Errorf("the first finding lost its declared disposition: %+v", fs[0])
	}
	if fs[1].Disposition != DispUnknown {
		t.Errorf("a finding with none declared reads %q, want unknown", fs[1].Disposition)
	}
	f.tick()
	if _, err := f.s.SetDispositions(DispositionInput{Target: in.Target, Round: "h1",
		Entries: []DispositionEntry{{Location: "b.go:2", Disposition: DispFiled, Status: StatusDeclared}}}); err != nil {
		t.Fatal(err)
	}
	if got := f.fold(f.sheets()[0]).Rounds[0].Findings[1].Disposition; got != DispFiled {
		t.Errorf("a later disposition set did not apply: %q", got)
	}
}

func TestFindingsRecordedTwiceStayOne(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "a", Location: "weird words", Severity: SeverityMajor}, {Reviewer: "a", Location: "other words", Severity: SeverityMajor}}
	for range 2 {
		if _, err := f.s.WriteRound(in); err != nil {
			t.Fatal(err)
		}
		f.tick()
	}
	if n := len(f.fold(f.sheets()[0]).Rounds[0].Findings); n != 2 {
		t.Errorf("%d findings, want 2", n)
	}
}

func TestTheWriterRefusesWhatItCannotRecord(t *testing.T) {
	f := newFixture(t)
	good := rev("a", "ruthless", "m", "pass", dig1)
	for name, in := range map[string]RoundInput{
		"no branch":   {Target: Target{Route: RouteHand}, Head: head1, Reviewers: []Reviewer{good}},
		"short head":  {Target: Target{Branch: "b", Route: RouteHand}, Head: "abc", Reviewers: []Reviewer{good}},
		"no reviewer": {Target: Target{Branch: "b", Route: RouteHand}, Head: head1},
		"loop no run": {Target: Target{Branch: "b", Route: RouteLoop}, Number: 1, Head: head1, Reviewers: []Reviewer{good}},
		"loop number": {Target: Target{Branch: "b", Route: RouteLoop, Run: "r"}, Head: head1, Reviewers: []Reviewer{good}},
		"hand number": {Target: Target{Branch: "b", Route: RouteHand}, Number: 2, Head: head1, Reviewers: []Reviewer{good}},
		"bad cause":   {Target: Target{Branch: "b", Route: RouteHand}, Head: head1, Cause: "because", Reviewers: []Reviewer{good}},
		"orphan finding": {Target: Target{Branch: "b", Route: RouteHand}, Head: head1, Reviewers: []Reviewer{good},
			Findings: []Finding{{Reviewer: "zz", Location: "a.go:1"}}},
	} {
		if _, err := f.s.WriteRound(in); err == nil {
			t.Errorf("%s: written", name)
		}
	}
	if got := f.sheets(); len(got) != 0 {
		t.Errorf("a refused write left %v", got)
	}
}

func TestAnUnwritableStoreIsAnErrorAndWritesNothing(t *testing.T) {
	home := t.TempDir()
	s, err := openRoot(home, rootSHA)
	if err != nil {
		t.Fatal(err)
	}
	s.Reached = func(string) bool { return false }
	if err := os.MkdirAll(filepath.Join(home, abcdhome.Rel()), 0o700); err != nil {
		t.Fatal(err)
	}
	// a file stands where the store's folder belongs
	if err := os.WriteFile(abcdhome.Path(home, StoreLeaf), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.WriteRound(hand(head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))); err == nil {
		t.Fatal("a write into a store that cannot exist succeeded")
	}
}

// TestTheWriterExportsNothingThatReturnsAStoredSheet holds the writer to its
// side of the seam (itd-2612181318193433, D2): every exported function and
// method answers with an error, a boolean, a count, a string, one of the
// plain values, or what the call itself wrote, and never a stored sheet.
func TestTheWriterExportsNothingThatReturnsAStoredSheet(t *testing.T) {
	allowed := map[string]bool{"error": true, "bool": true, "int": true, "string": true, "Status": true, "Written": true,
		"*Store": true, "Cause": true, "Role": true,
		// ReadFindings reads the caller's own return text, never a stored
		// sheet (findings.go).
		"[]ReadFinding": true}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || !fd.Name.IsExported() || fd.Type.Results == nil {
					continue
				}
				if fd.Recv != nil && !exportedRecv(fd.Recv) {
					continue
				}
				checked++
				for _, res := range fd.Type.Results.List {
					if name := typeName(res.Type); !allowed[name] {
						t.Errorf("%s returns %s, which may hold a stored sheet", fd.Name.Name, name)
					}
				}
			}
		}
	}
	// what a writer call hands back is what it wrote: SetDispositions' answer
	// names no head and no cause, which only the stored round holds.
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Name.Name != "SetDispositions" {
					continue
				}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					cl, ok := n.(*ast.CompositeLit)
					if !ok || typeName(cl.Type) != "Written" {
						return true
					}
					for _, el := range cl.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							if k := typeName(kv.Key); k == "Head" || k == "Cause" || k == "Returns" {
								t.Errorf("SetDispositions fills Written.%s from a stored round", k)
							}
						}
					}
					return true
				})
			}
		}
	}
	if checked < 3 {
		t.Fatalf("checked only %d exported functions; the walk found too few", checked)
	}
}

func exportedRecv(fl *ast.FieldList) bool {
	n := typeName(fl.List[0].Type)
	return strings.TrimPrefix(n, "*") != "" && ast.IsExported(strings.TrimPrefix(n, "*"))
}

func typeName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + typeName(x.X)
	case *ast.ArrayType:
		return "[]" + typeName(x.Elt)
	case *ast.SelectorExpr:
		return typeName(x.X) + "." + x.Sel.Name
	}
	return "?"
}

// TestTheBriefListsTheStoreInBothCopiesOfTheHomeInventory: the configuration
// chapter's user-scope inventory and the ahoy chapter's tree are one list.
func TestTheBriefListsTheStoreInBothCopiesOfTheHomeInventory(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	brief := filepath.Join(root, ".abcd", "development", "brief")
	for _, rel := range []string{"05-internals/03-configuration.md", "04-surfaces/01-ahoy.md"} {
		b, err := os.ReadFile(filepath.Join(brief, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), StoreLeaf+"/<root-sha>/") {
			t.Errorf("%s does not list %s/<root-sha>/ in its inventory of abcd's home", rel, StoreLeaf)
		}
	}
}

// TestASheetWhoseLastHeadTheDefaultBranchReachesIsClosed uses git itself: the
// default branch of a fixture repository reaches a head committed on it, and
// does not reach one committed on a lane.
func TestASheetWhoseLastHeadTheDefaultBranchReachesIsClosed(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Commit("root")
	onMain := r.Git("rev-parse", "HEAD")
	r.Git("checkout", "-b", "lane")
	r.Commit("work")
	onLane := r.Git("rev-parse", "HEAD")
	s, err := Open(t.TempDir(), r.Root())
	if err != nil {
		t.Fatal(err)
	}
	w1, err := s.WriteRound(hand(onLane, CauseFirst, rev("a", "ruthless", "m", "pass", dig1)))
	if err != nil {
		t.Fatal(err)
	}
	w2, err := s.WriteRound(hand(onLane, CauseFix, rev("b", "ruthless", "m", "pass", dig2)))
	if err != nil || w2.Opened || w2.Sheet != w1.Sheet {
		t.Fatalf("a head the default branch lacks closed the sheet: %+v, %v", w2, err)
	}
	r.Git("checkout", "main")
	r.Git("merge", "--no-ff", "-m", "land", "lane")
	w3, err := s.WriteRound(hand(onMain, CauseFirst, rev("c", "ruthless", "m", "pass", dig3)))
	if err != nil || !w3.Opened || w3.Sheet == w1.Sheet {
		t.Fatalf("a head the default branch reaches did not close the sheet: %+v, %v", w3, err)
	}
}

// TestAFindingAtAnUnknownLocationTakesNoDispositionAtItsFirstRecording: a
// disposition declared with a finding whose location reads unknown is not
// kept, whether or not the return was recorded before (step 1's second review).
func TestAFindingAtAnUnknownLocationTakesNoDispositionAtItsFirstRecording(t *testing.T) {
	f := newFixture(t)
	in := hand(head1, CauseFirst, rev("a", "ruthless", "m", "fail", dig1))
	in.Findings = []Finding{{Reviewer: "a", Location: "the words of the return", Severity: SeverityMajor, Disposition: DispFiled, DispositionStatus: StatusDeclared},
		{Reviewer: "a", Location: "a.go:1", Severity: SeverityMajor, Disposition: DispFixed, DispositionStatus: StatusDeclared}}
	if _, err := f.s.WriteRound(in); err != nil {
		t.Fatal(err)
	}
	for _, fd := range f.fold(f.sheets()[0]).Rounds[0].Findings {
		switch fd.Location {
		case LocationUnknown:
			if fd.Disposition != DispUnknown {
				t.Errorf("a finding at an unknown location took a disposition at its first recording: %+v", fd)
			}
		case "a.go:1":
			if fd.Disposition != DispFixed || fd.DispositionStatus != StatusDeclared {
				t.Errorf("a located finding keeps its declared disposition: %+v", fd)
			}
		}
	}
}

// TestARefusedWriteLeavesNoFolderAndPrunesNothing: a disposition set or an
// event for a sheet that is not there is refused and makes no folder; and a
// refused call deletes no stale sheet, since the bound is applied only after a
// write succeeded (step 1's second review).
func TestARefusedWriteLeavesNoFolderAndPrunesNothing(t *testing.T) {
	f := newFixture(t)
	target := Target{Branch: "feat/x", Route: RouteHand}
	if _, err := f.s.SetDispositions(DispositionInput{Target: target, Round: "h1",
		Entries: []DispositionEntry{{Location: "a.go:1", Disposition: DispFixed}}}); !errors.Is(err, ErrNoSheet) {
		t.Fatalf("a set for no sheet: %v", err)
	}
	if _, err := f.s.WriteEvent(EventInput{Target: target, Name: EventLanded}); !errors.Is(err, ErrNoSheet) {
		t.Fatalf("an event for no sheet: %v", err)
	}
	if _, err := os.Stat(f.dir()); !os.IsNotExist(err) {
		t.Errorf("a refused write made the store's folder: %v", err)
	}

	if _, err := f.s.WriteRound(hand(head1, CauseFirst, rev("a", "ruthless", "m", "pass", dig1))); err != nil {
		t.Fatal(err)
	}
	old := f.sheets()[0]
	f.clock = t0.Add(181 * 24 * time.Hour)
	// a refused call, on another branch whose sheet is not there, prunes nothing
	other := Target{Branch: "feat/other", Route: RouteHand}
	if _, err := f.s.SetDispositions(DispositionInput{Target: other, Round: "h1",
		Entries: []DispositionEntry{{Location: "a.go:1", Disposition: DispFixed}}}); !errors.Is(err, ErrNoSheet) {
		t.Fatalf("a set for no sheet: %v", err)
	}
	if got := f.sheets(); len(got) != 1 || got[0] != old {
		t.Fatalf("a refused call pruned: %v", got)
	}
	// a write that succeeds prunes, and the stale sheet is not the one it joins
	if _, err := f.s.WriteRound(hand(head2, CauseFirst, rev("a", "ruthless", "m", "pass", dig2))); err != nil {
		t.Fatal(err)
	}
	got := f.sheets()
	if len(got) != 1 || got[0] == old {
		t.Fatalf("the write opened a new sheet in place of the one past 180 days: %v (old %s)", got, old)
	}
}

package autonomy

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// judge_repeat_test.go — the owed text is given once in a chain of held stops
// while a scheduled look stands (dcn-2610181035361997, refined), and the text
// is bounded.

var wakeTen = crons("*/10 * * * *")

// chainStop is one stop of a chain and what it must do.
type chainStop struct {
	active bool // stop_hook_active
	wake   bool
	row    int
	block  bool
}

func runChain(t *testing.T, name string, s *sequence, owed Owed, stops []chainStop) {
	t.Helper()
	for i, c := range stops {
		in := StopInput{StopHookActive: c.active}
		if c.wake {
			in.SessionCrons = wakeTen
		}
		v := s.stop(owed, in)
		if v.Block != c.block || v.Row != c.row {
			t.Fatalf("%s, stop %d: block %v row %d, want block %v row %d (%s)", name, i+1, v.Block, v.Row, c.block, c.row, v.Reason)
		}
		if !c.block && (v.Reason != "" || v.SystemMessage != "" || v.Stop != nil || v.State.State != StateWaiting || v.State.Blocks != 0 || v.State.NextLook.IsZero()) {
			t.Errorf("%s, stop %d: let go with %+v; want waiting on the look, no line, nothing recorded", name, i+1, v)
		}
	}
}

// TestOwedTextOncePerChain: with the two free wakes spent, row 4 blocks once,
// the next stops of that chain go, and the next wake's chain is blocked once
// again; past LiveWorkBound the same holds.
func TestOwedTextOncePerChain(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	past := running(unpushedBr, now.Add(-time.Minute))
	for _, c := range []struct {
		name  string
		owed  Owed
		since time.Time
	}{
		{"two wakes spent", owedOf(behindPR), time.Time{}},
		{"past the live bound", owedOf(past), now.Add(-LiveWorkBound - time.Minute)},
	} {
		s := newSequence(t, awayRec(now, false), now)
		st := SessionState{Fingerprint: c.owed.Fingerprint(), Under: awayRec(now, false).Start, WholeSaid: c.owed.Fingerprint(), WakeFingerprint: c.owed.CappedFingerprint(), Wakes: MaxWakesUnchanged, WaitingSince: c.since}
		if err := SaveSession(s.root, s.id, st); err != nil {
			t.Fatal(err)
		}
		runChain(t, c.name, s, c.owed, []chainStop{
			{false, true, 4, true},
			{true, true, 3, false},
			{true, true, 3, false},
			{false, true, 4, true},
			{true, true, 3, false},
		})
		got, err := LoadSession(context.Background(), s.root, s.id)
		if err != nil || got.Wakes != MaxWakesUnchanged {
			t.Errorf("%s: wake count %d (%v), want %d: a repeat let go adds nothing", c.name, got.Wakes, err, MaxWakesUnchanged)
		}
	}
}

// TestLookScheduledInTheChainIsNotCounted: a session blocked for owed work
// that then schedules its look is let go, and that release is not one of the
// two free wakes.
func TestLookScheduledInTheChainIsNotCounted(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	s := newSequence(t, awayRec(now, false), now)
	owed := owedOf(behindPR)
	runChain(t, "a look scheduled after the block", s, owed, []chainStop{
		{false, false, 2, true},
		{true, false, 5, true},
		{true, true, 3, false},
		{false, true, 3, false},
		{false, true, 3, false},
		{false, true, 4, true},
	})
}

// TestNoWakeAndChangedSetStillBlock: a repeat with no look is held as before,
// and a changed set is held with the whole text.
func TestNoWakeAndChangedSetStillBlock(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	s := newSequence(t, awayRec(now, false), now)
	owed := owedOf(behindPR)
	runChain(t, "no look", s, owed, []chainStop{
		{false, false, 2, true},
		{true, false, 5, true},
		{true, false, 5, true},
	})
	v := s.stop(owedOf(behindPR, unpushedBr), StopInput{StopHookActive: true, SessionCrons: wakeTen})
	if !v.Block || v.Row != 2 || !strings.Contains(v.Reason, "Also owed: ") || !strings.Contains(v.Reason, DeclinedCallLine()) {
		t.Errorf("a changed set: block %v row %d reason %q; want row 2 with the whole text", v.Block, v.Row, v.Reason)
	}
}

// TestChainOpenedByAnotherHoldGetsTheOwedText: stop_hook_active set by another
// hold (the findings list, a question, a check cut short) is not the owed text
// having been given.
func TestChainOpenedByAnotherHoldGetsTheOwedText(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	spentState := SessionState{Fingerprint: owed.Fingerprint(), Under: rec.Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Wakes: MaxWakesUnchanged}
	wake := func(active bool) StopInput { return StopInput{StopHookActive: active, SessionCrons: wakeTen} }
	wantOwed := func(name string, v Verdict) {
		t.Helper()
		if !v.Block || v.Row != 4 || !strings.Contains(v.Reason, "Next: pull request #12") {
			t.Errorf("%s: block %v row %d reason %q; want the owed text", name, v.Block, v.Row, v.Reason)
		}
	}

	// The findings list holds a stop the away check let go.
	st := spentState
	st.Wakes = MaxWakesUnchanged - 1
	first := judgeAt(t, rec, owed, wake(false), st, now)
	if first.Block {
		t.Fatalf("the last free wake was blocked: %s", first.Reason)
	}
	first = JudgeFindings(first, FindingsHold{Hold: true, Reason: "findings"}, wake(false), st, true)
	if !first.Block {
		t.Fatal("the fixture's findings hold did not hold")
	}
	// The held stop counted no wake, so the wake still lets the set go once.
	second := judgeAt(t, rec, owed, wake(true), first.State, now)
	if second.Block || second.Row != 3 {
		t.Errorf("after the findings hold: block %v row %d reason %q; want let go, the held stop having counted no wake", second.Block, second.Row, second.Reason)
	}
	third := judgeAt(t, rec, owed, wake(true), second.State, now)
	wantOwed("the wakes spent, in the chain the findings hold opened", third)
	if fourth := judgeAt(t, rec, owed, wake(true), third.State, now); fourth.Block {
		t.Errorf("the text given, the chain's next stop is still blocked: %s", fourth.Reason)
	}

	// An earlier chain gave the text; a new one opens on a question.
	said := judgeAt(t, rec, owed, wake(false), spentState, now)
	wantOwed("the earlier chain", said)
	q := wake(false)
	q.LastAssistantMessage = "Shall I merge it?"
	asked := judgeAt(t, rec, owed, q, said.State, now)
	if asked.Row != 1 || !asked.Block {
		t.Fatalf("the question: row %d block %v", asked.Row, asked.Block)
	}
	wantOwed("after the question", judgeAt(t, rec, owed, wake(true), asked.State, now))

	// An earlier chain gave the text; a new one opens on a reading cut short,
	// which lets the stop go, and another hold then continues it.
	cut := judgeAt(t, rec, Owed{Incomplete: true}, wake(false), said.State, now)
	st = said.State
	if cut.Save {
		st = cut.State
	}
	wantOwed("after a reading cut short", judgeAt(t, rec, owed, wake(true), st, now))
}

// TestRepeatTextIsShort: with the owed set unchanged, rows 4 and 5 give the
// count, the next item with its act and the tail, and nothing else.
func TestRepeatTextIsShort(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR, unpushedBr, failingPR, uncarried)
	owed.Notes = []string{"a note the first text carried", "another note"}
	owed.Dropped = []DroppedBranch{{Branch: "feat/dropped", Commits: 2}}
	for _, c := range []struct {
		name string
		in   StopInput
		row  int
		tail string
	}{
		{"row 4", StopInput{SessionCrons: wakeTen}, 4, "two wakes"},
		{"row 5", StopInput{}, 5, "schedule a look before"},
	} {
		st := SessionState{Fingerprint: owed.Fingerprint(), Under: rec.Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Wakes: MaxWakesUnchanged}
		v := judgeAt(t, rec, owed, c.in, st, now)
		if !v.Block || v.Row != c.row {
			t.Fatalf("%s: block %v row %d", c.name, v.Block, v.Row)
		}
		for _, want := range []string{"work is owed (4 items)", "Next: pull request #13", "push if your standing instruction allows", c.tail} {
			if !strings.Contains(v.Reason, want) {
				t.Errorf("%s: the repeat misses %q: %q", c.name, want, v.Reason)
			}
		}
		for _, bad := range []string{"a note the first", "another note", "Also owed", "declined", "dropped by your checklist"} {
			if strings.Contains(v.Reason, bad) {
				t.Errorf("%s: the repeat carries %q: %q", c.name, bad, v.Reason)
			}
		}
		if len(v.Reason) > 700 {
			t.Errorf("%s: the repeat is %d bytes, over 700: %q", c.name, len(v.Reason), v.Reason)
		}
		// Past the cap the person's line still names the owed work and what
		// the checklist dropped.
		st.Blocks = DefaultBlockCap
		in := c.in
		in.StopHookActive = true
		let := judgeAt(t, rec, owed, in, st, now)
		if let.Block || let.Row != c.row {
			t.Fatalf("%s past the cap: block %v row %d", c.name, let.Block, let.Row)
		}
		// The person's line is made from the whole text, so it carries what
		// the agent's short one leaves out.
		for _, want := range []string{"work is owed (4 items)", "Next: pull request #13", c.tail, "a note the first", "feat/dropped"} {
			if !strings.Contains(let.SystemMessage, want) {
				t.Errorf("%s past the cap: the person's line misses %q: %q", c.name, want, let.SystemMessage)
			}
		}
	}
}

var leftOutRe = regexp.MustCompile(`(\d+) parts? left out`)

// TestFirstTextIsBounded: a first text with many notes stays within the
// bound, cut at whole notes, keeping the next item, its act and the declined
// line, and saying how many parts it left out.
func TestFirstTextIsBounded(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	owed := owedOf(behindPR, unpushedBr)
	const notes = 40
	for i := 0; i < notes; i++ {
		owed.Notes = append(owed.Notes, fmt.Sprintf("note-%02d %s end-%02d.", i, strings.Repeat("x", 150), i))
	}
	v := judgeAt(t, awayRec(now, false), owed, StopInput{}, SessionState{}, now)
	if v.Row != 2 || len(v.Reason) > 2000 {
		t.Fatalf("row %d, %d bytes, want row 2 within 2000: %q", v.Row, len(v.Reason), v.Reason)
	}
	for _, want := range []string{"Next: pull request #12", "push if your standing instruction allows", DeclinedCallLine(), "Also owed: ", "note-00 "} {
		if !strings.Contains(v.Reason, want) {
			t.Errorf("the bounded text misses %q: %q", want, v.Reason)
		}
	}
	kept := strings.Count(v.Reason, "note-")
	if whole := strings.Count(v.Reason, "end-"); whole != kept {
		t.Errorf("%d notes begun, %d whole: a note was cut: %q", kept, whole, v.Reason)
	}
	m := leftOutRe.FindStringSubmatch(v.Reason)
	if m == nil {
		t.Fatalf("the text does not say how many parts were left out: %q", v.Reason)
	}
	if out, _ := strconv.Atoi(m[1]); out+kept != notes {
		t.Errorf("%d kept and %d said left out, of %d", kept, out, notes)
	}

	// A few notes all fit, each once, with no count of any left out.
	owed.Notes = []string{"first note.", "second note."}
	v = judgeAt(t, awayRec(now, false), owed, StopInput{}, SessionState{}, now)
	for _, want := range owed.Notes {
		if n := strings.Count(v.Reason, want); n != 1 {
			t.Errorf("%q appears %d times: %q", want, n, v.Reason)
		}
	}
	if leftOutRe.MatchString(v.Reason) {
		t.Errorf("nothing was left out, yet the text says so: %q", v.Reason)
	}
}

// TestManyHoldersGiveOneSentence: ten sessions holding branches are one
// sentence with a count, no id and no branch name, whether or not some of
// them share this checkout.
func TestManyHoldersGiveOneSentence(t *testing.T) {
	for _, shared := range []bool{false, true} {
		f := newFx(t)
		elsewhere := t.TempDir()
		live := []occupancy.Session{{ID: sessMe, Checkout: f.root}}
		var ids, branches []string
		for i := 0; i < 10; i++ {
			id, name := fmt.Sprintf("sess-holder-%d", i), fmt.Sprintf("feat/held-%d", i)
			f.git("branch", name)
			f.commitOn(name, "work on "+name, "")
			f.recordCreated(name, id)
			at := elsewhere
			if shared && i < 9 {
				at = f.root
			}
			live = append(live, occupancy.Session{ID: id, Checkout: at})
			ids, branches = append(ids, id), append(branches, name)
		}
		reads := 0
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.SessionID = sessMe
		o.LiveSessions = liveAs(&reads, live...)
		owed := f.readWith(o)
		notes := strings.Join(owed.Notes, "\n")
		if n := strings.Count(notes, "10 other live sessions hold work that is not owed here"); n != 1 {
			t.Errorf("shared %v: the holders' sentence appears %d times:\n%s", shared, n, notes)
		}
		for _, bad := range append(ids, branches...) {
			if strings.Contains(notes, bad) {
				t.Errorf("shared %v: the notes name %q:\n%s", shared, bad, notes)
			}
		}
		about := 0
		for _, n := range owed.Notes {
			if strings.Contains(n, "live session") {
				about++
			}
		}
		if about != 1 {
			t.Errorf("shared %v: %d notes speak of live sessions, want one:\n%s", shared, about, notes)
		}
		if got := strings.Contains(notes, "9 other live sessions share this checkout"); got != shared {
			t.Errorf("shared %v: the sharers' count said is %v:\n%s", shared, got, notes)
		}
	}
}

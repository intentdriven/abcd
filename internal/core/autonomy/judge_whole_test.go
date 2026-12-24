package autonomy

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// judge_whole_test.go — the short owed text stands in only for a whole one the
// session was given, and what is left out or held elsewhere is counted truly.

// TestSetNeverGivenWholeIsHeld: a set whose whole text no made block gave is
// held by row 2 with that text, a look scheduled or not, though the set was
// already seen: the cap let its first hold go, or a build that keeps no mark of
// it saved the state. It is short from then on.
func TestSetNeverGivenWholeIsHeld(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	before, owed := owedOf(behindPR), owedOf(behindPR, unpushedBr)
	whole := func(v Verdict) bool {
		return v.Block && v.Row == 2 && strings.Contains(v.Reason, DeclinedCallLine()) && strings.Contains(v.Reason, "Also owed: ")
	}
	for _, c := range []struct {
		name  string
		wakes int
		crons []SessionCron
	}{
		{"no look", 0, nil},
		{"a look, no free look spent", 0, wakeTen},
		{"a look, both free looks spent", MaxWakesUnchanged, wakeTen},
	} {
		s := newSequence(t, awayRec(now, false), now)
		st := SessionState{Fingerprint: before.Fingerprint(), WakeFingerprint: owed.CappedFingerprint(), Wakes: c.wakes, Blocks: DefaultBlockCap}
		if err := SaveSession(s.root, s.id, st); err != nil {
			t.Fatal(err)
		}
		if v := s.stop(owed, StopInput{StopHookActive: true}); v.Block || v.Row != 2 {
			t.Fatalf("%s: the changed set past the cap: block %v row %d, want let go at row 2", c.name, v.Block, v.Row)
		}
		if v := s.stop(owed, StopInput{SessionCrons: c.crons}); !whole(v) {
			t.Errorf("%s: the first block for the set: block %v row %d reason %q; want row 2 with the whole text", c.name, v.Block, v.Row, v.Reason)
		}
		// The chain after it: the text was given.
		v := s.stop(owed, StopInput{StopHookActive: true, SessionCrons: c.crons})
		if c.crons != nil && v.Block {
			t.Errorf("%s: the chain's next stop with a look held is blocked: %q", c.name, v.Reason)
		}
		if c.crons == nil && (!v.Block || v.Row != 5 || strings.Contains(v.Reason, DeclinedCallLine())) {
			t.Errorf("%s: the repeat: block %v row %d reason %q; want the short text", c.name, v.Block, v.Row, v.Reason)
		}
	}
	older := SessionState{Fingerprint: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint()}
	if v := judgeAt(t, awayRec(now, false), owed, StopInput{SessionCrons: wakeTen}, older, now); !whole(v) {
		t.Errorf("a state with no mark of a whole text: block %v row %d reason %q; want row 2 with the whole text", v.Block, v.Row, v.Reason)
	}
}

// TestSetGivenWholeIsHeldShort: a set whose whole text a block gave is held by
// row 2 with the short one, here where the conversation window ended between
// two chains; another set given whole in between earns it the whole one again.
func TestSetGivenWholeIsHeldShort(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	first, other := owedOf(behindPR), owedOf(behindPR, unpushedBr)
	s := newSequence(t, awayRec(now, false), now)
	if err := SaveSession(s.root, s.id, SessionState{PersonPromptAt: now.Add(-10 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if v := s.stop(first, StopInput{}); !v.Block || !strings.Contains(v.Reason, DeclinedCallLine()) {
		t.Fatalf("inside the window: block %v reason %q; want the whole text", v.Block, v.Reason)
	}
	v := s.stop(first, StopInput{SessionCrons: wakeTen})
	if !v.Block || v.Row != 2 || !strings.Contains(v.Reason, "Next: pull request #12") || strings.Contains(v.Reason, DeclinedCallLine()) {
		t.Errorf("after the window: block %v row %d reason %q; want row 2 with the short text", v.Block, v.Row, v.Reason)
	}
	for _, c := range []struct {
		name string
		owed Owed
	}{{"another set", other}, {"the first again", first}} {
		if v := s.stop(c.owed, StopInput{SessionCrons: wakeTen}); !v.Block || v.Row != 2 || !strings.Contains(v.Reason, DeclinedCallLine()) {
			t.Errorf("%s: block %v row %d reason %q; want row 2 with the whole text", c.name, v.Block, v.Row, v.Reason)
		}
	}
}

// TestOneWholeTextWhenTheWindowEndsInAChain: a whole text given inside the
// conversation window is not given again by the chain's next stop once the
// window has ended.
func TestOneWholeTextWhenTheWindowEndsInAChain(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	for _, c := range []struct {
		name  string
		crons []SessionCron
		row   int
		block bool
	}{
		{"a look held", wakeTen, 3, false},
		{"no look", nil, 5, true},
	} {
		s := newSequence(t, rec, now)
		if err := SaveSession(s.root, s.id, SessionState{PersonPromptAt: now.Add(-10 * time.Minute)}); err != nil {
			t.Fatal(err)
		}
		if v := s.stop(owed, StopInput{}); !v.Block || !strings.Contains(v.Reason, DeclinedCallLine()) {
			t.Fatalf("%s: inside the window: block %v reason %q; want the whole text", c.name, v.Block, v.Reason)
		}
		v := s.stop(owed, StopInput{StopHookActive: true, SessionCrons: c.crons})
		if v.Block != c.block || v.Row != c.row || strings.Contains(v.Reason, DeclinedCallLine()) {
			t.Errorf("%s: after the window: block %v row %d reason %q; want block %v row %d and no second whole text", c.name, v.Block, v.Row, v.Reason, c.block, c.row)
		}
	}
}

// TestConversationWindowChoosesWholeOrShort: inside the window a hold gives
// the whole text for a set whose whole text no block has given, and the short
// one after.
func TestConversationWindowChoosesWholeOrShort(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	given := judgeAt(t, rec, owed, StopInput{}, SessionState{}, now).State
	for _, c := range []struct {
		name  string
		st    SessionState
		whole bool
	}{
		{"never seen", SessionState{}, true},
		{"seen, never given whole", SessionState{Fingerprint: owed.Fingerprint()}, true},
		{"given whole", given, false},
	} {
		c.st.PersonPromptAt = now.Add(-time.Minute)
		v := judgeAt(t, rec, owed, StopInput{}, c.st, now)
		if !v.Block || strings.Contains(v.Reason, DeclinedCallLine()) != c.whole {
			t.Errorf("%s: block %v, want a whole text %v: %q", c.name, v.Block, c.whole, v.Reason)
		}
	}
}

// TestSharersAreNotReadAsHolders: the sessions sharing this checkout are
// counted apart from those holding work, and are not said to be the same.
func TestSharersAreNotReadAsHolders(t *testing.T) {
	f := newFx(t)
	f.git("branch", "feat/held")
	f.commitOn("feat/held", "work", "")
	f.recordCreated("feat/held", sessPeer)
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads,
		occupancy.Session{ID: sessMe, Checkout: f.root},
		occupancy.Session{ID: sessPeer, Checkout: t.TempDir()},
		occupancy.Session{ID: sessWT, Checkout: f.root})
	notes := strings.Join(f.readWith(o).Notes, "\n")
	want := "1 other live session holds work that is not owed here. Holding work or not, 1 other live session shares this checkout against one session per checkout"
	if !strings.Contains(notes, want) {
		t.Errorf("the notes do not say %q:\n%s", want, notes)
	}
}

// TestLeftOutIsCountedInParts: what is left out for length may be a note, the
// dropped branches or the list of other items, so it is counted by a word true
// of each.
func TestLeftOutIsCountedInParts(t *testing.T) {
	parts := []string{"A note.", "Dropped branches.", "Also owed: one."}
	if got, want := fitted(parts, 1, 0), " 3 parts left out for length."; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got, want := fitted([]string{strings.Repeat("x", 80)}, 1, 40), " 1 part left out for length."; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

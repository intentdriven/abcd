package autonomy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// judge_truth_test.go — a stop hold counts and marks only what the session was
// shown, and the texts say what could not be read.

// givenState is the state of a session whose set owed was given whole under rec.
func givenState(rec *Record, owed Owed) SessionState {
	return SessionState{Fingerprint: owed.Fingerprint(), Under: rec.Start, WholeSaid: owed.Fingerprint(), WakeFingerprint: owed.CappedFingerprint()}
}

// laterHolds are the holds that can turn the away check's answer into a block
// once Judge has given it.
func laterHolds(in StopInput, st SessionState) map[string]func(Verdict) Verdict {
	behind := Behind{Unlisted: []string{"branch:feat/x"}}
	findings := FindingsHold{Hold: true, Reason: "abcd findings: one", Short: "abcd findings: one"}
	checklistHold := func(v Verdict) Verdict {
		v, _, _ = JudgeChecklist(v, behind, in, st, true)
		return v
	}
	return map[string]func(Verdict) Verdict{
		"a checklist behind": checklistHold,
		"a findings hold":    func(v Verdict) Verdict { return JudgeFindings(v, findings, in, st, true) },
		"both":               func(v Verdict) Verdict { return JudgeFindings(checklistHold(v), findings, in, st, true) },
	}
}

// TestLaterHoldTakesBackTheWake: a stop row 3 let go and a later hold then
// held is no wake, so the count stands as it did before the release, in a new
// chain and for a changed set too.
func TestLaterHoldTakesBackTheWake(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	same := givenState(rec, owed)
	same.Wakes = 1
	changed := givenState(rec, owed)
	changed.Wakes, changed.WakeFingerprint = 1, "another set"
	for name, c := range map[string]struct {
		st   SessionState
		want int
	}{"the same set": {same, 1}, "a set changed in this check": {changed, 0}} {
		for _, active := range []bool{false, true} {
			in := StopInput{StopHookActive: active, SessionCrons: wakeTen}
			for hold, apply := range laterHolds(in, c.st) {
				v := judgeAt(t, rec, owed, in, c.st, now)
				if v.Block || v.Row != 3 || v.State.Wakes != c.want+1 {
					t.Fatalf("%s, %s: the fixture is row %d block %v wakes %d; want row 3 counting a wake", name, hold, v.Row, v.Block, v.State.Wakes)
				}
				got := apply(v)
				if !got.Block || got.State.Wakes != c.want {
					t.Errorf("%s, %s, active %v: block %v wakes %d; want held with %d", name, hold, active, got.Block, got.State.Wakes, c.want)
				}
			}
		}
	}
}

// TestLaterHoldOverAReleaseKeepsTheTextGiven: a later hold over a stop let go
// keeps the text marked as given in the chain, so the chain's next stop goes.
func TestLaterHoldOverAReleaseKeepsTheTextGiven(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	st := givenState(rec, owed)
	st.OwedSaid, st.Wakes = owed.Fingerprint(), MaxWakesUnchanged
	in := StopInput{StopHookActive: true, SessionCrons: wakeTen}
	for hold, apply := range laterHolds(in, st) {
		got := apply(judgeAt(t, rec, owed, in, st, now))
		if !got.Block || got.State.OwedSaid != owed.Fingerprint() || got.State.Wakes != MaxWakesUnchanged {
			t.Fatalf("%s: %+v; want held, the text still given and no wake added", hold, got)
		}
		if next := judgeAt(t, rec, owed, in, got.State, now); next.Block || next.Row != 3 {
			t.Errorf("%s: the next unchanged stop: block %v row %d; want let go", hold, next.Block, next.Row)
		}
	}
}

// TestOneStopCountsOnce: whatever row Judge answers and whatever holds meet it,
// one stop adds at most one to the continuation count, adds no wake where it is
// held, and records no stop that did not happen.
func TestOneStopCountsOnce(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	seen := givenState(rec, owed)
	seen.Blocks = 3
	said := seen
	said.OwedSaid, said.Wakes = owed.Fingerprint(), MaxWakesUnchanged
	spent := seen
	spent.Wakes = MaxWakesUnchanged
	none := SessionState{Blocks: 3, Under: rec.Start}
	const alarm = "~/go has gone."
	for _, c := range []struct {
		name  string
		owed  Owed
		st    SessionState
		crons []SessionCron
		last  string
		row   int
	}{
		{"a question", owed, seen, nil, "Shall I?", 1},
		{"a changed set", owed, none, nil, "Done.", 2},
		{"a wake counted", owed, seen, wakeTen, "Done.", 3},
		{"let go, the text given in this chain", owed, said, wakeTen, "Done.", 3},
		{"both wakes spent", owed, spent, wakeTen, "Done.", 4},
		{"no look", owed, seen, nil, "Done.", 5},
		{"nothing owed, a look", Owed{}, none, wakeTen, "Done.", 6},
		{"nothing owed, no look", Owed{}, none, nil, "Done.", 7},
	} {
		in := StopInput{StopHookActive: true, SessionCrons: c.crons, LastAssistantMessage: c.last}
		base := judgeAt(t, rec, c.owed, in, c.st, now)
		if base.Row != c.row {
			t.Fatalf("%s: the fixture is row %d, want %d", c.name, base.Row, c.row)
		}
		a := JudgeAlarm(alarm, rec, in, c.st, now)
		if !a.Block || a.Reason != "abcd: "+alarm || a.State.Blocks != c.st.Blocks+1 || a.State.Wakes != c.st.Wakes || a.Stop != nil ||
			a.State.OwedSaid != c.st.OwedSaid || a.State.WholeSaid != c.st.WholeSaid || a.State.Fingerprint != c.st.Fingerprint {
			t.Errorf("%s, the alarm: %+v; want the alarm alone, one count, nothing marked or recorded", c.name, a)
		}
		later := JudgeAlarm(alarm, rec, in, a.State, now)
		if later.Block || later.Stop == nil || later.Stop.Kind != StopAlarm || later.State.Wakes != c.st.Wakes {
			t.Errorf("%s, the alarm again: %+v; want let go and recorded as the alarm", c.name, later)
		}
		for hold, apply := range laterHolds(in, c.st) {
			got := apply(base)
			if !got.Block || got.State.Blocks != c.st.Blocks+1 || got.Stop != nil {
				t.Errorf("%s, %s: block %v blocks %d stop %+v; want held, counted once, nothing recorded", c.name, hold, got.Block, got.State.Blocks, got.Stop)
			}
			wakes := base.State.Wakes
			if !base.Block && c.row == 3 {
				wakes = c.st.Wakes
			}
			if got.State.Wakes != wakes {
				t.Errorf("%s, %s: wakes %d, want %d", c.name, hold, got.State.Wakes, wakes)
			}
		}
	}
}

// TestJudgeAlarm: the alarm holds a stop once for a session, alone; then the
// stop goes, recorded as the alarm's. Another alarm, or the same under another
// record, holds again, and a hold the cap refuses marks nothing.
func TestJudgeAlarm(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	const alarm = "~/go has gone."
	st := SessionState{OwedSaid: "a set", WholeSaid: "a set", PersonPromptAt: now.Add(-time.Minute)}
	in := StopInput{SessionCrons: wakeTen}
	// A recent prompt of the person's does not let it pass: the agent, which
	// has to stop starting programs, reads a held stop's reason, while the
	// line of a stop let go reaches the person alone. The whole text's mark
	// stays. A stop the host does not continue opens a new chain.
	first := JudgeAlarm(alarm, rec, in, st, now)
	if !first.Save || !first.Block || first.Row != 0 || first.Reason != "abcd: "+alarm || first.State.State != StateWorking ||
		first.State.Blocks != 1 || first.State.OwedSaid != "" || first.State.WholeSaid != "a set" || first.State.AlarmHeldFor == "" {
		t.Fatalf("the first time: %+v", first)
	}
	if len(first.State.CronPrompts) != 1 {
		t.Errorf("the wakes of the alarm's turn were not kept: %v", first.State.CronPrompts)
	}
	next := JudgeAlarm(alarm, rec, StopInput{StopHookActive: true}, first.State, now)
	if !next.Save || next.Block || next.Reason != "" || next.SystemMessage != "abcd: "+alarm || next.Stop == nil || next.Stop.Kind != StopAlarm ||
		next.Stop.PossiblyForcedByCap || next.State.State != StateStopped || next.State.Blocks != 0 {
		t.Errorf("the second time: %+v", next)
	}
	if line := stopLine(*next.Stop); !strings.Contains(line, "home-folder alarm") {
		t.Errorf("the recorded stop reads %q", line)
	}
	if v := JudgeAlarm(alarm+" ~/Documents too.", rec, in, next.State, now); !v.Block {
		t.Errorf("a second folder gone missing was not held for: %+v", v)
	}
	later := awayRec(now.Add(time.Minute), false)
	if v := JudgeAlarm(alarm, later, in, next.State, now.Add(time.Minute)); !v.Block {
		t.Errorf("the alarm under a record set later was not held for: %+v", v)
	}
	capped := JudgeAlarm(alarm, rec, StopInput{StopHookActive: true, Cap: 3}, SessionState{Blocks: 3}, now)
	if capped.Block || capped.State.AlarmHeldFor != "" || capped.Stop == nil || !capped.Stop.PossiblyForcedByCap || capped.SystemMessage != "abcd: "+alarm {
		t.Errorf("past the cap: %+v; want let go, not marked as held", capped)
	}
}

// TestTheWholeMarkBelongsToItsRecord: a set given whole under one away record is
// given whole again under another.
func TestTheWholeMarkBelongsToItsRecord(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	owed := owedOf(behindPR)
	st := givenState(rec, owed)
	in := StopInput{SessionCrons: wakeTen}
	if v := judgeAt(t, rec, owed, in, st, now); v.Block || v.Row != 3 {
		t.Fatalf("under the same record: block %v row %d; want let go", v.Block, v.Row)
	}
	later := awayRec(now.Add(time.Minute), false)
	v := judgeAt(t, later, owed, in, st, now.Add(time.Minute))
	if !v.Block || v.Row != 2 || !strings.Contains(v.Reason, DeclinedCallLine()) || !v.State.Under.Equal(later.Start) {
		t.Errorf("under a new record: block %v row %d reason %q; want the whole text", v.Block, v.Row, v.Reason)
	}
}

// TestTheWindowAndTheAwayCheckSeeOneOwedSet: under --hold-pushes a branch handed
// back is owed in neither, so a set given whole stays given across a window, and
// every verdict of either carries the hand-back to record.
func TestTheWindowAndTheAwayCheckSeeOneOwedSet(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	s := newSequence(t, awayRec(now, true), now)
	owed := Owed{Items: []OwedItem{behindPR}, HandedBack: []OwedItem{unpushedBr}}
	handed := func(where string, v Verdict) {
		t.Helper()
		if len(v.HandBacks) != 1 || v.HandBacks[0].Branch != unpushedBr.Branch {
			t.Errorf("%s: hand-backs %+v; want %s", where, v.HandBacks, unpushedBr.Branch)
		}
	}
	v := s.stop(owed, StopInput{})
	if !v.Block || !strings.Contains(v.Reason, DeclinedCallLine()) {
		t.Fatalf("away: block %v reason %q; want the whole text", v.Block, v.Reason)
	}
	handed("away", v)
	st, err := LoadSession(context.Background(), s.root, s.id)
	if err != nil {
		t.Fatal(err)
	}
	st.PersonPromptAt = s.now.Add(-time.Minute)
	if err := SaveSession(s.root, s.id, st); err != nil {
		t.Fatal(err)
	}
	handed("inside the window, a wake held", judgeAt(t, s.rec, owed, StopInput{SessionCrons: wakeTen}, st, s.now))
	handed("inside the window, nothing owed", judgeAt(t, s.rec, Owed{HandedBack: owed.HandedBack}, StopInput{}, st, s.now))
	v = s.stop(owed, StopInput{})
	if !v.Block || strings.Contains(v.Reason, DeclinedCallLine()) || strings.Contains(v.Reason, "feat/unpushed") {
		t.Errorf("inside the window: block %v reason %q; want the short text over the same set", v.Block, v.Reason)
	}
	handed("inside the window, held", v)
	s.now = s.now.Add(time.Hour)
	if v := s.stop(owed, StopInput{SessionCrons: wakeTen}); v.Block || v.Row != 3 {
		t.Errorf("after the window: block %v row %d reason %q; want let go", v.Block, v.Row, v.Reason)
	}
}

// TestNothingOwedSaysWhatWasNotRead: where nothing is owed, or a stop is let go
// with a line, the line says which sources of owed work were not read.
func TestNothingOwedSaysWhatWasNotRead(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	const pulls = "the pull requests were not read (gh: HTTP 502), so the check judged from disk alone"
	const quiet = "the live sessions could not be read (no table), so no item was left out as another session's"
	const said = "the pull requests were not read"
	owed := Owed{Notes: []string{pulls, quiet}, Unread: []string{pulls}}
	st := SessionState{Under: rec.Start}
	v := judgeAt(t, rec, owed, StopInput{SessionCrons: wakeTen}, st, now)
	if v.Row != 6 || !strings.Contains(v.SystemMessage, said) || strings.Contains(v.SystemMessage, "live sessions") {
		t.Errorf("row 6: %d %q", v.Row, v.SystemMessage)
	}
	v = judgeAt(t, rec, owed, StopInput{}, st, now)
	if v.Row != 7 || !strings.Contains(v.Reason, said) || strings.Contains(v.Reason, "live sessions") {
		t.Errorf("row 7: %d %q", v.Row, v.Reason)
	}
	released := Owed{Items: []OwedItem{behindPR}, Notes: []string{pulls}, Unread: []string{pulls}}
	v = judgeAt(t, rec, released, StopInput{SessionCrons: wakeTen}, givenState(rec, released), now)
	if v.Row != 3 || v.Block || !strings.Contains(v.SystemMessage, said) {
		t.Errorf("row 3: %d %v %q", v.Row, v.Block, v.SystemMessage)
	}
	capped := StopInput{StopHookActive: true, LastAssistantMessage: "Shall I?", Cap: 1}
	for name, crons := range map[string][]SessionCron{"a look": wakeTen, "no look": nil} {
		in := capped
		in.SessionCrons = crons
		v = judgeAt(t, rec, owed, in, SessionState{Under: rec.Start, Blocks: 1}, now)
		if v.Block || !strings.Contains(v.SystemMessage, said) {
			t.Errorf("a question past the cap, %s: block %v line %q", name, v.Block, v.SystemMessage)
		}
	}
	v = judgeAt(t, rec, owed, StopInput{StopHookActive: true, Cap: 1}, SessionState{Under: rec.Start, Blocks: 1}, now)
	if v.Block || !strings.Contains(v.SystemMessage, said) {
		t.Errorf("row 7 past the cap: %q", v.SystemMessage)
	}
	// Present, the line stays as it was.
	if v = judgeAt(t, nil, owed, StopInput{}, SessionState{}, now); v.SystemMessage != "" {
		t.Errorf("present: %q", v.SystemMessage)
	}
	// Too many to say are counted, and the line stays within its bound.
	var many []string
	for i := range 6 {
		many = append(many, fmt.Sprintf("source %d was not read %s", i, strings.Repeat("x", 400)))
	}
	v = judgeAt(t, rec, Owed{Notes: many, Unread: many}, StopInput{SessionCrons: wakeTen}, st, now)
	if len(v.SystemMessage) > maxStopLine || !strings.Contains(v.SystemMessage, "source 0") || !strings.Contains(v.SystemMessage, "more not said here") {
		t.Errorf("many unread: %d bytes: %q", len(v.SystemMessage), v.SystemMessage)
	}
}

// TestTheWindowSaysWhatWasNotRead: a stop let go inside the conversation window
// with nothing owed names what was not read, as an away one does.
func TestTheWindowSaysWhatWasNotRead(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	const pulls = "the pull requests were not read (gh: HTTP 502), so the check judged from disk alone"
	talking := SessionState{Under: rec.Start, PersonPromptAt: now.Add(-time.Minute)}
	v := judgeAt(t, rec, Owed{Notes: []string{pulls}, Unread: []string{pulls}}, StopInput{}, talking, now)
	if v.Block || v.Row != 0 || !strings.Contains(v.SystemMessage, "Not all was read") || !strings.Contains(v.SystemMessage, "the pull requests were not read") {
		t.Errorf("inside the window: block %v row %d line %q", v.Block, v.Row, v.SystemMessage)
	}
}

// TestWorkJudgedNotOwedIsNotCalledUnread: a branch read and judged perhaps
// another session's is named where nothing is owed, without saying that not all
// was read; a listing that was not read is still said so beside it.
func TestWorkJudgedNotOwedIsNotCalledUnread(t *testing.T) {
	f := newFx(t)
	f.storeWorktreeWith("feat/peer", "peer-wt")
	f.recordCreated("feat/peer", "")
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	// The peer started in a worktree of its own, so no checkout is shared.
	peer := filepath.Join(t.TempDir(), "peer-home")
	f.git("worktree", "add", "-q", "--detach", peer)
	o.LiveSessions = liveAs(&reads,
		occupancy.Session{ID: sessMe, Checkout: f.root},
		occupancy.Session{ID: sessPeer, Checkout: peer})
	const named = "Possibly another session's, so not owed: feat/peer (leave it unless this session made it)."
	const unread = "Not all was read"
	judge := func(owed Owed, crons []SessionCron) Verdict {
		return judgeAt(t, o.Record, owed, StopInput{SessionID: sessMe, SessionCrons: crons}, SessionState{Under: o.Record.Start}, f.now)
	}

	owed := f.readWith(o)
	if len(owed.Items) != 0 || len(owed.Unread) != 0 {
		t.Fatalf("items %s unread %q; want nothing owed and all read", describe(owed), owed.Unread)
	}
	if v := judge(owed, nil); v.Row != 7 || !strings.Contains(v.Reason, named) || strings.Contains(v.Reason, unread) {
		t.Errorf("row 7: %d %q", v.Row, v.Reason)
	}
	if v := judge(owed, wakeTen); v.Row != 6 || v.SystemMessage != "abcd: "+named {
		t.Errorf("row 6: %d %q", v.Row, v.SystemMessage)
	}

	f.forge.err = fmt.Errorf("gh: HTTP 502")
	v := judge(f.readWith(o), wakeTen)
	lead, after := strings.Index(v.SystemMessage, unread), strings.Index(v.SystemMessage, named)
	if lead < 0 || after < lead || !strings.Contains(v.SystemMessage, "the pull requests were not read") {
		t.Errorf("a failed listing beside it: %q", v.SystemMessage)
	}
}

// TestUnreadableChecklistIsNotAnEmptyOne: a list that was not read is said to be
// unread; the note never says that it is behind or does not list the work, names
// the owned work once, advises no write to it, and reaches the next prompt.
func TestUnreadableChecklistIsNotAnEmptyOne(t *testing.T) {
	owned := []OwnedRef{{Ref: "branch:feat/a"}, {Ref: "iss-2611100900000001"}}
	const reason = "No checklist to show: checklist.json does not decode as one v1 checklist, and checklist.last-good.json is absent."
	b := CheckBehind(owned, checklist.Result{Source: checklist.FromNothing, Unread: true, Reason: reason})
	note := b.Note()
	for _, want := range []string{"could not be read", reason, "Write nothing to it", "branch:feat/a", "iss-2611100900000001"} {
		if !strings.Contains(note, want) {
			t.Errorf("the note does not say %q: %s", want, note)
		}
	}
	for _, never := range []string{"is behind", "does not list", "checklist add", "checklist set"} {
		if strings.Contains(note, never) {
			t.Errorf("the note says %q: %s", never, note)
		}
	}
	if !strings.HasPrefix(note, "abcd: your checklist could not be read. "+reason) {
		t.Errorf("the note does not open on the unread list and its reason: %s", note)
	}
	if n := strings.Count(strings.ToLower(note), "work this session owns"); n != 1 {
		t.Errorf("the note names the owned work %d times, want once: %s", n, note)
	}
	// The note left for the next prompt is read back as abcd's own.
	keeps := func(note string) {
		t.Helper()
		root := t.TempDir()
		if err := SaveSession(root, "s-1", SessionState{ChecklistNote: note}); err != nil {
			t.Fatal(err)
		}
		if got, err := TakeChecklistNote(context.Background(), root, "s-1"); err != nil || got != note {
			t.Errorf("the note did not come back whole (%d bytes of %d): %v", len(got), len(note), err)
		}
	}
	keeps(note)
	if b.Fingerprint() == CheckBehind(owned, checklist.Result{Source: checklist.FromNothing}).Fingerprint() {
		t.Error("an unread list and a list never written are one set")
	}
	if got := CheckBehind(nil, checklist.Result{Source: checklist.FromNothing, Unread: true, Reason: reason}); !got.Empty() || got.Note() != "" {
		t.Errorf("nothing owned: %+v", got)
	}
	var many []OwnedRef
	for i := range 40 {
		many = append(many, OwnedRef{Ref: fmt.Sprintf("branch:%s-%d", strings.Repeat("a", 200), i)})
	}
	long := CheckBehind(many, checklist.Result{Source: checklist.FromNothing, Unread: true, Reason: strings.Repeat("why ", 3000)})
	if n := long.Note(); len(n) > maxNoteBytes || !strings.Contains(n, many[0].Ref) || !strings.Contains(n, "Write nothing to it") {
		t.Errorf("a long note: %d bytes", len(n))
	}
	keeps(long.Note())
}

// TestTheReadingMarksWhatItDidNotRead: a failed listing is marked unread, and a
// checklist that could not be read is noted, not marked, and named to the
// session as unread.
func TestTheReadingMarksWhatItDidNotRead(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/live")
	f.recordCreated("feat/live", sessMe)
	if err := os.WriteFile(filepath.Join(f.root, filepath.FromSlash(checklist.FileRelPath)), []byte(`{"unknown_key":1}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.forge.err = fmt.Errorf("gh: HTTP 502")
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads, occupancy.Session{ID: sessMe, Checkout: f.root})
	owed := f.readWith(o)
	if len(owed.Unread) != 1 || !strings.Contains(owed.Unread[0], "the pull requests were not read") {
		t.Errorf("unread = %q; want the failed listing alone", owed.Unread)
	}
	if notes := strings.Join(owed.Notes, "\n"); !strings.Contains(notes, "checklist could not be read") || !strings.Contains(notes, "owed again") {
		t.Errorf("notes = %q; want the unread checklist noted, and what it dropped owed again", notes)
	}
	if owed.Checklist == nil {
		t.Fatal("the reading read no checklist")
	}
	note := CheckBehind(owed.Owned, *owed.Checklist).Note()
	if !strings.Contains(note, "could not be read") || strings.Contains(note, "does not list") || !strings.Contains(note, "branch:feat/live") {
		t.Errorf("the note over the reading: %q", note)
	}
}

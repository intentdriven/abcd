package autonomy

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

func shownText(t *testing.T, st Store) string {
	t.Helper()
	rec := mustRead(t, st)
	return strings.Join(append(st.ShownNotes(rec), rec.Lines()...), "\n")
}

// TestThePersonsBackSetsAsideExtrasItCannotRead: the person's close over an
// unreadable extras.json keeps it and writes their own closing, so nothing
// waits for an acknowledgement afterwards.
func TestThePersonsBackSetsAsideExtrasItCannotRead(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	mustWrite(t, filepath.Join(st.Dir(), ExtrasFile), []byte("{"))
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if kept := keptCopies(st, ExtrasFile); len(kept) != 1 {
		t.Errorf("kept copies of extras.json: %v, want one; notes %q", kept, res.Notes)
	}
	if rec := mustRead(t, st); rec.Unacknowledged() {
		t.Errorf("the person's own close waits for an acknowledgement: %+v", rec.Closed)
	}
}

// TestAnOlderBuildsSetKeepsWhatAnUnreadClosingHeld: the notes of a record the
// person had not read, and the directories its close found missing, are
// named on the record that replaced it.
func TestAnOlderBuildsSetKeepsWhatAnUnreadClosingHeld(t *testing.T) {
	root, o, dir := watchedAway(t)
	st := storeFor(t, root, o)
	mustRemove(t, st.RecordPath())
	mustWrite(t, st.RecordPath(), []byte("{"))
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(time.Minute))
	if text := shownText(t, st); !strings.Contains(text, RecordFile+".unreadable-") {
		t.Errorf("the replaced record's note naming the kept copy is lost:\n%s", text)
	}

	root, o, dir = watchedAway(t)
	st = storeFor(t, root, o)
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(time.Minute))
	if text := shownText(t, st); !strings.Contains(text, "watched") || !strings.Contains(text, "found missing") {
		t.Errorf("the replaced close's missing directory is lost:\n%s", text)
	}
}

// TestAnOlderBuildsCloseOverOpenStepsReadsAsCloserUnknown: an older abcd's
// back keeps no mark, so a record it closed with open steps waits for the
// person's acknowledgement and is carried by the next set.
func TestAnOlderBuildsCloseOverOpenStepsReadsAsCloserUnknown(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	olderBuildCloses(t, st, o.now())
	if rec := mustRead(t, st); !rec.Unacknowledged() {
		t.Errorf("a close with no closer known reads as the person's: %+v", rec.Closed)
	}
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	openStep(t, mustRead(t, st), "publish the release")
}

// TestThePersonsOwnCloseIsNotCalledUnacknowledged: a record that carried an
// agent's close and that the person then closed is not reported, after an
// older abcd's set, as one they have not acknowledged.
func TestThePersonsOwnCloseIsNotCalledUnacknowledged(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := Back(root, Caller{}, after(o, 2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(3*time.Minute))
	if text := shownText(t, st); strings.Contains(text, "not acknowledged") {
		t.Errorf("the person's own close is called unacknowledged:\n%s", text)
	}
}

// TestANoteOnAClosedRecordIsPrintedOnce: the person's back prints a note and
// stores it as printed; where that cannot be written the back is not refused
// and says so.
func TestANoteOnAClosedRecordIsPrintedOnce(t *testing.T) {
	closed := func(t *testing.T) (string, Options, Store) {
		root, o := awayFor(t)
		st := storeFor(t, root, o)
		if _, err := queueAndSettle(t, root, o, 3, "dcn-x"); err != nil {
			t.Fatal(err)
		}
		if _, err := Back(root, Caller{}, o); err != nil {
			t.Fatal(err)
		}
		mustRemove(t, filepath.Join(st.Dir(), SettledFile))
		return root, o, st
	}
	root, o, st := closed(t)
	for i, want := range []bool{true, false} {
		res, err := Back(root, Caller{}, after(o, time.Duration(i+1)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(strings.Join(res.Notes, "\n"), SettledFile); got != want {
			t.Errorf("back %d: the note said is %v, want %v: %q", i+1, got, want, res.Notes)
		}
	}
	if notes := st.ShownNotes(mustRead(t, st)); len(notes) != 0 {
		t.Errorf("bare mode still says %q", notes)
	}

	root, o, st = closed(t)
	mustChmod(t, st.Dir(), 0o500)
	t.Cleanup(func() { _ = os.Chmod(st.Dir(), 0o700) })
	res, err := Back(root, Caller{}, after(o, time.Minute))
	if err != nil {
		t.Fatalf("a failed write after printing refused the back: %v", err)
	}
	if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, SettledFile) || !strings.Contains(notes, "shown again") {
		t.Errorf("notes %q, want the note and one that it will be shown again", res.Notes)
	}
}

// TestAnUnlockedAgentsBackKeepsItsMarkOverAStalledWriter: a writer that wrote
// extras.json between an unlocked close's writes leaves no agent mark there;
// the close writes it again.
func TestAnUnlockedAgentsBackKeepsItsMarkOverAStalledWriter(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	stalled := mustFile(t, filepath.Join(st.Dir(), ExtrasFile))
	was := unlockedWritten
	t.Cleanup(func() { unlockedWritten = was })
	wrote := false
	unlockedWritten = func() {
		if !wrote {
			wrote = true
			mustWrite(t, filepath.Join(st.Dir(), ExtrasFile), stalled)
		}
	}
	held, release := make(chan struct{}), make(chan struct{})
	done := make(chan error)
	go func() {
		done <- fsutil.WithFileLock(st.LockPath(), time.Second, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	res, err := Back(root, pathsAgent, o)
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil || !wrote {
		t.Fatalf("back without the lock: %v, notes %q", err, res.Notes)
	}
	if rec := mustRead(t, st); !rec.Unacknowledged() || rec.Closed.Session != pathsAgent.Session {
		t.Errorf("the agent's close lost its mark: %+v", rec.Closed)
	}
}

// TestARemovedRecordWithNothingQueuedIsNamed: an unclosed record that held a
// watch and no step is still named when record.json is gone.
func TestARemovedRecordWithNothingQueuedIsNamed(t *testing.T) {
	root, o, _ := watchedAway(t)
	st := storeFor(t, root, o)
	mustRemove(t, st.RecordPath())
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if all := strings.Join(append(res.Lines, res.Notes...), "\n"); !strings.Contains(all, "was missing") {
		t.Errorf("back says nothing of the removed record: %q", all)
	}
}

// TestBackNamesASettledFileItCannotRead: with record.json and settled.json
// both unreadable, the person's back names both.
func TestBackNamesASettledFileItCannotRead(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	mustWrite(t, st.RecordPath(), []byte("{"))
	mustWrite(t, filepath.Join(st.Dir(), SettledFile), []byte("{"))
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, SettledFile) {
		t.Errorf("notes do not name settled.json: %q", res.Notes)
	}
}

// TestBackNamesTheCopiesKeptBefore: a later back that finds the record
// unreadable or absent names the copies earlier ones kept.
func TestBackNamesTheCopiesKeptBefore(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, st Store){
		"unreadable": func(t *testing.T, st Store) { mustWrite(t, st.RecordPath(), []byte("{")) },
		"absent":     func(t *testing.T, st Store) { mustRemove(t, st.RecordPath()) },
	} {
		t.Run(name, func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			queueClassed(t, root, "publish the release", o)
			mustWrite(t, st.RecordPath(), []byte("{"))
			if _, err := Back(root, pathsAgent, o); err != nil {
				t.Fatal(err)
			}
			first := keptCopies(st, RecordFile)
			if len(first) != 1 {
				t.Fatalf("kept copies %v, want one", first)
			}
			spoil(t, st)
			res, err := Back(root, Caller{}, after(o, time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			if all := strings.Join(append(res.Lines, res.Notes...), "\n"); !strings.Contains(all, filepath.Base(first[0])) {
				t.Errorf("the earlier copy %s is not named: %q", filepath.Base(first[0]), all)
			}
		})
	}
}

// TestAnAgentsBackThatCannotReadItsClosingBackIsRefused: in a folder another
// account can write, the closing an agent would leave cannot be read, so the
// close is refused and every file is as it was.
func TestAnAgentsBackThatCannotReadItsClosingBackIsRefused(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	before := mustFile(t, st.RecordPath())
	mustChmod(t, st.Dir(), 0o777)
	t.Cleanup(func() { _ = os.Chmod(st.Dir(), 0o700) })
	if _, err := Back(root, pathsAgent, o); !errors.Is(err, ErrMarkNotKept) {
		t.Fatalf("back: err %v, want ErrMarkNotKept", err)
	}
	if !bytes.Equal(mustFile(t, st.RecordPath()), before) || len(keptCopies(st, RecordFile)) != 0 {
		t.Errorf("the refused close changed the record or left copies %v", keptCopies(st, RecordFile))
	}
}

// TestAnAgentsCloseCarriedByASetIsSaid: after an agent's session ends the
// mode and sets it again, bare mode and the person's back say it had ended.
func TestAnAgentsCloseCarriedByASetIsSaid(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	if notes := strings.Join(st.ShownNotes(mustRead(t, st)), "\n"); !strings.Contains(notes, pathsAgent.Session) {
		t.Errorf("bare mode does not say the agent's close: %q", notes)
	}
	res, err := Back(root, Caller{}, after(o, 2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, pathsAgent.Session) {
		t.Errorf("the person's back does not say the agent's close: %q", res.Notes)
	}
}

// TestASetThatShortensTheWindowOrDropsTheHoldIsNoted.
func TestASetThatShortensTheWindowOrDropsTheHoldIsNoted(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := SetAway(root, "", true, o); err != nil {
		t.Fatal(err)
	}
	until := o.now().Add(time.Hour).Format(time.RFC3339)
	if _, err := SetAway(root, until, false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(mustRead(t, st).Lines(), "\n"); !strings.Contains(lines, "earlier than") || !strings.Contains(lines, "hold on pushes") {
		t.Errorf("no note of the shorter window and the dropped hold:\n%s", lines)
	}
}

// TestALapsedRecordHoldingOnlyNotesHasAPromptLine.
func TestALapsedRecordHoldingOnlyNotesHasAPromptLine(t *testing.T) {
	r := &Record{Notices: []string{"something was kept aside"}}
	if r.LapsedLine(false) == "" || r.LapsedSessionLine(false) == "" {
		t.Error("a lapsed record holding a note gives no prompt line")
	}
}

// TestBacksNotesAreCleaned: a stored note reaches back's notes with no escape.
func TestBacksNotesAreCleaned(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	mustRemove(t, filepath.Join(st.Dir(), ExtrasFile))
	// The read finds extras.json gone and notes it; a queued step stores both.
	queueClassed(t, root, "publish the release", o)
	p := filepath.Join(st.Dir(), ExtrasFile)
	raw := mustFile(t, p)
	spoiled := bytes.Replace(raw, []byte("is missing"), []byte(`is \u001b[2Jmissing`), 1)
	if bytes.Equal(raw, spoiled) {
		t.Fatalf("no note to spoil:\n%s", raw)
	}
	mustWrite(t, p, spoiled)
	olderBuildCloses(t, st, o.now())
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	notes := strings.Join(res.Notes, "\n")
	if !strings.Contains(notes, "missing") || strings.ContainsRune(notes, '\x1b') {
		t.Errorf("back's notes: %q", notes)
	}
}

// TestASetCutShortKeepsItsSentinelNote: the sentinel is laid anew before
// record.json is written, so the note that it had gone is read even when that
// write never happened.
func TestASetCutShortKeepsItsSentinelNote(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	mustRemove(t, st.SentinelPath())
	before := mustFile(t, st.RecordPath())
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), before)
	if lines := strings.Join(mustRead(t, st).Lines(), "\n"); !strings.Contains(lines, "sentinel") {
		t.Errorf("the note about the sentinel is lost:\n%s", lines)
	}
}

// TestTheAlarmOverAnUnknownCloserDoesNotNameAnAgent.
func TestTheAlarmOverAnUnknownCloserDoesNotNameAnAgent(t *testing.T) {
	now := time.Now()
	rec := &Record{Closed: &Closing{At: now, MarkLost: true}}
	got := awayWords(rec, now, "a directory is gone.")
	if strings.Contains(got, "agent's session ended") || !strings.Contains(got, "is not known") {
		t.Errorf("alarm = %q", got)
	}
}

// TestRepeatedSetsPushOutNoOlderNote: each kind of note a set writes replaces
// the one before it.
func TestRepeatedSetsPushOutNoOlderNote(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	mustRemove(t, st.SentinelPath())
	for i := 1; i <= noticesKept+2; i++ {
		until := o.now().Add(time.Duration(40-i) * time.Hour).Format(time.RFC3339)
		if _, err := SetAway(root, until, i%2 == 0, after(o, time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	notes := strings.Join(mustRead(t, st).Notices, "\n")
	if !strings.Contains(notes, "sentinel") || strings.Count(notes, "earlier than") != 1 || strings.Count(notes, "hold on pushes") > 1 {
		t.Errorf("notes after repeated sets:\n%s", notes)
	}
}

// TestAnUnlockedBackLeavesAnAcknowledgementAlone: writing the agent's mark
// again never replaces an acknowledgement made in between.
func TestAnUnlockedBackLeavesAnAcknowledgementAlone(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	was := unlockedWritten
	t.Cleanup(func() { unlockedWritten = was })
	wrote := false
	unlockedWritten = func() {
		if wrote {
			return
		}
		wrote = true
		rec := mustRead(t, st)
		rec.Closed.Agent, rec.Closed.MarkLost = false, true
		rec.Closed.Acknowledged = &Acknowledging{By: "alice", At: o.now()}
		if err := st.writeExtras(rec); err != nil {
			t.Fatal(err)
		}
	}
	held, release := make(chan struct{}), make(chan struct{})
	done := make(chan error)
	go func() {
		done <- fsutil.WithFileLock(st.LockPath(), time.Second, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	_, err := Back(root, pathsAgent, o)
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil || !wrote {
		t.Fatalf("back without the lock: %v", err)
	}
	if rec := mustRead(t, st); rec.Closed.Acknowledged == nil {
		t.Errorf("the acknowledgement is gone: %+v", rec.Closed)
	}
}

// TestARefusedCloseLeavesNoNewExtrasFile.
func TestARefusedCloseLeavesNoNewExtrasFile(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	mustRemove(t, filepath.Join(st.Dir(), ExtrasFile))
	mustChmod(t, st.Dir(), 0o777)
	t.Cleanup(func() { _ = os.Chmod(st.Dir(), 0o700) })
	if _, err := Back(root, pathsAgent, o); !errors.Is(err, ErrMarkNotKept) {
		t.Fatalf("back: err %v, want ErrMarkNotKept", err)
	}
	if _, err := os.Lstat(filepath.Join(st.Dir(), ExtrasFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the refused close left an extras.json: %v", err)
	}
}

// TestAnUnknownCloserIsNotCalledAnAgent, and the folders its close found
// missing are a note of their own.
func TestAnUnknownCloserIsNotCalledAnAgent(t *testing.T) {
	c := &Closing{At: time.Now(), MarkLost: true, HomeDirsMissing: []string{`"gone" (gone)`}}
	r := &Record{}
	r.leftBehind(&extrasDoc{Closed: c})
	if len(r.Notices) != 2 || !strings.HasPrefix(r.Notices[1], "When the away mode was closed") {
		t.Fatalf("notes = %q, want the close and then its missing folders", r.Notices)
	}
	for _, words := range []string{carriedWords(c), r.Notices[0]} {
		if strings.Contains(words, "an agent's session (") || !strings.Contains(words, "is not known") {
			t.Errorf("words = %q", words)
		}
	}
}

// TestOnlyAbcdsOwnCopyNamesAreListed.
func TestOnlyAbcdsOwnCopyNamesAreListed(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	own := RecordFile + asideKept + "20261223T100000Z-2"
	for _, n := range []string{own, "notes.kept-by-hand", RecordFile + asideUnreadable + "old"} {
		mustWrite(t, filepath.Join(st.Dir(), n), nil)
	}
	if got := st.keptCopyNames(); got != own {
		t.Errorf("listed %q, want %q", got, own)
	}
}

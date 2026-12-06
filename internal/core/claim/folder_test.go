package claim

import (
	"context"
	"errors"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// legacy moves a branch on origin from the new name to the old one, as an
// older release would have written it: the old ref takes the tip and the new
// one goes.
func (w *world) legacy(newRef, oldRef string) string {
	w.t.Helper()
	tip := strings.TrimSpace(runGit(w.t, w.bare, "rev-parse", newRef))
	runGit(w.t, w.bare, "update-ref", oldRef, tip)
	runGit(w.t, w.bare, "update-ref", "-d", newRef, tip)
	return tip
}

// TestAReservationIsWrittenInAbcdsFolder is the write half of
// dcn-2612021307051685: a reservation is the branch abcd/reserve/<id>, and
// nothing is written under the old name.
func TestAReservationIsWrittenInAbcdsFolder(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	res, err := p.reserve("iss-5", "a.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := runGit(t, w.bare, "for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/"); !strings.Contains(got, "refs/heads/abcd/reserve/iss-5 "+res.Commit) ||
		strings.Contains(got, "abcd-reserved") {
		t.Fatalf("origin's branches = %q; want abcd/reserve/iss-5 at %s and nothing under abcd-reserved/", got, res.Commit)
	}
}

// TestAHoldUnderTheOldNameIsReadAndCarriedOn is the read half: a reservation
// an older release wrote under abcd-reserved/ is seen by every reader, so
// another person backs off it, and its holder's next act writes the new name
// on top of it, carrying its history.
func TestAHoldUnderTheOldNameIsReadAndCarriedOn(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.reserve("iss-5", "a.go"); err != nil {
		t.Fatal(err)
	}
	old := w.legacy(RefPrefix+"iss-5", LegacyRefPrefix+"iss-5")

	_, err := q.reserve("iss-5", "b.go")
	if !errors.Is(err, ErrBackOff) || !strings.Contains(err.Error(), p.keptHolderID()) {
		t.Fatalf("Q's reserve over P's hold under the old name = %v; want a back-off naming %s", err, p.keptHolderID())
	}
	snap, err := View(q.dir, w.clock())
	if err != nil || len(snap.Reservations) != 1 || snap.Reservations[0].Record != "iss-5" ||
		snap.Reservations[0].State != StateLive || snap.Reservations[0].Branch != LegacyRefPrefix+"iss-5" {
		t.Fatalf("Q's view = %+v, %v; want P's live hold read from %siss-5", snap.Reservations, err, LegacyRefPrefix)
	}

	w.set(t0.Add(time.Hour))
	res, err := p.reserve("iss-5", "a.go")
	if err != nil || res.Act != ActRenewed {
		t.Fatalf("P's renewal = %+v, %v; want it renewed", res, err)
	}
	if tip := w.remoteTip("iss-5"); tip != res.Commit || w.parentOf(tip) != old {
		t.Fatalf("origin's abcd/reserve/iss-5 = %q (parent %q); want the renewal %s on the old tip %s", tip, w.parentOf(tip), res.Commit, old)
	}
	if got := strings.TrimSpace(runGit(t, w.bare, "rev-parse", LegacyRefPrefix+"iss-5")); got != old {
		t.Fatalf("the old name moved to %s; nothing writes it", got)
	}
}

// TestASubjectUnderBothNamesIsShownOnce: a subject held under the old name
// and the new is one reservation, the branch carrying the other's history (or
// written later) shown and the other kept apart for the sweep, never counted.
func TestASubjectUnderBothNamesIsShownOnce(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.reserve("iss-5", "a.go"); err != nil {
		t.Fatal(err)
	}
	old := w.legacy(RefPrefix+"iss-5", LegacyRefPrefix+"iss-5")
	w.set(t0.Add(time.Hour))
	renewed, err := p.reserve("iss-5", "a.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(q.dir, q.opts()); err != nil {
		t.Fatal(err)
	}
	snap, err := View(q.dir, w.clock())
	if err != nil || len(snap.Reservations) != 1 || snap.Reservations[0].Commit != renewed.Commit ||
		snap.Reservations[0].Branch != RefPrefix+"iss-5" {
		t.Fatalf("Q's view = %+v, %v; want one reservation, the renewal on the new name", snap.Reservations, err)
	}
	if len(snap.Shadowed) != 1 || snap.Shadowed[0].Commit != old || snap.Shadowed[0].Branch != LegacyRefPrefix+"iss-5" {
		t.Fatalf("Q's shadowed = %+v; want the old name's tip %s kept apart", snap.Shadowed, old)
	}
	if n := snap.LiveByHolder()[p.keptHolderID()]; n != 1 {
		t.Fatalf("P's live holds = %d; want 1", n)
	}

	// An older release that writes the old name after the new one was made
	// writes a line the new one does not carry: its later act is shown.
	w.set(t0.Add(90 * time.Minute))
	later := w.pushHostileAt(LegacyRefPrefix+"iss-5", old, "abcd reservation: iss-5\n", t0.Add(90*time.Minute))
	if _, err := Fetch(q.dir, q.opts()); err != nil {
		t.Fatal(err)
	}
	snap, err = View(q.dir, w.clock())
	if err != nil || len(snap.Reservations) != 1 || snap.Reservations[0].Commit != later || len(snap.Shadowed) != 1 || snap.Shadowed[0].Commit != renewed.Commit {
		t.Fatalf("Q's view after the old name moved = %+v / %+v, %v; want the later act %s shown and the renewal kept apart", snap.Reservations, snap.Shadowed, err, later)
	}
}

// pushHostileAt writes a commit with msg on the empty tree, on parent ("" for
// none), dated at, straight to ref on origin, as an older release or another
// writer would.
func (w *world) pushHostileAt(ref, parent, msg string, at time.Time) string {
	w.t.Helper()
	tree := runGit(w.t, w.bare, "hash-object", "-w", "-t", "tree", "/dev/null")
	date := "@" + strconv.FormatInt(at.Unix(), 10) + " +0000"
	args := []string{"-C", w.bare, "-c", "user.name=Mal", "-c", "user.email=mal@example.invalid", "-c", "commit.gpgsign=false", "commit-tree", tree}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	cmd := exec.Command("git", append(args, "-m", strings.TrimSpace(msg))...)
	cmd.Env = append(gittest.Env(w.t), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	out, err := cmd.Output()
	if err != nil {
		w.t.Fatal(err)
	}
	sha := strings.TrimSpace(string(out))
	runGit(w.t, w.bare, "update-ref", ref, sha)
	return sha
}

// TestAStatusBranchUnderTheOldNameIsReadOnceAndCarriedOn: announcements an
// older release made on abcd-status/<id> are read, the sender's next
// announcement is written on abcd/status/<id> on top of them, and an
// announcement held under both names is shown once.
func TestAStatusBranchUnderTheOldNameIsReadOnceAndCarriedOn(t *testing.T) {
	w := newWorld(t)
	w.publish(".abcd/work/issues/open/iss-5-a.md")
	w.publish(".abcd/work/issues/open/iss-6-b.md")
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	first, err := p.announce("merging", "iss-5")
	if err != nil {
		t.Fatal(err)
	}
	if first.Branch != "abcd/status/"+p.holderID() {
		t.Fatalf("the announcement's branch = %q; want abcd/status/%s", first.Branch, p.holderID())
	}
	old := w.legacy(StatusRefPrefix+p.holderID(), LegacyStatusRefPrefix+p.holderID())

	q.status(nil)
	if v := q.read(); len(v.Announcements) != 1 || v.Announcements[0].Commit != first.Commit {
		t.Fatalf("Q's status = %+v; want P's announcement read from the old name", v.Announcements)
	}
	second, err := p.announce("merging", "iss-6")
	if err != nil {
		t.Fatal(err)
	}
	if tip := w.statusTip(p.holderID()); tip != second.Commit || w.parentOf(tip) != old {
		t.Fatalf("origin's abcd/status/%s = %q; want the new announcement %s on the old tip %s", p.holderID(), tip, second.Commit, old)
	}
	q.status(nil)
	v := q.read()
	if len(v.Announcements) != 2 {
		t.Fatalf("Q's status = %+v; want each announcement once, though the first is under both names", v.Announcements)
	}
	for _, a := range v.Announcements {
		if a.Branch != p.holderID() {
			t.Fatalf("announcement branch = %q; want %s", a.Branch, p.holderID())
		}
	}
}

// TestFolderClashNamesTheFolderAlone: abcd refuses a branch named abcd,
// abcd/reserve or abcd/status, in any case, and nothing else.
func TestFolderClashNamesTheFolderAlone(t *testing.T) {
	for name, want := range map[string]bool{
		"abcd": true, "ABCD": true, "refs/heads/abcd": true, "Abcd": true,
		"abcd/reserve": true, "ABCD/Status": true, "refs/heads/abcd/status": true,
		"abcd/reserve/iss-5": false, "abcd/spotcheck": false, "abcd-x": false, "feat/abcd": false, "": false,
	} {
		if got := FolderClash(name); got != want {
			t.Errorf("FolderClash(%q) = %v; want %v", name, got, want)
		}
	}
}

// TestATipDatedAheadUnderTheOldNameIsNotShownOverTheHold
// (dcn-2612041849378860 as amended): a tip under the old name dated more
// than the lease skew ahead of the reader's clock is never read as later than
// the new name's, so a parentless tombstone dated ten years ahead, pushed
// beside P's live hold, leaves P's renewal the reservation every reader is
// shown.
func TestATipDatedAheadUnderTheOldNameIsNotShownOverTheHold(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.reserve("iss-5", "a.go"); err != nil {
		t.Fatal(err)
	}
	ahead := w.pushHostileAt(LegacyRefPrefix+"iss-5", "", "abcd reservation released: iss-5\n", t0.AddDate(10, 0, 0))
	w.set(t0.Add(time.Hour))
	renewed, err := p.reserve("iss-5", "a.go")
	if err != nil || renewed.Act != ActRenewed {
		t.Fatalf("P's renewal = %+v, %v; want it renewed", renewed, err)
	}
	if _, err := Fetch(q.dir, q.opts()); err != nil {
		t.Fatal(err)
	}
	snap, err := View(q.dir, w.clock())
	if err != nil || len(snap.Reservations) != 1 || snap.Reservations[0].Commit != renewed.Commit ||
		snap.Reservations[0].Branch != RefPrefix+"iss-5" || snap.Reservations[0].State != StateLive {
		t.Fatalf("Q's view = %+v, %v; want P's live renewal %s on the new name", snap.Reservations, err, renewed.Commit)
	}
	if len(snap.Shadowed) != 1 || snap.Shadowed[0].Commit != ahead {
		t.Fatalf("Q's shadowed = %+v; want the tip dated ahead, %s, kept apart", snap.Shadowed, ahead)
	}
	if _, err := q.reserve("iss-5", "b.go"); !errors.Is(err, ErrBackOff) {
		t.Fatalf("Q's reserve = %v; want a back-off from P's hold", err)
	}
}

// TestPickTrackedReadsNoDateAheadOfTheClockAsLater: where one tip alone is
// dated more than the lease skew ahead of now and neither carries the other,
// the other is picked, and where both are, the new name's; a date near the top
// of int64 is ahead too; within the skew the later date still wins.
func TestPickTrackedReadsNoDateAheadOfTheClockAsLater(t *testing.T) {
	now := t0
	never := func(a, b string) bool { return false }
	at := func(d time.Duration) int64 { return now.Add(d).Unix() }
	for name, c := range map[string]struct {
		cur, old int64
		wantOld  bool
	}{
		"old dated far ahead":        {at(-time.Hour), at(10 * 365 * 24 * time.Hour), false},
		"old at the top of int64":    {at(-time.Hour), math.MaxInt64, false},
		"old past what a time holds": {at(-time.Hour), 9223371974719179008, false},
		"cur dated far ahead":        {at(10 * 365 * 24 * time.Hour), at(-time.Hour), true},
		"cur at the top of int64":    {math.MaxInt64, at(-time.Hour), true},
		"both dated far ahead":       {at(20 * 365 * 24 * time.Hour), at(10 * 365 * 24 * time.Hour), false},
		"old later within the skew":  {at(-time.Hour), at(4 * time.Minute), true},
		"old later in the past":      {at(-time.Hour), at(-time.Minute), true},
		"cur later":                  {at(-time.Minute), at(-time.Hour), false},
	} {
		cur, old := trackedTip{ref: "cur", sha: "c", date: c.cur}, trackedTip{ref: "old", sha: "o", date: c.old}
		if win, _ := pickTracked(cur, old, now, never); (win.ref == "old") != c.wantOld {
			t.Errorf("%s: picked %s", name, win.ref)
		}
	}
}

// TestATipDatedAheadUnderTheNewNameIsNotShownOverAnOldHold
// (dcn-2612050151545962 as amended): where a hold stands under the old name
// alone, as an older release wrote it, a parentless tip under the new name
// dated ten years ahead is not shown over it.
func TestATipDatedAheadUnderTheNewNameIsNotShownOverAnOldHold(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.reserve("iss-5", "a.go"); err != nil {
		t.Fatal(err)
	}
	old := w.legacy(RefPrefix+"iss-5", LegacyRefPrefix+"iss-5")
	ahead := w.pushHostileAt(RefPrefix+"iss-5", "", "abcd reservation released: iss-5\n", t0.AddDate(10, 0, 0))
	if _, err := Fetch(q.dir, q.opts()); err != nil {
		t.Fatal(err)
	}
	snap, err := View(q.dir, w.clock())
	if err != nil || len(snap.Reservations) != 1 || snap.Reservations[0].Commit != old ||
		snap.Reservations[0].Branch != LegacyRefPrefix+"iss-5" || snap.Reservations[0].State != StateLive {
		t.Fatalf("Q's view = %+v, %v; want P's live hold %s on the old name", snap.Reservations, err, old)
	}
	if len(snap.Shadowed) != 1 || snap.Shadowed[0].Commit != ahead {
		t.Fatalf("Q's shadowed = %+v; want the tip dated ahead, %s, kept apart", snap.Shadowed, ahead)
	}
}

// TestACommitOnTheOldStatusNameAloneIsJudgedByThatNamesRecord: where a status
// branch is held under both names and a commit lies on the old name's line
// alone, the old name's record of pushes judges it, whatever the new name's
// names: one another account pushed reads as doubtful, naming that account.
func TestACommitOnTheOldStatusNameAloneIsJudgedByThatNamesRecord(t *testing.T) {
	w := newWorld(t)
	pat := w.clone("9+pat@users.noreply.github.com", "")
	x := w.legacyAnnounce("octo", "merging", "#1")
	f := w.legacyAnnounce("octo", "merging", "#2", x)
	runGit(t, w.bare, "update-ref", LegacyStatusRefPrefix+"octo", f)
	runGit(t, w.bare, "update-ref", StatusRefPrefix+"octo", x)
	var asked []string
	pat.status(func(_ context.Context, _, branch string) ([]Push, error) {
		asked = append(asked, branch)
		switch branch {
		case "octo":
			return []Push{{Before: zeroCommit, After: x, Pusher: "octo"}}, nil
		case LegacyStatusRefPrefix + "octo":
			return []Push{{Before: x, After: f, Pusher: "mal"}}, nil
		}
		return nil, nil
	})
	var got string
	for _, a := range pat.read().Announcements {
		if a.Commit == f {
			got = strings.TrimSpace(a.Check + " " + a.Pusher)
		}
	}
	if got != SenderDoubtful+" mal" {
		t.Fatalf("the commit on the old name's line alone reads %q (asked %q); want %q", got, asked, SenderDoubtful+" mal")
	}
}

// TestBelowRecordNamesABranchBelowARecordOrTheStore: a branch below a
// record's branch or below the spot-check's store, under either name, and
// nothing else.
func TestBelowRecordNamesABranchBelowARecordOrTheStore(t *testing.T) {
	for name, want := range map[string]bool{
		"abcd/reserve/iss-5/x": true, "abcd/reserve/rel-v1.0.0/x": true, "abcd/status/octo/x": true,
		"abcd-reserved/iss-5/x": true, "abcd-status/octo/x": true,
		"abcd/spotcheck/x": true, "refs/heads/abcd/spotcheck/x/y": true, "abcd-spotcheck/x": true,
		"abcd/reserve/iss-5": false, "abcd/status/octo": false, "abcd/spotcheck": false, "abcd-spotcheck": false,
		"abcd/spotcheckx/y": false, "feat/abcd/spotcheck/x": false,
	} {
		if got := BelowRecord(name); got != want {
			t.Errorf("BelowRecord(%q) = %v; want %v", name, got, want)
		}
	}
}

// TestPushedRefsPicksByTheReadersClock: the branch whose record of pushes is
// read first is picked between the two names by the clock the reader passes,
// not the wall clock: a tip under the old name dated an hour ahead of that
// clock is not picked over the hold, though the wall clock has passed it.
func TestPushedRefsPicksByTheReadersClock(t *testing.T) {
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	q := w.clone("99+quinn@users.noreply.github.com", "")
	if _, err := p.reserve("iss-5", "a.go"); err != nil {
		t.Fatal(err)
	}
	w.pushHostileAt(LegacyRefPrefix+"iss-5", "", "abcd reservation released: iss-5\n", t0.Add(time.Hour))
	if _, err := Fetch(q.dir, q.opts()); err != nil {
		t.Fatal(err)
	}
	if got := pushedRefs(q.dir, "iss-5", w.clock()); len(got) != 2 || got[0] != RefPrefix+"iss-5" {
		t.Fatalf("pushedRefs = %q; want the hold, %s, read first", got, RefPrefix+"iss-5")
	}
}

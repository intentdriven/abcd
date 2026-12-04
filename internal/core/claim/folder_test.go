package claim

import (
	"errors"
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

// pushHostileAt writes a commit with msg on the empty tree, on parent, dated
// at, straight to ref on origin, as an older release or a hostile writer
// would.
func (w *world) pushHostileAt(ref, parent, msg string, at time.Time) string {
	w.t.Helper()
	tree := runGit(w.t, w.bare, "hash-object", "-w", "-t", "tree", "/dev/null")
	date := "@" + strconv.FormatInt(at.Unix(), 10) + " +0000"
	cmd := exec.Command("git", "-C", w.bare, "-c", "user.name=Mal", "-c", "user.email=mal@example.invalid", "-c", "commit.gpgsign=false",
		"commit-tree", tree, "-p", parent, "-m", strings.TrimSpace(msg))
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

// TestFolderClashNamesTheFolderAlone: abcd refuses a branch named abcd, in any
// case, and nothing else.
func TestFolderClashNamesTheFolderAlone(t *testing.T) {
	for name, want := range map[string]bool{
		"abcd": true, "ABCD": true, "refs/heads/abcd": true, "Abcd": true,
		"abcd/reserve/iss-5": false, "abcd-x": false, "feat/abcd": false, "": false,
	} {
		if got := FolderClash(name); got != want {
			t.Errorf("FolderClash(%q) = %v; want %v", name, got, want)
		}
	}
}

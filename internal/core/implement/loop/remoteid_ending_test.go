package loop

// remoteid_ending_test.go holds ruling 3 of fix round 4 of
// iss-2611131308266006: what a drive leaves when a held change ends it is
// said.

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
)

// TestADriveEndedByAHeldChangeSaysWhatItLeftAndHowToReleaseIt: a
// core.sshCommand in the person's global settings changed during a lane
// keeps the drive waiting until its bound, which ends it (half an hour here,
// inside the lane's lease, since no renewal is pushed while it waits). Its
// release of what it holds is a push, so
// none is tried: the person is told nothing was released and why, each
// reservation left by its record id, when its lease lapses, and that once the
// setting is put back they release it with `abcd reserve <id> --release` or
// start the drive again. Watched failing with the let-go's comparison
// before the drain lock taken out: the release was tried, its fetch of the
// reservations was not run, and the person was not told what was left.
func TestADriveEndedByAHeldChangeSaysWhatItLeftAndHowToReleaseIt(t *testing.T) {
	w := newTerminalWorld(t)
	stagedGit(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	writeMode(t, global, "[core]\n\tsshCommand = ssh\n", 0o644)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	landed, before := w.changedDuringTheLane(t, func() {
		writeMode(t, global, "[core]\n\tsshCommand = /bin/true\n", 0o644)
	})
	res, err := RunTerminal(context.Background(), w.repo.Root(), w.bounded(t, 30*time.Minute))
	w.heldStop(t, res, err, *landed, *before, "core.sshcommand")
	said := w.said()
	if !strings.Contains(said, "nothing this drive holds was released: releasing is a push, and the drive runs none while what the drive holds changed since it started (core.sshcommand") {
		t.Fatalf("the person is told nothing was released, and why:\n%s", said)
	}
	// The clause is read from where the run stands (runRenewers).
	st, err := ReadState(w.repo.Root(), res.Run)
	if err != nil {
		t.Fatal(err)
	}
	left := regexp.MustCompile("(?m)^(\\S+): its reservation was not released and lapses at (\\S+) " + regexp.QuoteMeta(runRenewers(st)) + "; once what the drive holds is as it should be, release it with `abcd reserve (\\S+) --release`, or start the drive again, which takes the run up$").FindStringSubmatch(said)
	if left == nil || left[1] != res.Issue || left[3] != res.Issue {
		t.Fatalf("the reservation left is named with when it lapses and how to release it (issue %q):\n%s", res.Issue, said)
	}
	if at, err := time.Parse(time.RFC3339, left[2]); err != nil || !at.After(time.Now()) {
		t.Fatalf("the lease's end is a time to come: %q %v", left[2], err)
	}
	if strings.Contains(said, "git push was not run") {
		t.Fatalf("no release push is tried under the change:\n%s", said)
	}
}

// TestALeftReservationNamesTheRenewersOfWhatHoldsIt pins heldLapse: a lane's
// run still in progress is renewed by a step or `abcd drain` run in this copy
// as well as by a load-gate waiter, while a judgement's hold is renewed by the
// waiter alone, so only the run's line names the commands. `abcd implement
// status` renews too (itd-2611141610197753 step 3), but passes over a lane
// parked at its pull request (renewsWhereItWaits), so the clause is read from
// where the run stands (runRenewers): a lane short of its pull request names
// the call with that limit, and a lane parked there does not name it. A
// reservation that is not this copy's live one takes no clause.
func TestALeftReservationNamesTheRenewersOfWhatHoldsIt(t *testing.T) {
	at := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	live := claim.Reservation{Copy: claim.CopyThis, State: claim.StateLive, EffectiveExpiry: at}
	short := State{Key: "iss-2611160900000001", ReservedAt: &at, Lanes: []Lane{{ID: "lane-1", Stage: StageImplement}}}
	parked := short
	parked.Lanes = []Lane{{ID: "lane-1", Stage: StageLand, PR: 7,
		Landing: &Landing{Merge: "queue", Pushed: strings.Repeat("a", 40)}}}
	run := heldLapse(live, true, runRenewers(short))
	atPR := heldLapse(live, true, runRenewers(parked))
	hold := heldLapse(live, true, "")
	for _, line := range []string{run, atPR} {
		for _, want := range []string{"2026-11-16T09:00:00Z", "a step", "`abcd drain`", "a load-gate waiter in this copy"} {
			if !strings.Contains(line, want) {
				t.Errorf("a run's lapse does not name %q: %q", want, line)
			}
		}
	}
	if !strings.Contains(run, "an `abcd implement status` call in this copy for a lane short of its pull request") {
		t.Errorf("a run's lapse does not name `abcd implement status` with its limit, which renews no lane parked at its pull request: %q", run)
	}
	if strings.Contains(atPR, "implement status") || !strings.Contains(atPR, UnlessRunRenewed) {
		t.Errorf("the lapse of a lane parked at its pull request names `abcd implement status`, which passes over it: %q", atPR)
	}
	if !strings.Contains(hold, unlessWaiterRenews) || strings.Contains(hold, "implement status") || strings.Contains(hold, "a step") {
		t.Errorf("a judgement hold's lapse names the waiter alone: %q", hold)
	}
	other := claim.Reservation{Copy: claim.CopyAnother, State: claim.StateLive, EffectiveExpiry: at}
	if got := heldLapse(other, true, UnlessRunRenewed); got != "lapses with its lease" {
		t.Errorf("another copy's reservation takes no clause: %q", got)
	}
	if got := heldLapse(live, false, UnlessRunRenewed); got != "lapses with its lease" {
		t.Errorf("an unread view takes no clause: %q", got)
	}
}

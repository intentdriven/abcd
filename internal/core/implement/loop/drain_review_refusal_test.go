//go:build unix

package loop

import (
	"context"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// A review set a lane's start refuses (iss-2612092119094959): the class map and the
// review set are read again as each run of a drive starts, so a run whose reviewer the
// drive's runners cannot launch is refused at its start. That refusal is the
// machine's or the repository's, never the issue's, so it stops the drain's move
// rather than passing the issue over and reserving and judging the next.

// TestAReviewRefusalAtALanesStartStopsTheMove: a no opens the lane and its start is
// refused at the review stage; the move refuses with that reason, the judgement's
// reservation released, and no other issue is reserved or judged.
func TestAReviewRefusalAtALanesStartStopsTheMove(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	first, taken := askFirstOnce(t, repo, bare, DrainOptions{})
	was := startLane
	t.Cleanup(func() { startLane = was })
	const why = "the review set's research reviewer for ruthless-reviewer cannot be launched on this machine"
	startLane = func(string, string, Options) (StartResult, error) {
		return StartResult{}, refuse(StageReview, "", "", why, "set models.classes; nothing was written")
	}
	path := writeAnswer(t, repo, first.Judging, judgementAnswer(first.Judging, JudgementNo, "", "the remedy changes neither"))
	res, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path})
	ref, ok := AsRefusal(err)
	if !ok || ref.Stage != StageReview || !strings.Contains(err.Error(), why) {
		t.Fatalf("the move goes on past a review set the start refused: %v; passed %+v, judging %+v, stopped %q", err, res.Passed, res.Judging, res.Stopped)
	}
	if strings.Contains(err.Error(), "nothing was written") || !strings.Contains(err.Error(), "released the reservation on "+secondIssue) {
		t.Fatalf("the refusal does not say what became of the move's reservation, or says nothing was written: %v", err)
	}
	releasedOver(t, bare, secondIssue, taken)
	if got := refOf(t, bare, eligibleIssue); got != "" {
		t.Fatalf("the move reserved %s after the refusal: %s", eligibleIssue, got)
	}
}

// TestADriveEndsOnAReviewerItCannotLaunch: a drive on walled runners and a profile,
// whose class map names a reviewer model those runners cannot launch, ends on the
// review stage's refusal at the first lane's start, naming the model; of the three
// eligible issues only the first was reserved (and that reservation released), so
// the others were neither reserved nor judged.
func TestADriveEndsOnAReviewerItCannotLaunch(t *testing.T) {
	const unlaunchable = "othervendor/model-1"
	w := newTerminalWorld(t, "shape", "shape", "shape")
	machineConfig(t, `{"models":{"classes":{"research":"`+unlaunchable+`"}},"runner":{"claude":{}}}`)
	roots, _ := layered.RootsFor(w.repo.Root())
	walled := walledFor(t, roots)
	// The lane's start runs as a drive's does: on its profile and walled runners,
	// reading the class map again (drain_drive.go). The judge launches on the world's.
	was := startLane
	t.Cleanup(func() { startLane = was })
	startLane = func(root, key string, o Options) (StartResult, error) {
		o.Profile, o.Runners, o.ClassMapRead = "drive", walled, walled.AddClassRoutes
		return was(root, key, o)
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), w.options(t))
	ref, ok := AsRefusal(err)
	if res.Ended != TerminalRefused || !ok || ref.Stage != StageReview || !strings.Contains(err.Error(), unlaunchable) ||
		!strings.Contains(err.Error(), "cannot be launched") {
		t.Fatalf("the drive does not end on the reviewer it cannot launch: %v, %+v\n%s", err, res, w.said())
	}
	if strings.Contains(err.Error(), "nothing was written") || strings.Contains(err.Error(), "the reservation it took for the judgement released") {
		t.Fatalf("the remedy says what the drain's release has not yet done, or that nothing was written: %v", err)
	}
	var reserved []string
	for _, id := range []string{secondIssue, eligibleIssue, thirdIssue} {
		if refOf(t, w.bare, id) != "" {
			reserved = append(reserved, id)
		}
	}
	if len(reserved) != 1 {
		t.Fatalf("the drive reserved %v; want the first issue alone, before its start was refused\n%s", reserved, w.said())
	}
}

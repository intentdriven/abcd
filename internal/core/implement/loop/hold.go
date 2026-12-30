package loop

// hold.go is what a run does with its other lanes once one is handed back
// (ruling DR6c, 2026-09-29: "FINISH, BUT HOLD THEM: when one piece is handed
// back, pieces in flight finish but nothing merges until the person re-plans;
// the person then decides whether the held pieces land as they are"). A
// sibling whose round passes after the hand-back does not land: it takes the
// stage `held` before the first landing step that reaches past the machine or
// merges — before the push when it has not pushed, before arming when it has
// opened its pull request, and withdrawn (auto-merge off, out of the queue, read
// back) when it was already armed. The person's word on each held lane is given
// through `implement step --release <lane>` (it lands as it is) or `--discard
// <lane>` (it does not land), once no lane of the run has anything left to do.

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// judgedHead is the head the lane's last round judged, or its head.
func judgedHead(lane Lane) string {
	if n := len(lane.Validation); n > 0 {
		return lane.Validation[n-1].HeadSHA
	}
	return lane.HeadSHA
}

// handedBackCause is the id of the run's handed-back lane.
func handedBackCause(st State) string {
	for _, l := range st.Lanes {
		if l.Stage == StageHandedBack {
			return l.ID
		}
	}
	return ""
}

// holdLane holds a lane at its landing after a sibling's hand-back. An armed
// lane is disarmed through the forge client first; one whose pushed head the
// default branch's tip origin reports already holds (onOriginsTip), or whose
// pull request the forge reports merged, had landed before the hand-back, and
// its landing runs on to record it. The local tracking ref is never read for
// the answer: it is not fetched for the hold, may lag the merge, and anything
// that can write the repository can move it.
func holdLane(c Context, lane *Lane) (Outcome, error) {
	before := HoldBeforePush
	if ld := lane.Landing; ld != nil && ld.Pushed != "" {
		before = HoldBeforeArm
		if ld.adopted() {
			// A pull request adopted from outside the loop (adopt.go) was never
			// the loop's to arm or hold: its landing only waits for its merge.
			return landStage(c, lane)
		}
		if ld.Merge != "" {
			if ld.Armed {
				if def, err := defaultBranch(c, *lane); err == nil && onOriginsTip(c, def, ld.Pushed) {
					return landStage(c, lane)
				}
				n := strconv.Itoa(lane.PR)
				state, err := forge(c, *lane, "pr", "view", n, "--json", "state", "--jq", ".state")
				if err != nil {
					return Outcome{}, err
				}
				if strings.TrimSpace(state) == "MERGED" {
					return landStage(c, lane)
				}
				// Nothing merges until the person decides, so the queue entry leaves
				// with the auto-merge, and the lane is held only once the forge stops
				// reporting either.
				v, unread, err := readQueue(c, *lane)
				if err != nil {
					return Outcome{}, err
				}
				if unread != "" {
					return Outcome{}, contend(string(StageHeld), "", lane.ID,
						"pull request #"+n+" is armed to merge and "+handedBackCause(c.State)+" was handed back, and its arming could not be read ("+unread+")",
						"run `abcd implement step` again")
				}
				if err := landing.WithdrawArming(gateForge(c, *lane), n, v.ID, v.AutoMergeRequest != nil, v.queued()); err != nil {
					if r := netFailure(StageHeld, lane.ID, "gh pr merge", err); r != nil {
						// A lost network is waited out on the shared probe.
						return Outcome{}, r
					}
					return Outcome{}, refuse(string(StageHeld), "", lane.ID,
						"pull request #"+n+" is armed to merge and "+handedBackCause(c.State)+" was handed back, but the forge refused to withdraw the arming: "+forgeWhy(err),
						"decide pull request #"+n+" yourself on the forge (disarm or close it), then run `abcd implement step` again")
				}
				if err := confirmWithdrawn(c, *lane, StageHeld); err != nil {
					return Outcome{}, err
				}
			}
			cp := *ld
			cp.Merge, cp.Armed = "", false
			lane.Landing = &cp
		}
	}
	cause := handedBackCause(c.State)
	lane.Hold = &Hold{Since: c.Now, Cause: cause, Head: judgedHead(*lane), Before: before}
	note := fmt.Sprintf("%s held after %s's hand-back: its passing round judged %s, and it stopped before its %s; nothing merges until the person decides (%s)",
		lane.ID, cause, shortSHA(lane.Hold.Head), before, heldWayOut(lane.ID))
	return Outcome{Goto: StageHeld, Note: note}, nil
}

// onOriginsTip reports whether the tip origin itself reports for its default
// branch def (git ls-remote --symref, asked within originAskTimeout) holds
// pushed, as stored (gitutil.IsAncestorAsStored). An ask that fails, a default
// branch other than def, or a tip this repository does not hold yet answers
// no, and the hold asks the forge for the pull request's state instead.
func onOriginsTip(c Context, def, pushed string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), originAskTimeout)
	defer cancel()
	branch, tip, err := remoteHeadTip(ctx, nil, c.RepoRoot, Remote)
	if err != nil || branch != def {
		return false
	}
	if _, err := gitutil.RunCappedAsStored(c.RepoRoot, 4096, "cat-file", "-e", tip+"^{commit}"); err != nil {
		return false
	}
	on, err := gitutil.IsAncestorAsStored(c.RepoRoot, pushed, tip)
	return err == nil && on
}

// busyLanes names the lanes of the run with work left: an agent out or a stage
// to take. A done, handed-back, held or discarded lane has none.
func busyLanes(st State) []string {
	var out []string
	for _, i := range st.laneOrder() {
		l := st.Lanes[i]
		switch l.Stage {
		case StageDone, StageHandedBack, StageHeld, StageDiscarded:
			continue
		}
		what := string(l.Stage)
		for _, a := range l.Awaits {
			what += ", awaiting the " + a.Role
		}
		out = append(out, l.ID+" ("+what+")")
	}
	return out
}

// decidable finds the held lane a --release or --discard names, refusing a
// lane that is not held and a run with any lane still at work. --discard also
// takes a lane handed back as stuck or closed, by a drain (stuck.go) or a landing, whose
// worktree and branch the hand-back left, and a lane the land fence refuses because its run let its
// reservation go with no stop's mark standing; and a lane at work or handed back
// for any other reason (unheldEnd), which the discard then judges under the lock
// (mayEndUnheld).
func decidable(repoRoot string, st State, laneID, flag string) (int, error) {
	i := -1
	for k, l := range st.Lanes {
		if l.ID == laneID {
			i = k
		}
	}
	if i < 0 {
		return -1, refuse(string(StageHeld), "", "", fmt.Sprintf("%s has no lane of the name given (%s)", st.RunID, termsafe.DescribeRefused(laneID)),
			"name a held lane `abcd implement status` lists")
	}
	if l := st.Lanes[i]; flag == "--discard" && (stuckLane(l) || driveStopped(st.RunID) || letGoAtLand(repoRoot, st, l) || unheldEnd(l)) {
		return i, nil
	}
	if l := st.Lanes[i]; l.Stage != StageHeld || l.Hold == nil {
		return -1, refuse(string(StageHeld), "", laneID, fmt.Sprintf("%s is %s, not held, so %s does not apply to it", laneID, l.Stage, flag),
			"name a held lane `abcd implement status` lists; nothing was changed")
	}
	if busy := busyLanes(st); len(busy) > 0 {
		return -1, contend(string(StageHeld), "", laneID, "lanes of "+st.RunID+" are still at work: "+strings.Join(busy, "; "),
			"run `abcd implement step` until they finish or are held, then decide over the held lanes together; nothing was changed")
	}
	return i, nil
}

// letGoAtLand reports whether l waits at land on a reservation its run let go, with no stop's
// mark standing, whose answer is the run's take-over instead. A run with members is let go
// only when no issue of it is held: the lead's and every member's reserved_at are clear.
func letGoAtLand(repoRoot string, st State, l Lane) bool {
	if l.Stage != StageLand || len(st.reservedIssues()) > 0 || st.ReservedAt != nil || !letItsReservationGo(st) {
		return false
	}
	c, err := runControl(repoRoot, st.RunID)
	return err == nil && (c.Stop == nil || c.Stop.HaltedAt == nil)
}

// Release lands a held lane as it is, on the person's word (`implement step
// --release <lane>`): its stage returns to `land` and its landing resumes at the
// step it stopped before, synced first when a sibling landed since its base.
// It changes nothing when the lane is not held or any lane is still at work.
func Release(repoRoot, runID, laneID string, o Options) (StepResult, error) {
	if err := driveStopRefusal(runID); err != nil {
		return StepResult{}, err
	}
	var res StepResult
	var afterAccept *pendingAccept
	err := saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		i, err := decidable(repoRoot, *st, laneID, "--release")
		if err != nil {
			return false, err
		}
		pa, err := acceptWith(repoRoot, root, *st, o)
		if err != nil {
			return false, err
		}
		now := o.now()
		lane := st.Lanes[i]
		h := *lane.Hold
		h.Released = true
		lane.Hold = &h
		lane.Stage = StageLand
		st.Lanes[i] = lane
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: "release",
			Note: fmt.Sprintf("the person released %s to land as it is, at %s; its landing resumes at its %s", lane.ID, shortSHA(h.Head), h.Before)})
		st.UpdatedAt = now
		accepted := pa.apply(st, now)
		res = laneResult(*st, lane, "", nil)
		res.AcceptedConfigChange = accepted
		afterAccept = pa
		return true, nil
	})
	if err == nil {
		err = afterAccept.failed()
	}
	return res, err
}

// discardNote is the run record's line for a discard: an issue run's lane
// leaves its issue open, a person's; an intent run's leaves its step unlanded.
func discardNote(st State, lane Lane, did []string) string {
	if st.Issue() != "" {
		if len(did) == 0 {
			did = []string{"nothing of its own was left to remove"}
		}
		return fmt.Sprintf("the person discarded %s (%s); %s stays open, a person's, and the run is over", lane.ID, strings.Join(did, ", "), st.Issue())
	}
	return fmt.Sprintf("the person discarded %s (%s); step %d stays unlanded in %s", lane.ID, strings.Join(did, ", "), lane.SpecStep, specOf(st))
}

// stuckLane reports whether l was handed back as stuck, or as closed, its
// pull request closed unmerged (drain_finish.go): the drain hands both back
// keeping the lane's worktree and branch for the person to discard.
func stuckLane(l Lane) bool {
	return l.Stage == StageHandedBack && l.HandBack != nil && (l.HandBack.Kind == HandBackStuck || l.HandBack.Kind == HandBackClosed)
}

// Discard does not land a held lane, on the person's word (`implement step
// --discard <lane>`): its worktree is removed from the machine store and its
// branch deleted, then its pull request is closed if it opened one, and its
// stage is `discarded`; its step stays unlanded in the spec, so a replanned
// remainder carries it. The local removals come first, so a refused one leaves
// the pull request open and the lane held, and a retry finds nothing half done:
// a worktree or branch already gone is passed over. It changes nothing when the
// lane is not held or any lane is still at work.
//
// It also ends a lane at work whose run nothing drives, and a lane handed back
// for any reason (discard_unheld.go): refused while the run is live or the
// lane's pull request is open or merged, its worktree and branch are removed
// as a held lane's are, and a pull request the forge reports closed is not
// closed again. Every discard first saves the lane's commits not on the
// default branch to a bundle in the run's directory (saveLaneBundle), and one
// that leaves no lane of the run at work or held releases the run's
// reservation (releaseOnDiscard). With o.AcceptConfig, a changed git
// configuration is accepted in the discard's own write (acceptWith).
//
// While the network is down a lane with a pull request to close waits on the
// shared probe, changing nothing, and a close the network refuses is recorded
// as the run's outage (outage.go).
func Discard(repoRoot, runID, laneID string, o Options) (StepResult, error) {
	res, err := discardHeld(repoRoot, runID, laneID, o)
	if err == nil && driveStopped(runID) {
		if st, rerr := ReadState(repoRoot, runID); rerr == nil {
			liftDriveStop(st)
		}
	}
	return res, err
}

// discardHeld is Discard's move on the lane.
func discardHeld(repoRoot, runID, laneID string, o Options) (StepResult, error) {
	if !o.AcceptConfig {
		if err := configTripwire(repoRoot, runID, laneID); err != nil {
			return StepResult{}, err
		}
	}
	g, err := outageFor(repoRoot, runID, o)
	if err != nil {
		return StepResult{}, err
	}
	var res StepResult
	var afterAccept *pendingAccept
	released := ""
	// What went with the worktree, named in the record, or in the failure of
	// a step after the removal; done is that the move was made and only its
	// save is left.
	went, done := "", false
	err = saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		i, err := decidable(repoRoot, *st, laneID, "--discard")
		if err != nil {
			return false, err
		}
		pa, err := acceptWith(repoRoot, root, *st, o)
		if err != nil {
			return false, err
		}
		now := o.now()
		lane := st.Lanes[i]
		c := Context{RepoRoot: repoRoot, RunDir: runRel(st.RunID), State: *st, Now: now}
		closed := false
		if unheldOnly(repoRoot, *st, lane) {
			if closed, err = mayEndUnheld(c, root, lane, g, o); err != nil {
				return false, err
			}
		}
		if lane.PR > 0 && !closed && !lane.Landing.adopted() && g.down(implement.ServiceNetwork) {
			return false, g.networkWait(string(StageHeld), lane.ID, fmt.Sprintf("the discard of %s (closing pull request #%d)", lane.ID, lane.PR))
		}
		// The branch comes from the run's state file, which an archive of the
		// checkout can carry hand-written, so a branch outside the loop's
		// prefix is refused before anything is removed, as discardLane refuses
		// it: a state naming `main` would otherwise delete the default branch
		// (iss-2610090821552801).
		if lane.Branch != "" && !strings.HasPrefix(lane.Branch, BranchPrefix) {
			return false, refuse(string(StageHeld), "", lane.ID, "the lane's branch is not one the loop made, so its work is not the loop's to discard",
				"restore the run's state file")
		}
		if lane.Branch != "" {
			if err := branchCheckedOutElsewhere(c, lane, string(StageHeld), "run `abcd implement step --discard "+lane.ID+"` again"); err != nil {
				return false, err
			}
		}
		did := []string{}
		// The lane's own commits are saved before anything is removed, so a
		// discard never deletes work that exists nowhere else.
		clearLeftBundle(root, repoRoot, st.RunID, lane)
		bundle, n, tip, err := saveBundle(root, repoRoot, st.RunID, lane)
		if err != nil {
			return false, refuse(string(StageHeld), "", lane.ID, "the lane's commits could not be saved before its branch is deleted: "+fsutil.RedactHome(err.Error()),
				"settle what git reports, then run `abcd implement step --discard "+lane.ID+"` again; nothing was removed")
		}
		if bundle != "" {
			did = append(did, bundleNote(bundle, n, lane.Branch))
		}
		if lane.Worktree != "" {
			// Looked at again: the check before this move passed over a
			// worktree that was not there, and one may stand there now.
			if !o.AcceptConfig {
				if err := configTripwireIn(repoRoot, root, st.RunID, lane.ID); err != nil {
					unsaveBundle(c, root, lane, bundle, tip)
					return false, err
				}
			}
			shown, err := removeLaneWorktree(c, lane, "run `abcd implement step --discard "+lane.ID+"` again")
			if err != nil {
				unsaveBundle(c, root, lane, bundle, tip)
				return false, err
			}
			removed := "removed its worktree"
			if went = shown.listed(); went != "" {
				removed += " (" + went + ")"
			}
			did = append(did, removed)
		}
		// The branch is deleted only at the tip its commits were saved from, so
		// one that moved since is refused rather than deleted.
		if tip != "" {
			if _, err := gitutil.Run(repoRoot, "update-ref", "-d", "refs/heads/"+lane.Branch, tip); err != nil {
				return false, errAfterRemoval(refuse(string(StageHeld), "", lane.ID, "git could not delete "+lane.Branch+" at "+shortSHA(tip)+", the tip its commits were saved from: "+fsutil.RedactHome(err.Error()),
					"settle what git reports, then run `abcd implement step --discard "+lane.ID+"` again"), went)
			}
			did = append(did, "deleted its branch "+lane.Branch+" at "+shortSHA(tip))
		}
		// A lane handed back as closed has a pull request already closed.
		pr := lane.PR
		if driveStopped(st.RunID) {
			// The stop says the state cannot be trusted: the forge says which pull
			// request the lane's branch has.
			pr = 0
			if lane.Branch != "" {
				found, err := findPR(c, lane)
				if err != nil {
					if r, ok := AsRefusal(err); ok {
						g.take(r)
					}
					return false, errAfterRemoval(err, went)
				}
				if found != nil {
					pr = found.Number
				}
			}
		}
		adopted := lane.Landing.adopted()
		handedBackClosed := lane.HandBack != nil && lane.HandBack.Kind == HandBackClosed
		if pr > 0 && adopted && !closed && !handedBackClosed {
			// A pull request adopted from outside the loop (adopt.go) is the
			// person's: the discard ends the lane and leaves it open.
			did = append(did, "left pull request #"+strconv.Itoa(pr)+", adopted from outside the loop, to the person")
		}
		if pr > 0 && !closed && !adopted && !handedBackClosed {
			n := strconv.Itoa(pr)
			if _, err := forge(c, lane, "pr", "close", n); err != nil {
				if r, ok := AsRefusal(err); ok {
					g.take(r)
				}
				return false, errAfterRemoval(err, went)
			}
			did = append(did, "closed pull request #"+n)
		}
		accepted := pa.apply(st, now)
		lane.Stage = StageDiscarded
		st.Lanes[i] = lane
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: "discard",
			Note: discardNote(*st, lane, did)})
		st.UpdatedAt = now
		releaseOnDiscard(repoRoot, st, lane.ID, now, &released)
		res = laneResult(*st, lane, "", nil)
		res.AcceptedConfigChange, res.Bundle = accepted, bundle
		afterAccept = pa
		done = true
		return true, nil
	})
	res.Released = released
	if err != nil && done {
		err = errAfterRemoval(err, went)
	}
	if err == nil {
		err = afterAccept.failed()
	}
	g.record()
	if note := g.recordNote(); note != "" {
		if r, ok := AsRefusal(err); ok {
			r.Remedy += "; " + note
		}
	}
	return res, err
}

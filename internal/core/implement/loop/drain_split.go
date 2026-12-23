package loop

// drain_split.go is the drain splitting a bundle that failed as a whole
// (itd-2611201450052326, spc-2611201455051897 step 5; decisions 7, 13 and
// 15). A lane of a run with members handed back as a whole, its fix rounds
// spent, stuck, past a late writer, or dropped by the drive, is not routed:
// the step that handed it back released every issue it still held plainly,
// with no tombstone (releaseOnHandBack), and the drain marks the lane split,
// marks the run split so no verb finds it as any issue's run again (covers),
// releases plainly what the step could not (releaseHandedBack), and routes
// only the issues handed back alone (routeAlone): a member a receipt handed
// back, and the issue a dropped take-up stopped at, routed as a dropped lane
// of one issue is. Every judgement is kept, by remedy digest, so none is
// asked again, and each issue the lane still held is taken up again in drain
// order as a lane of one issue that this drain never bundles again
// (splitIssue). A plain release frees each issue to every copy at once, so an
// issue a peer reserves before the take-up is passed over as held, and
// nothing is routed for it.
//
// A lane whose receipt handed every issue back is a person's word on each
// and is routed, not split; so is a pull request closed unmerged.

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

// splits reports whether the drain splits run's lane, handed back as a whole
// with hb: a run with members that still carries an issue, handed back other
// than by a pull request closed unmerged.
func splits(run State, hb HandBack) bool {
	return run.hasMembers() && hb.Kind != HandBackClosed && len(run.Issues()) > 0
}

// splitIssue reports whether id was an issue of a bundle this drain split: it
// is taken up again on its own, and never bundled again while the drain runs,
// neither as a lead nor as a member.
func (st DrainState) splitIssue(id string) bool {
	return slices.ContainsFunc(st.Lanes, func(l DrainLane) bool { return l.Split && laneCarries(l, id) })
}

// splitLane splits l, the lane of run, handed back as a whole with hb: it
// marks the run split through save, releases plainly what the run still
// holds (releaseHandedBack), and routes each issue handed back alone not yet
// routed (routeAlone). It returns those routes and the move's line on the
// split, which names a pull request the bundle left open. A run another
// version wrote, which save may not write whole, is refused as save refuses it
// (leftAtVersion), nothing released or routed.
func splitLane(repoRoot string, hr handBackRouter, st DrainState, l DrainLane, run State, hb HandBack, origin *DrainOrigin, blobs *originBlobs, now time.Time, save saveFrame) ([]DrainRoute, string, error) {
	split, err := markSplit(repoRoot, run.RunID, now, save)
	if err != nil {
		return nil, "", err
	}
	again := split.Issues()
	note := fmt.Sprintf("the bundle on %s, run %s, failed as a whole and is split: %s %s released plainly, each judgement kept, and the drain takes each up again on its own, never bundled again",
		l.Issue, run.RunID, andList(again), plural(len(again), "is", "are"))
	if rel := releaseHandedBack(repoRoot, split, hb, now); rel != "" {
		note += "; " + rel
	}
	if open := run.leftOpen(); open != "" {
		note += "; " + open
	}
	routes, err := routeAlone(repoRoot, hr, st, l, split, origin, blobs, now)
	return routes, note, err
}

// markSplit marks every member of the run split, so the run covers no issue
// (State.covers), and logs the split in its record; a run already split is
// left as it stands. It returns the run as written.
func markSplit(repoRoot, runID string, now time.Time, save saveFrame) (State, error) {
	var out State
	err := save(repoRoot, runID, func(_ *os.Root, st *State) (bool, error) {
		if st.split() {
			out = *st
			return false, nil
		}
		for m := range st.Bundle {
			st.Bundle[m].Split = true
		}
		st.Record = append(st.Record, Entry{At: now, Stage: string(StageHandedBack),
			Note: "the drain split the bundle: " + strings.Join(st.Issues(), ", ") + " are taken up again, each on its own"})
		st.UpdatedAt = now
		out = *st
		return true, nil
	})
	return out, err
}

package loop

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// A lane handed back as stuck or closed is said in the drive's own words
// (iss-2612092210544262; dcn-2612092250406197): its home names the host
// session's discard command (stuck.go, drain_finish.go, terminal.dropRun),
// which never reaches the person, so the drive's line does not say the route;
// it says what stopped the lane, composed from the lane's own record (the
// refusal its hand-back was composed from, its head), and asks the acts that
// are the person's. A handed-back lane is never resumed (drain_readmit.go): its
// work is finished by hand in the worktree and branch the run keeps, or the
// issue's record is changed on origin's default branch so a drain judges it
// afresh and opens a new lane on it, or the run is discarded. Where the issue
// is finished or with someone else (a home that is not a person's, or a
// refusal whose final says so through finalNotThisLanes), the discard is the
// person's one act. The route whole stays the run's record and the event's
// Host detail.

// laneActs are the acts open to a person on a lane handed back as stuck or
// closed, the tail of every ask below.
const laneActs = "finish its work by hand in the worktree and branch its run keeps, change the issue's record on origin's " +
	"default branch so a drain judges it afresh and opens a new lane, or discard the run"

// The asks a lane handed back as stuck or closed puts to a person, by how it
// stopped: each says why in the drive's words, then the person's acts. They
// are drive asks (DriveAsk), word for word.
const (
	askStuckPreflight      = "it kept being stopped at its preflight: " + laneActs
	askStuckPreflightFinal = "its preflight failed in a way that cannot change: " + laneActs
	askStuckFinal          = "its step was refused in a way that cannot change: " + laneActs
	askStuckHold           = "it waited too long on another holder's hold: " + laneActs
	askStuckMinutes        = "its step kept being refused past the time bound: " + laneActs
	askStuckRefused        = "its step kept being refused the same way: " + laneActs
	askStuckOther          = "it could not go on: " + laneActs
	askClosed              = "its pull request was closed unmerged: " + laneActs
	askStuckElsewhere      = finalNotThisLanes + ": discard the run, or leave its worktree and branch for whoever the issue is with"
	// askStuckPreflightBefore is askStuckPreflight as releases up to v0.19.2
	// worded it: a drive keeps what it asked, so a reader holds an entry to
	// these words too.
	askStuckPreflightBefore = "its preflight kept failing: " + laneActs
)

// finalNotThisLanes ends every final of a refusal that says the issue is
// finished or with someone else (notThisLanes): a lane handed back on one is
// asked only to be discarded, chosen by this constant and never by the
// final's other words.
const finalNotThisLanes = "its issue is no longer this lane's to work on"

// notThisLanes is the final of a refusal saying why, the issue finished or
// with someone else, ending with finalNotThisLanes.
func notThisLanes(why string) string {
	return why + "; " + finalNotThisLanes
}

// personsHome begins the home of every hand-back whose issue stays a
// person's; a home beginning otherwise (terminal.dropRun's: the peer who
// holds it, no one when it has finished, another copy) names someone else.
const personsHome = "a person:"

// preflightFailed begins the refusal a lane's own preflight failing logs
// (terminal.stepRefused).
const preflightFailed = "its preflight failed"

// stuckForMinutes begins the reason stuckReason gives a lane stuck by the
// minutes bound with refusals counted: the other forms say a count, a hold or
// a refusal that cannot change.
const stuckForMinutes = "its step has been refused at "

// laneBackKind reports whether r is a lane's hand-back as stuck or closed,
// the routes whose home is a host session's discard command.
func laneBackKind(r DrainRoute) bool {
	return r.From == "lane" && (r.Kind == HandBackStuck || r.Kind == HandBackClosed)
}

// laneBack is what the drive says of r, a lane's hand-back as stuck or
// closed, and asks of a person, reading the lane from runID's state; ok
// false for any other route. A run that cannot be read is said from the
// route's reason alone.
func (t *terminal) laneBack(r DrainRoute, runID string) (ask, why string, ok bool) {
	if !laneBackKind(r) {
		return "", "", false
	}
	var lane *Lane
	if ValidRunID(runID) {
		if st, err := ReadState(t.repoRoot, runID); err == nil {
			lane = handedBackLane(st, r.Kind)
		}
	}
	ask, why = laneBackWords(r, lane)
	return ask, why, true
}

// handedBackLane is st's last lane handed back as kind, nil for none.
func handedBackLane(st State, kind string) *Lane {
	for i := len(st.Lanes) - 1; i >= 0; i-- {
		if hb := st.Lanes[i].HandBack; hb != nil && hb.Kind == kind {
			l := st.Lanes[i]
			return &l
		}
	}
	return nil
}

// laneBackWords is the ask and the reason for r, a lane's hand-back as stuck
// or closed, from its lane (nil where it could not be read). The lane's last
// refusal is read only where the hand-back's reason was composed from it
// (stuckReason, whose every form ends with the refusal's reason): a lane
// handed back for another cause (a peer's reservation, a writer withdrawn)
// keeps a refusal that is not why it stopped, and is said by its hand-back's
// reason. Text the loop read rather than wrote (a refusal's reason, the
// hand-back's) is said only where it names no host session's command
// (hostWords), and a refusal's or a stuck lane's reason is quoted, with why the
// refusal cannot change, since each can carry what git, a hook or the forge
// printed, or a file's name. What the lane left open on the forge ends the
// reason, since the commits there can still be merged (leftOpenNote).
func laneBackWords(r DrainRoute, lane *Lane) (ask, why string) {
	read := func(text string) string {
		if said, _, host := hostWords(text); !host {
			return said
		}
		return ""
	}
	quoted := func(text string) string {
		s := read(text)
		if s == "" {
			return ""
		}
		// A note cuts what it keeps at maxResolutionText, so the text is cut
		// here first, by its length once quoted, and its closing quote stays: a
		// sentence quotes two texts at most.
		const most = maxResolutionText / 3
		q := strconv.Quote(s)
		for n := most - len(`"..."`); len(q) > most; n /= 2 {
			q = strconv.Quote(clipBytes(s, n))
		}
		return q
	}
	reason, home := r.Reason, r.Home
	if lane != nil && lane.HandBack != nil {
		reason, home = lane.HandBack.Reason, lane.HandBack.Home
	}
	var ref *LaneRefused
	if lane != nil && lane.Refused != nil && lane.Refused.Reason != "" && strings.HasSuffix(reason, lane.Refused.Reason) {
		ref = lane.Refused
	}
	// A refusal stored before the preflight's carried their label is known by
	// its words.
	preflight := ref != nil && (ref.Check == preflightCheck || strings.HasPrefix(ref.Reason, preflightFailed))
	last := func() string {
		if ref == nil {
			return ""
		}
		return quoted(ref.Reason)
	}
	switch {
	case r.Kind == HandBackClosed:
		ask, why = askClosed, "its pull request was closed unmerged"
		if s := read(reason); s != "" {
			why = s
		}
	case ref == nil:
		ask, why = askStuckOther, "it could not go on"
		if s := quoted(reason); s != "" {
			why += ": " + s
		}
	case strings.HasPrefix(ref.Final, PreflightFinalPrefix):
		ask, why = askStuckPreflightFinal, "its preflight failed in a way that cannot change"
		if s := read(ref.Final); s != "" {
			why = s + ", which cannot change"
		}
		why += ", refused at " + refusedAt(*ref)
		if s := last(); s != "" {
			why += ": " + s
		}
	case ref.Final != "":
		ask, why = askStuckFinal, "its step was refused at "+refusedAt(*ref)+" in a way that cannot change"
		if s := quoted(ref.Final); s != "" {
			why += " (" + s + ")"
		}
		if s := last(); s != "" {
			why += ": " + s
		}
	case ref.Count == 0:
		ask = askStuckHold
		why = fmt.Sprintf("it waited at %s for %d minutes on another holder's hold on a path its branch changes",
			refusedAt(*ref), refusedMinutes(*ref))
		if s := last(); s != "" {
			why += ": " + s
		}
	case strings.HasPrefix(reason, stuckForMinutes):
		// Refusals at one stage for the minutes bound, not all of one kind:
		// the last is said as the last, never as a count of it.
		ask = askStuckMinutes
		why = fmt.Sprintf("its step was refused at %s for %d minutes", refusedAt(*ref), refusedMinutes(*ref))
		if s := last(); s != "" {
			why += ", the last refusal: " + s
		}
	case preflight:
		// The refusals counted can differ: a preflight that failed, one not
		// run, and a check after one that passed.
		ask = askStuckPreflight
		why = fmt.Sprintf("it was stopped at its preflight %s in a row at %s", times(ref.Count), ref.Stage)
		if s := last(); s != "" {
			why += ", the last: " + s
		}
	default:
		ask = askStuckRefused
		why = fmt.Sprintf("its step was refused the same way %s in a row at %s", times(ref.Count), refusedAt(*ref))
		if s := last(); s != "" {
			why += ": " + s
		}
	}
	if r.Kind == HandBackStuck && ((home != "" && !strings.HasPrefix(home, personsHome)) || (ref != nil && strings.HasSuffix(ref.Final, finalNotThisLanes))) {
		// The issue is finished or with someone else: its work and its
		// record are not the person's, only the run this lane left.
		ask = askStuckElsewhere
	}
	if lane != nil && lane.HeadSHA != "" {
		why += ", on " + shortSHA(lane.HeadSHA)
	}
	if preflight && (ask == askStuckPreflight || ask == askStuckMinutes) {
		why += "; any output of the preflight's is in the drive's log, where the drive kept one"
	}
	why += "; its run keeps the lane's worktree and branch"
	if lane != nil {
		why += leftOpenNote(*lane)
	}
	return ask, why
}

// refusedMinutes is how long r's refusals ran, from the first to the last, in
// whole minutes, as the stuck bounds count them (stuckReason).
func refusedMinutes(r LaneRefused) int {
	return int(r.Last.Sub(r.Since) / time.Minute)
}

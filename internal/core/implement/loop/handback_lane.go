package loop

import (
	"fmt"
	"strings"
)

// A lane handed back as stuck or closed is said in the drive's own words
// (iss-2612092210544262; dcn-2612092250406197): its home names the host session's
// discard command (stuck.go, drain_finish.go), which never reaches the person,
// so the drive's line does not say the route; it says what stopped the lane,
// composed from the lane's own record (its last refusal, its head), and asks
// the act that is the person's: take the lane up again, or discard it. The
// route whole stays the run's record and the event's Host detail.

// The asks a lane handed back as stuck or closed puts to a person, by how it
// stopped: each names the person's act and, in the drive's words, why. They
// are drive asks (DriveAsk), word for word.
const (
	askStuckPreflight = "take its lane up again, or discard it: its preflight kept failing"
	askStuckFinal     = "take its lane up again, or discard it: its step was refused in a way that cannot change"
	askStuckHold      = "take its lane up again, or discard it: it waited too long on another holder's hold"
	askStuckRefused   = "take its lane up again, or discard it: its step kept being refused"
	askStuckOther     = "take its lane up again, or discard it: it could not go on"
	askClosed         = "take its lane up again, or discard it: its pull request was closed unmerged"
)

// preflightFailed begins the refusal a lane's own preflight failing logs
// (terminal.stepRefused).
const preflightFailed = "its preflight failed"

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
// or closed, from its lane (nil where it could not be read). Text the loop
// read rather than wrote (a refusal's reason, the hand-back's) is said only
// where it names no host session's command (hostWords).
func laneBackWords(r DrainRoute, lane *Lane) (ask, why string) {
	read := func(text string) string {
		if said, _, host := hostWords(text); !host {
			return said
		}
		return ""
	}
	reason := r.Reason
	if lane != nil && lane.HandBack != nil {
		reason = lane.HandBack.Reason
	}
	var ref *LaneRefused
	if lane != nil {
		ref = lane.Refused
	}
	switch {
	case r.Kind == HandBackClosed:
		ask, why = askClosed, "its pull request was closed unmerged"
		if s := read(reason); s != "" {
			why = s
		}
	case ref == nil:
		ask, why = askStuckOther, "it could not go on"
		if s := read(reason); s != "" {
			why = s
		}
	case ref.Final != "":
		ask = askStuckFinal
		why = "its step was refused at " + refusedAt(*ref) + " in a way that cannot change"
		if s := read(ref.Final); s != "" {
			why += " (" + s + ")"
		}
		if s := read(ref.Reason); s != "" {
			why += ": " + s
		}
	case ref.Count == 0:
		ask = askStuckHold
		why = fmt.Sprintf("it waited at %s for %d minutes on another holder's hold on a path its branch changes",
			refusedAt(*ref), int(ref.Last.Sub(ref.Since).Minutes()))
		if s := read(ref.Reason); s != "" {
			why += ": " + s
		}
	case strings.HasPrefix(ref.Reason, preflightFailed):
		ask = askStuckPreflight
		why = fmt.Sprintf("its preflight failed %s in a row at %s", times(ref.Count), refusedAt(*ref))
		if s := read(strings.TrimPrefix(strings.TrimPrefix(ref.Reason, preflightFailed), ": ")); s != "" {
			why += ", the last with " + s
		}
	default:
		ask = askStuckRefused
		why = fmt.Sprintf("its step was refused %s in a row at %s", times(ref.Count), refusedAt(*ref))
		if s := read(ref.Reason); s != "" {
			why += ": " + s
		}
	}
	if lane != nil && lane.HeadSHA != "" {
		why += ", on " + shortSHA(lane.HeadSHA)
	}
	if ask == askStuckPreflight {
		why += "; each failure's output is in the drive's log"
	}
	return ask, why + "; the issue stays open, and its run keeps the lane's worktree and branch"
}

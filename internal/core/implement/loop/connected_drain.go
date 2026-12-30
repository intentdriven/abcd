package loop

import (
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// connected_drain.go is a session's drain over lanes whose connected review
// waits or is held (spc-2612281014127771 step 5; dcn-2612281002409742). Such a
// lane takes no place among the lanes in work and keeps its reservation, which
// the move renews as any lane's in progress. The drain opens other issues, comes
// back to a waiting lane at every move and to a held one once a step, a changed
// setting or a discard has moved it, names each with why it stands, and counts
// none of this as a refused step. With connectedStandingMax of them it opens no
// lane, and while one stands it does not end. A drive's drain holds none of
// this: a drive passes such a lane over to a session (connected_drive.go).

// connectedStandingMax is the lanes with a connected review waiting or held at
// which a drain opens no further one, a fixed figure.
const connectedStandingMax = 3

// DrainConnected is a drain lane whose connected review waits or is held.
type DrainConnected struct {
	Issue    string `json:"issue"`
	RunID    string `json:"run_id"`
	Lane     string `json:"lane"`
	Status   string `json:"status"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Why      string `json:"why"`
	// Codex says the review is Codex's (codex_place.go).
	Codex bool `json:"codex,omitempty"`
	// sent says what stands there went out or was charged; moved that the
	// person's settings no longer name the model it holds, so an ordinary step
	// follows them.
	sent, moved bool
	// notBefore is when codex is started on a waiting Codex place again, nil
	// where it keeps no time.
	notBefore *time.Time
}

// connectedStanding is the first of run's connected places that stands waiting
// or held. A place not yet tried, or with its request out, is work in hand.
func connectedStanding(run State) (DrainConnected, ValidationRound, int, bool) {
	for _, at := range openConnectedPlaces(run) {
		li, vi, ok := at.find(&run)
		if !ok {
			continue
		}
		rounds := run.Lanes[li].Validation
		r := rounds[len(rounds)-1]
		c := r.Validators[vi].Connected
		if c.Status != ConnectedHeld && (c.Status != ConnectedWaiting || c.Why == "") {
			continue
		}
		return DrainConnected{RunID: run.RunID, Lane: at.lane, Status: c.Status, Provider: c.Provider, Model: c.Model, Why: c.Why,
			Codex: c.Codex, sent: c.SentAt != nil, notBefore: c.NotBefore}, r, vi, true
	}
	return DrainConnected{}, ValidationRound{}, 0, false
}

// drainConnected are st's lanes in progress that stand with a connected review
// waiting or held, none under a drive. A run that cannot be read is in work, as
// lanesInWork counts it.
func (st DrainState) drainConnected(repoRoot string, d DrainOptions, roots layered.Roots) []DrainConnected {
	if d.driveEnds {
		return nil
	}
	var out []DrainConnected
	var setting *oracle.Connected
	var read, readable bool
	for _, l := range st.Lanes {
		if l.Outcome != DrainLaneInProgress || d.passedLane(l.RunID) {
			continue
		}
		run, err := ReadState(repoRoot, l.RunID)
		if err != nil {
			continue
		}
		s, r, vi, ok := connectedStanding(run)
		if !ok {
			continue
		}
		s.Issue = l.Issue
		if s.Status == ConnectedHeld {
			if !read {
				c, _, err := oracle.LoadConnected(roots)
				if c != nil && !c.Admitted {
					c = nil
				}
				setting, read, readable = c, true, err == nil
			}
			s.moved = readable && movedBySettings(setting, r.Validators, vi, ConnectedPlace{Provider: s.Provider, Model: s.Model})
		}
		out = append(out, s)
	}
	return out
}

// steppable reports whether an ordinary step can move the lane's review.
func (s DrainConnected) steppable() bool { return s.Status == ConnectedWaiting || s.moved }

// due reports whether an ordinary step taken now can: a Codex place that keeps
// a time is not started again before it.
func (s DrainConnected) due(now time.Time) bool {
	return s.steppable() && (s.notBefore == nil || !now.Before(*s.notBefore))
}

// ways is what moves the review.
func (s DrainConnected) ways(runID, lane string) string {
	if s.Codex && s.Status == ConnectedWaiting {
		return codexWays(runID, s.notBefore)
	}
	return connectedWays(runID, lane, s.Status, s.sent)
}

// stands says which review stands, how and why, why being s.Why or the part of
// it a line may hold.
func (s DrainConnected) stands(why string) string {
	verb := "waits"
	if s.Status == ConnectedHeld {
		verb = "is held"
	}
	return fmt.Sprintf("%s %s: %s", reviewCalled(s.Provider, s.Model, s.Codex), verb, why)
}

// ConnectedLine is a status's line for lane's connected review that waits or is
// held: why, and what moves it. "" for a lane with none.
func ConnectedLine(runID string, lane Lane) string {
	s, _, _, ok := connectedStanding(State{RunID: runID, Lanes: []Lane{lane}})
	if !ok {
		return ""
	}
	// What the provider wrote stays last, after what moves the review.
	own, theirs := splitWords(s.Why)
	return s.stands(own) + "; " + s.ways(runID, lane.ID) + theirs
}

// said names the lane with why it stands and what moves it.
func (s DrainConnected) said() string {
	ways := s.ways(s.RunID, s.Lane)
	if s.moved {
		ways = fmt.Sprintf("your settings now say otherwise: `abcd implement step --run %s` follows them", s.RunID)
	}
	return fmt.Sprintf("%s's lane, run %s, is not counted as in work: its %s; %s", s.Issue, s.RunID, s.stands(ownWords(s.Why)), ways)
}

// connectedStaysOpen is why a drain with standing lanes does not end.
const connectedStaysOpen = "the drain stays open while a lane's connected review waits or is held"

package loop

import (
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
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

// standingPlace is one of a run's connected places that stands, with where it
// is in the run.
type standingPlace struct {
	review DrainConnected
	round  ValidationRound
	li, vi int
}

// standingPlaces are run's connected places that stand waiting or held, and its
// codex places that nothing but time or a setting moves: one waiting on the
// plan's allowance or the sign-in, its own or another's of the run, and one out
// with codex. A connected place not yet tried, or with its request out, is work
// in hand.
func standingPlaces(run State) []standingPlace {
	var waits *time.Time
	for _, at := range openConnectedPlaces(run) {
		li, vi, ok := at.find(&run)
		if !ok {
			continue
		}
		rounds := run.Lanes[li].Validation
		if c := rounds[len(rounds)-1].Validators[vi].Connected; c.Codex && c.Status == ConnectedWaiting && c.NotBefore != nil &&
			(waits == nil || waits.Before(*c.NotBefore)) {
			waits = c.NotBefore
		}
	}
	var out []standingPlace
	for _, at := range openConnectedPlaces(run) {
		li, vi, ok := at.find(&run)
		if !ok {
			continue
		}
		rounds := run.Lanes[li].Validation
		r := rounds[len(rounds)-1]
		c := r.Validators[vi].Connected
		s := DrainConnected{RunID: run.RunID, Lane: at.lane, Status: c.Status, Provider: c.Provider, Model: c.Model, Why: c.Why,
			Codex: c.Codex, sent: c.SentAt != nil, notBefore: c.NotBefore}
		switch {
		case c.Status == ConnectedHeld, c.Status == ConnectedWaiting && c.Why != "":
		case c.Codex && c.Status == ConnectedWaiting && waits != nil:
			s.Why = "another Codex review of this run waits on the plan's allowance or the sign-in"
		case c.Codex && c.Status == ConnectedSent && c.SentAt != nil:
			then := c.SentAt.Add(codexStale(nil, r.Validators[vi].Role))
			s.Why, s.notBefore = "codex was started on it and may still answer", &then
		default:
			continue
		}
		if s.Codex && s.Status == ConnectedWaiting && s.notBefore == nil {
			s.notBefore = waits
		}
		out = append(out, standingPlace{review: s, round: r, li: li, vi: vi})
	}
	return out
}

// connectedStanding is the first of run's places that stands and holds its
// lane: a wait for codex holds back the start of codex and nothing else, so a
// codex place holds no lane while a step has other work in the run.
func connectedStanding(run State) (DrainConnected, ValidationRound, int, bool) {
	busy := run.stepWork()
	for _, p := range standingPlaces(run) {
		if !(p.review.Codex && busy) {
			return p.review, p.round, p.vi, true
		}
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
	var cfg *runner.Config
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
		if s.Codex {
			if cfg == nil {
				cfg, _ = runner.Load(roots)
			}
			s.readCodex(roots, cfg, run, r.Validators[vi])
		}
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

// readCodex reads a standing codex review against the settings as they stand:
// whether they still give its place to codex on the profile it waits for, and,
// for one out with codex, when a step gives it up.
func (s *DrainConnected) readCodex(roots layered.Roots, cfg *runner.Config, run State, v ValidatorRun) {
	for _, l := range run.Lanes {
		if l.ID != s.Lane {
			continue
		}
		switch s.Status {
		case ConnectedWaiting:
			profile, given := codexGiven(roots, cfg, l, v.Role)
			s.moved = !given || v.Connected.Profile != "" && profile != v.Connected.Profile
		case ConnectedSent:
			if cfg != nil && v.Connected.SentAt != nil {
				then := v.Connected.SentAt.Add(codexStale(cfg, v.Role))
				s.notBefore = &then
			}
		}
	}
}

// steppable reports whether an ordinary step can move the lane's review, now or
// with time.
func (s DrainConnected) steppable() bool { return s.Status != ConnectedHeld || s.moved }

// due reports whether an ordinary step taken now can: a Codex place that keeps
// a time is not started again before it.
func (s DrainConnected) due(now time.Time) bool {
	return s.steppable() && (s.moved || s.notBefore == nil || !now.Before(*s.notBefore))
}

// ways is what moves the review.
func (s DrainConnected) ways(runID, lane string) string {
	if s.Codex {
		return codexWays(runID, s.notBefore, false)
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
// held, in run: why, and what moves it. "" for a lane with none.
func ConnectedLine(run State, lane Lane) string {
	for _, p := range standingPlaces(run) {
		s := p.review
		if s.Lane != lane.ID {
			continue
		}
		ways := s.ways(run.RunID, lane.ID)
		if s.Codex && run.stepWork() {
			ways = codexWays(run.RunID, s.notBefore, true)
		}
		// What the provider wrote stays last, after what moves the review.
		own, theirs := splitWords(s.Why)
		return s.stands(own) + "; " + ways + theirs
	}
	return ""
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

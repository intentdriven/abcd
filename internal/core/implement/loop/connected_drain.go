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
//
// A lane whose Codex review waits on the plan's allowance or the sign-in is one
// of them while its run has no other work. A lane with a review out with codex
// is not: it is in work, named at every move with the time from which a step
// gives that review to the host.

// connectedStandingMax is the lanes with a connected review waiting or held at
// which a drain opens no further one, a fixed figure.
const connectedStandingMax = 3

// DrainConnected is a drain lane whose connected review waits or is held: its
// words are one place's, and its times the whole run's.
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
	// person's settings changed under it, so an ordinary step follows them.
	sent, moved bool
	// notBefore is the earliest time a step can act on a place of the run, nil
	// where one can now or none moves with time.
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
// codex places that only time or a setting moves: one waiting on the plan's
// allowance or the sign-in, its own or another's of the run. A connected place
// not yet tried, or a request out, is work in hand.
func standingPlaces(run State) []standingPlace {
	waits := run.codexWaitsUntil(time.Time{}, "")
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
		default:
			continue
		}
		if s.Codex && s.notBefore == nil {
			s.notBefore = waits
		}
		out = append(out, standingPlace{review: s, round: r, li: li, vi: vi})
	}
	return out
}

// codexOut are run's places that are out with codex.
func (st State) codexOut() []standingPlace {
	var out []standingPlace
	for _, at := range openConnectedPlaces(st) {
		li, vi, ok := at.find(&st)
		if !ok {
			continue
		}
		rounds := st.Lanes[li].Validation
		r := rounds[len(rounds)-1]
		c := r.Validators[vi].Connected
		if c.Codex && c.Status == ConnectedSent {
			s := DrainConnected{RunID: st.RunID, Lane: at.lane, Status: c.Status, Provider: c.Provider, Model: c.Model, Codex: true, sent: true}
			out = append(out, standingPlace{review: s, round: r, li: li, vi: vi})
		}
	}
	return out
}

// codexOutSaid is what is said of p, a place out with codex: from when a step
// gives its review to the host, or that a kept answer is there to record.
func (c codexView) codexOutSaid(p standingPlace) string {
	v := p.round.Validators[p.vi]
	step := "`abcd implement step --run " + c.st.RunID + "`"
	name := reviewCalled(p.review.Provider, p.review.Model, true)
	if c.root != "" && c.answerKept(v, p.round.HeadSHA) {
		return name + " has its answer kept: " + step + " records it now"
	}
	if v.Connected.SentAt == nil {
		return name + " is out: " + step + " takes it up"
	}
	at := v.Connected.SentAt.UTC()
	return fmt.Sprintf("%s is out: codex was started on it at %s; %s records its answer, and with none gives the review to the host at or after %s; "+
		"a step or a drain's move %s keeps the lane's reservation until then",
		name, at.Format(time.RFC3339), step, codexStaleAt(c.cfg, v.Role, v.Connected).UTC().Truncate(time.Second).Format(time.RFC3339), heldEvery)
}

// connectedStanding is the first of run's places that stands and holds its
// lane out of the lanes in work. A run with a review out with codex is in
// work, and a wait for codex holds back the start of codex and nothing else, so
// a waiting codex place holds no lane while a step has other work in the run.
func connectedStanding(run State) (DrainConnected, ValidationRound, int, bool) {
	if len(run.codexOut()) > 0 {
		return DrainConnected{}, ValidationRound{}, 0, false
	}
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
func (st DrainState) drainConnected(repoRoot string, d DrainOptions, roots layered.Roots, now time.Time) []DrainConnected {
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
		if _, _, _, ok := connectedStanding(run); !ok {
			continue
		}
		if cfg == nil {
			// A configuration that cannot be read ends no wait (codexGiven).
			cfg, _ = runner.Load(roots)
		}
		busy := run.stepWork()
		view := codexView{repoRoot, roots, cfg, run, now}
		// Every standing place is judged: the lane is due where any one is,
		// and otherwise at the earliest time.
		var best DrainConnected
		rank := -1
		for _, p := range standingPlaces(run) {
			s := p.review
			if s.Codex && busy {
				continue
			}
			t := view.turn(run.Lanes[p.li], p.round, p.vi)
			if s.Status == ConnectedHeld {
				if !read {
					c, _, err := oracle.LoadConnected(roots)
					if c != nil && !c.Admitted {
						c = nil
					}
					setting, read, readable = c, true, err == nil
				}
				t.moved = readable && movedBySettings(setting, p.round.Validators, p.vi, ConnectedPlace{Provider: s.Provider, Model: s.Model})
				t.now = t.moved
			}
			s.moved, s.notBefore = t.moved, t.from
			if t.unread != "" {
				// The error quotes a setting's own value, so it is cleaned as a
				// step cleans it.
				own, theirs := splitWords(s.Why)
				said := (&placeCall{root: repoRoot}).reason(t.unread) + " could not be read"
				if t.from != nil {
					said += ", so the wait stands"
				}
				s.Why = own + "; " + said + theirs
			}
			r := 0
			switch {
			case t.moved:
				r = 3
			case t.now:
				r = 2
			case t.from != nil:
				r = 1
			}
			if r > rank || r == 1 && rank == 1 && t.from.Before(*best.notBefore) {
				best, rank = s, r
			}
		}
		if rank >= 0 {
			best.Issue = l.Issue
			out = append(out, best)
		}
	}
	return out
}

// steppable reports whether an ordinary step can move the lane's review, now or
// with time.
func (s DrainConnected) steppable() bool { return s.Status != ConnectedHeld || s.moved }

// due reports whether an ordinary step taken now can.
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

// ConnectedLine is a status's line for lane's connected review that waits, is
// held or is out with codex, in run: why, and what moves it. "" for a lane with
// none. cfg, nil where none was read, says how long a launch may last.
func ConnectedLine(run State, lane Lane, cfg *runner.Config) string {
	for _, p := range run.codexOut() {
		if p.review.Lane == lane.ID {
			return (codexView{cfg: cfg, st: run}).codexOutSaid(p)
		}
	}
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

// outSaid names each of st's lanes in work with a review out with codex, and
// from when a step gives that review to the host, "" for none. A drive's drain
// says none, passing such a lane over to a session.
func (st DrainState) outSaid(repoRoot string, d DrainOptions, roots layered.Roots, now time.Time) string {
	if d.driveEnds {
		return ""
	}
	said := ""
	var cfg *runner.Config
	for _, l := range st.Lanes {
		if l.Outcome != DrainLaneInProgress || d.passedLane(l.RunID) {
			continue
		}
		run, err := ReadState(repoRoot, l.RunID)
		if err != nil {
			continue
		}
		for _, p := range run.codexOut() {
			if cfg == nil {
				cfg, _ = runner.Load(roots)
			}
			said = joinNext(said, fmt.Sprintf("%s's lane, run %s, keeps its place in work: its %s", l.Issue, l.RunID,
				(codexView{repoRoot, roots, cfg, run, now}).codexOutSaid(p)))
		}
	}
	return said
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

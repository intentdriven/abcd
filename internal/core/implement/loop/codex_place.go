package loop

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// codex_place.go gives a reviewer's place of a build to Codex
// (itd-2612090324132384, spc-2612300146386688 step 2), by the connected
// review's way (connected_review.go). The validate stage marks the place as
// that reviewer falls due and hands it to nobody, and abcd's own pass after the
// step starts codex on it, once: codex is sent the lane's self-contained
// request and not the repository. One role takes one place of a round.
//
// A used-up allowance or a failed sign-in, which codex reports once started,
// leaves the place waiting and is never answered by another reviewer: the place
// keeps the time codex is started on it again, and until then nothing of the run
// starts codex on that profile. The wait holds back that start and nothing
// else, and it ends at once where a list, the route, the profile or the
// repository's rule no longer gives the place to codex on the profile it waits
// for (codexGiven); a setting that cannot be read ends nothing. A place out with
// codex is work in hand and no wait. Every other refusal, a declined review and a broken or
// unusable answer among them, gives the place to the host's reviewer with a
// fallback receipt. A drive, a trial and an auto-plan run ask codex nothing:
// they mark no place, and a drive gives one a session left to its own reviewer.
//
// Every review of a role the person routes to codex that another reviewer makes
// has exactly one fallback receipt, which names the review by its return path,
// why codex did not make it, and who did. It is written in the same locked
// write that hands the place out or takes it from codex. Every later write that
// hands the place out again names who is handed it, on a receipt that was
// already there too (handTo), a runner's claim among them; a session's step or
// hand-in by hand names the host on each place its answer leaves with the host
// (leftWithHost); and the write that records the verdict names the route that
// answered, where one did (madeBy). A claim whose launch started nothing puts
// the earlier name back; a launch that ran does not.
//
// What a request was prepared under is asked again once codex's profile is held,
// ahead of the one start (codexSince), as a connected review asks as its request
// leaves (since). What the launch came to is written beside the return's path,
// signed as a connected reply is, before the run's lock is asked for, so a
// later step settles it and a busy lock loses nothing.

// codexRetry is how long a waiting codex place stands before codex is started
// on it again where codex names no reset time: the drain's own wait.
const codexRetry = drainWaitMinutes * time.Minute

// heldLookAgain is the longest a session is told to stay away from a lane
// that waits on codex: a quarter of the reservation's lease. A renewal is due
// from half the lease, so a session that moves when it is told renews with
// about a quarter of the lease still to run.
const heldLookAgain = lease.Default / 4

// timeTold is the time a session is told for a wait that ends at t: t itself,
// or heldLookAgain from now where t is further off. A move made before codex's
// own time starts no codex.
func timeTold(t *time.Time, now time.Time) *time.Time {
	if t == nil {
		return nil
	}
	if most := now.Add(heldLookAgain).UTC().Truncate(time.Second); t.After(most) {
		return &most
	}
	return t
}

// What is said beside a time that is, or may be, later than the next move is
// due: how often a session is to move, and why it is asked sooner.
var (
	heldEvery   = fmt.Sprintf("at least every %d minutes", int(heldLookAgain/time.Minute))
	askedSooner = fmt.Sprintf("you are asked back sooner because a move renews the lane's reservation, which lapses %d hours after its last renewal",
		int(lease.Default/time.Hour))
)

// codexUnderSlot stands between the profile's slot being held and the asking
// again; a test stops a step there.
var codexUnderSlot = func() {}

// codexResetBound is how far ahead a reset time codex names is taken: its
// longest allowance period is a week.
const codexResetBound = 8 * 24 * time.Hour

// Why a review of a role routed to codex is made elsewhere although nothing
// refused codex.
const (
	unaskedDrive    = "a drive asks codex nothing"
	unaskedTrial    = "a model trial asks codex nothing"
	unaskedAutoPlan = "an auto-plan run's reviews stay with the host"
	unaskedOther    = "codex takes one place of a role in a round, and this is another"
	unaskedModel    = "the connected model was given this place and did not make the review"
	unaskedPaused   = "the place was already handed to a runner, which paused, and codex is given only a place not yet handed out"
)

// codexAsk is a role the person routes to codex, as a step reads it.
type codexAsk struct {
	// model is the model the person set for codex, "" where it cannot be read:
	// the send then says why.
	model string
	// unasked says why this step asks codex nothing for the role, "" where it
	// asks; ran is who is handed a place codex is not asked for.
	unasked, ran string
}

// handedTo is who is handed a place of role that codex does not take: the
// drive's own runner for it on a drive's walled configuration, else the host.
func handedTo(cfg *runner.Config, role string) string {
	if cfg != nil && cfg.OnWalledLogin() {
		return cfg.RouteFor(role).Runner
	}
	return runner.Host
}

// codexRouted says which review roles the person routes to codex, nil where
// they route none. unasked says why the step asks codex nothing, "" where it
// asks.
func codexRouted(cfg *runner.Config, unasked string) func(role string) *codexAsk {
	routed := func(role string) bool {
		return slices.Contains(reviewRoles, role) && cfg.PersonRoute(role).Runner == runner.Codex
	}
	if cfg == nil || !slices.ContainsFunc(reviewRoles, routed) {
		return nil
	}
	_, model, err := runner.NewCodexReviewer(cfg).Settings()
	if err != nil {
		model = ""
	}
	return func(role string) *codexAsk {
		if !routed(role) {
			return nil
		}
		return &codexAsk{model: model, unasked: unasked, ran: handedTo(cfg, role)}
	}
}

// unaskedFor is why codex is not asked for place i of the round's vs as that
// place is handed out, "" where codex takes it.
func (a codexAsk) unaskedFor(vs []ValidatorRun, i int, trial bool) string {
	switch {
	case a.unasked != "":
		return a.unasked
	case trial:
		return unaskedTrial
	case vs[i].Connected != nil:
		return unaskedModel
	case codexHasOther(vs, i):
		return unaskedOther
	}
	return ""
}

// unmadeReview is the receipt of one review codex does not make, with the
// record's line of it: what a step's locked write keeps.
type unmadeReview struct {
	receipt runner.FallbackReceipt
	note    string
}

// unmade is the receipt of the review at ret, of round's place of role, that
// codex is not asked for because of why, and that by is handed.
func unmade(now time.Time, round int, role, ret, why, by string) *unmadeReview {
	return &unmadeReview{
		receipt: runner.FallbackReceipt{At: now, Role: role, Asked: runner.Codex, Reason: runner.ReasonRefused, Detail: why, Ran: by, Place: ret},
		note: fmt.Sprintf("round %d: the %s was routed to codex, which was not asked (%s); %s runs it, its return at %s",
			round, role, why, by, ret),
	}
}

// nameUnmade writes u on lane: the one receipt of its review, in the place of
// an earlier one for the same return, and its line, once.
func (st *State) nameUnmade(lane string, u unmadeReview) {
	fbs := slices.DeleteFunc(slices.Clone(st.Fallbacks), func(f runner.FallbackReceipt) bool {
		return f.Asked == runner.Codex && f.Place == u.receipt.Place
	})
	st.Fallbacks = append(fbs, u.receipt)
	if !slices.ContainsFunc(st.Record, func(e Entry) bool { return e.Lane == lane && e.Note == u.note }) {
		st.Record = append(st.Record, Entry{At: u.receipt.At, Lane: lane, Stage: StageFallback, Note: u.note})
	}
}

// unmadeAt is the index of the receipt of the review at ret that codex did not
// make, -1 for none.
func (st State) unmadeAt(ret string) int {
	return slices.IndexFunc(st.Fallbacks, func(f runner.FallbackReceipt) bool { return f.Asked == runner.Codex && f.Place == ret })
}

// handTo brings the receipt of the review at ret, where codex did not make it,
// to who is handed its place, as the locked write that hands it out again is
// made. to "" names nobody.
func (st *State) handTo(now time.Time, lane, ret, to string) {
	st.nameRan(now, lane, ret, to, "the %s codex did not make is now with %s, its return at %s")
}

// leftWithHost names the host on the receipt of each review codex did not make
// that a session's answer leaves with the host, in the locked write that goes
// with that answer: a reviewer's await, not paused, with no runner's claim
// alive on it and nothing at its return path. A place routed to a runner is
// that runner's, whose claim names it, unless only a restart takes it up again
// (Await.Kept). drop takes a claim that has run out off the await, as a step
// does; a hand-in leaves it, for a take-over to judge the agent by. A drive
// leaves the host nothing, and a trial's role is its cell's. It reports whether
// it changed the run.
func (st *State) leftWithHost(repoRoot string, o Options, drop bool) bool {
	if o.driverIsSelf || drivenBy(o) || st.Trial {
		return false
	}
	now, changed := o.now(), false
	for i, lane := range st.Lanes {
		if lane.Stage == StageDone || lane.Stage == StageDiscarded || lane.HandBack != nil {
			continue
		}
		for k, a := range lane.Awaits {
			if _, reviewer := reviewerVerdicts[a.Role]; !reviewer || a.Paused != nil {
				continue
			}
			if a.Running != nil && now.Before(a.Running.Until) {
				continue
			}
			if a.Kept == "" && o.asked != nil && !leftToHost(o.asked.RouteFor(a.Role).Runner) {
				continue
			}
			if received(repoRoot, a.Receipt) {
				continue
			}
			lines := len(st.Record)
			st.handTo(now, lane.ID, a.Receipt, runner.Host)
			changed = changed || len(st.Record) != lines
			if drop && a.Running != nil {
				st.Lanes[i].Awaits = slices.Clone(st.Lanes[i].Awaits)
				st.Lanes[i].Awaits[k].Running = nil
				changed = true
			}
		}
	}
	if changed {
		st.UpdatedAt = now
	}
	return changed
}

// madeBy brings the receipt of the review at ret, where codex did not make it,
// to who did, as its verdict is recorded. by "" says nothing tells who
// answered, so what the last hand-out said stands. A review codex did make
// after all keeps no receipt.
func (st *State) madeBy(now time.Time, lane, ret, by string) {
	if k := st.unmadeAt(ret); k >= 0 && by == runner.Codex {
		st.Fallbacks = slices.Delete(slices.Clone(st.Fallbacks), k, k+1)
		return
	}
	st.nameRan(now, lane, ret, by, "the %s codex did not make was made by %s, its return at %s")
}

// nameRan sets who ran the review at ret on its receipt, with said as the
// record's line, where that is another than the receipt names.
func (st *State) nameRan(now time.Time, lane, ret, ran, said string) {
	k := st.unmadeAt(ret)
	if k < 0 || ran == "" || st.Fallbacks[k].Ran == ran {
		return
	}
	st.Fallbacks = slices.Clone(st.Fallbacks)
	st.Fallbacks[k].Ran = ran
	st.Record = append(st.Record, Entry{At: now, Lane: lane, Stage: StageFallback,
		Note: fmt.Sprintf(said, st.Fallbacks[k].Role, ran, ret)})
}

// sayUnmade has a step's answer say that the review it handed out is one codex
// did not make. It is asked after the reviewer route's turn, whose own fallback
// the answer then carries instead.
func (res *StepResult) sayUnmade() {
	fb := res.unmade
	if fb == nil || res.Fallback != nil {
		return
	}
	res.Fallback = fb
	res.Next = joinNext(res.Next, fmt.Sprintf("the %s is routed to codex, which was not asked: %s", fb.Role, fb.Detail))
}

// codexHasOther reports whether another place of validator i's role in the
// round was given to codex, given back to the host since or not.
func codexHasOther(vs []ValidatorRun, i int) bool {
	for j, v := range vs {
		if j != i && v.Role == vs[i].Role && v.Connected != nil && v.Connected.Codex {
			return true
		}
	}
	return false
}

// takeCodexPlace marks v as codex's: the lane stays at validate and no agent is
// handed the place.
func takeCodexPlace(a codexAsk, lane Lane, r ValidationRound, v *ValidatorRun) Outcome {
	v.Connected = &ConnectedPlace{Provider: oracle.CodexReviewer, Model: a.model, Status: ConnectedWaiting, Codex: true}
	who := v.Role
	if v.Class != "" {
		who = fmt.Sprintf("%s (reviewer %d)", v.Role, v.Reviewer)
	}
	return Outcome{Stay: true, Note: fmt.Sprintf("round %d: the %s's place for %s's head %s is codex's",
		r.Round, who, lane.ID, shortSHA(r.HeadSHA))}
}

// codexPlaceOf reports whether a lane of st has an open place of role that is
// codex's.
func (s State) codexPlaceOf(role string) bool {
	for _, at := range openConnectedPlaces(s) {
		li, vi, ok := at.find(&s)
		if !ok {
			continue
		}
		rounds := s.Lanes[li].Validation
		if v := rounds[len(rounds)-1].Validators[vi]; v.Role == role && v.Connected.Codex {
			return true
		}
	}
	return false
}

// reviewCalled names the review a marked place takes, on a status line.
func reviewCalled(provider, model string, codex bool) string {
	if codex {
		if model == "" {
			return "Codex review"
		}
		return "Codex review (" + model + ")"
	}
	return fmt.Sprintf("connected review by %s (%s)", provider, model)
}

// codexStale is past the longest one launch lasts, its wait for the profile
// included: a place marked as out for longer has no answer coming.
func codexStale(cfg *runner.Config, role string) time.Duration {
	return 2*max(landreview.CodexRunTimeout, cfg.TimeoutFor(role)) + 5*time.Minute
}

// codexStaleAt is when the sent place p, with no answer, goes to the host: the
// time it was marked with, so a timeout set since its launch moves nothing. A
// place marked with none is counted on the settings as they stand.
func codexStaleAt(cfg *runner.Config, role string, p *ConnectedPlace) time.Time {
	if p.StaleAt != nil {
		return *p.StaleAt
	}
	return p.SentAt.Add(codexStale(cfg, role))
}

// fillCodex takes a codex place as far as this call may, as fill does a
// connected one.
func (p *placeCall) fillCodex(out *ConnectedResult, st State, lane Lane, r ValidationRound, vi int, send bool) (*ConnectedResult, error) {
	v := r.Validators[vi]
	p.waitSince = v.Connected.WaitingSince
	switch out.Status {
	case ConnectedSent:
		// An outcome a step kept and could not record is settled, whatever
		// holds this call.
		if k, ok := p.keptCodex(*v.Connected, r.HeadSHA); ok {
			return p.codexSettle(out, v.Role, k)
		}
		if at := v.Connected.SentAt; at != nil && p.o.now().Before(codexStaleAt(p.cr.Runners, v.Role, v.Connected)) {
			then := codexStaleAt(p.cr.Runners, v.Role, v.Connected).UTC().Truncate(time.Second)
			out.Why = fmt.Sprintf("codex was started on it at %s and may still answer; run `abcd implement step --run %s` again at or after %s: "+
				"with no answer by then, the host's reviewer takes the place; until then take one %s, which keeps the lane's reservation",
				at.UTC().Format(time.RFC3339), p.runID, then.Format(time.RFC3339), heldEvery)
			out.WaitingUntil = &then
			return out, nil
		}
		return p.retire(send, func(c ConnectedPlace) bool {
			_, ok := p.keptCodex(c, r.HeadSHA)
			return ok
		}, func() (*ConnectedResult, error) {
			return p.codexToHost(out, v.Role, ConnectedSent, reasonInterrupted,
				"the step that started codex stopped before it kept an answer", "", "")
		})
	case ConnectedWaiting:
		if p.hostOnly {
			return p.codexReturned(out, v.Role, ConnectedWaiting, unaskedDrive+", so the drive's own reviewer takes the place")
		}
		// Until the wait ends nothing is started and nothing written.
		out.WaitingUntil = nil
		if until, unread := (codexView{p.root, p.cr.Roots, p.cr.Runners, st, p.o.now()}).held(lane, v); until != nil {
			out.WaitingUntil = until
			if out.Why == "" {
				out.Why = "another Codex review of this run waits on the plan's allowance or the sign-in"
			}
			if unread != "" {
				own, theirs := splitWords(out.Why)
				out.Why = own + "; " + p.reason(unread) + " could not be read, so the wait stands and nothing was sent" + theirs
			}
			return out, nil
		}
		if !send {
			return out, nil
		}
	default:
		return out, nil
	}
	return p.sendCodex(out, st, lane, r, vi)
}

// codexGiven is the profile codex would be started on for lane's review of
// role, and whether the settings as they stand give the place to codex at all:
// the role's route, both of the person's lists and the repository's own rule.
// unread names what could not be read; it answers nothing, so only an answer
// that was read says the place is no longer codex's.
func codexGiven(roots layered.Roots, cfg *runner.Config, lane Lane, role string) (profile string, given bool, unread string) {
	if cfg == nil {
		return "", false, "the runner configuration"
	}
	if cfg.RouteFor(role).Runner != runner.Codex {
		return "", false, ""
	}
	reviewer := runner.NewCodexReviewer(cfg)
	profile, _, err := reviewer.Settings()
	if err != nil {
		return "", false, ""
	}
	home, err := reviewsKeptHome(roots, role, diffBase(lane))
	switch {
	case home != "":
		return "", false, ""
	case err != nil:
		unread = "the repository's rule on its reviews (" + err.Error() + ")"
	}
	api, err := oracle.LoadAPI(roots)
	switch {
	case err != nil:
		unread = "the list of companies the change may go to (" + err.Error() + ")"
	case !slices.Contains(api.BundledContextProviders(), oracle.CodexReviewer):
		return "", false, ""
	}
	if _, err := landreview.AdmitCodexRepository(lane.Worktree, reviewer.Repositories()); err != nil {
		var r *landreview.Refusal
		if errors.As(err, &r) && !r.Unread {
			return "", false, ""
		}
		unread = "the repository's addresses (" + err.Error() + ")"
	}
	return profile, unread == "", unread
}

// codexView is what a run's reviewer places are judged against, by a build's
// step, its status and a drain alike: the checkout, the settings as they stand,
// the run and the time.
type codexView struct {
	root  string
	roots layered.Roots
	cfg   *runner.Config
	st    State
	now   time.Time
}

// held is until when codex is not started on lane's waiting place v, nil where
// a step can act on it now: the wait has ended, or the settings no longer give
// the place to codex on the profile the wait is for. The allowance and the
// sign-in are the profile's, so one place's wait is every codex place's of the
// run on that profile. Where something cannot be read the wait stands, and
// unread names it.
func (c codexView) held(lane Lane, v ValidatorRun) (until *time.Time, unread string) {
	profile, given, unread := codexGiven(c.roots, c.cfg, lane, v.Role)
	switch {
	case unread != "":
		return c.st.codexWaitsUntil(c.now, v.Connected.Profile), unread
	case !given:
		return nil, ""
	}
	return c.st.codexWaitsUntil(c.now, profile), ""
}

// placeTurn is what one of a run's open reviewer places needs of a step: it can
// act on it now, or from a time, or only once somebody has acted.
type placeTurn struct {
	// now says a step can act on it now; from is when time lets a later one.
	now  bool
	from *time.Time
	// retry says it waits for a cause that only asking again learns, and moved
	// that the settings changed under a wait.
	retry, moved bool
	// out says its request is out, which is work in hand and no wait.
	out bool
	// unread names what could not be read, "" for nothing.
	unread string
}

// turn judges place vi of lane's round r.
func (c codexView) turn(lane Lane, r ValidationRound, vi int) placeTurn {
	v := r.Validators[vi]
	p := v.Connected
	switch {
	case p.Codex && p.Status == ConnectedSent:
		// A kept answer is recorded by the next step; with none, a step gives
		// the place to the host once no launch could still answer.
		if !c.answerKept(v, r.HeadSHA) && p.SentAt != nil {
			if then := codexStaleAt(c.cfg, v.Role, p).UTC().Truncate(time.Second); c.now.Before(then) {
				return placeTurn{from: &then, out: true}
			}
		}
		return placeTurn{now: true, out: true}
	case p.Codex && p.Status == ConnectedWaiting:
		until, unread := c.held(lane, v)
		return placeTurn{now: until == nil, from: until, unread: unread,
			moved: until == nil && c.st.codexWaitsUntil(c.now, "") != nil}
	case p.Status == ConnectedWaiting:
		return placeTurn{now: true, retry: p.Why != ""}
	case p.Status == ConnectedSent:
		return placeTurn{out: true}
	}
	return placeTurn{}
}

// answerKept reports whether the launch on v's place kept what it came to.
func (c codexView) answerKept(v ValidatorRun, head string) bool {
	_, ok := (&placeCall{root: c.root, at: connectedAt{ret: v.Return}}).keptCodex(*v.Connected, head)
	return ok
}

// codexWaitsUntil is the latest time ahead of now that an open codex place of
// st waiting on profile keeps, on any profile where it is "", nil for none.
func (st State) codexWaitsUntil(now time.Time, profile string) *time.Time {
	var until *time.Time
	for _, at := range openConnectedPlaces(st) {
		li, vi, ok := at.find(&st)
		if !ok {
			continue
		}
		rounds := st.Lanes[li].Validation
		c := rounds[len(rounds)-1].Validators[vi].Connected
		if c.Codex && c.Status == ConnectedWaiting && (profile == "" || c.Profile == profile) && c.NotBefore != nil && now.Before(*c.NotBefore) &&
			(until == nil || until.Before(*c.NotBefore)) {
			until = c.NotBefore
		}
	}
	return until
}

// codexRules asks for every rule v's codex review of lane is held to with
// model, and returns the list and cap in force; why says which does not hold.
// It is asked as the request is prepared and again as it is about to leave,
// each time with the runner configuration read for it, cfg.
func (p *placeCall) codexRules(cfg *runner.Config, st State, lane Lane, v ValidatorRun, model string) (was prepared, why string) {
	home, err := reviewsKeptHome(p.cr.Roots, v.Role, diffBase(lane))
	switch {
	case home != "":
		return was, home
	case err != nil:
		return was, err.Error()
	case !matrix.KnownModel(model) || !differsFromAll(v.WriterModels, model):
		return was, fmt.Sprintf("codex's model %s cannot be shown to be another than every model that wrote the change (%s)",
			spannedModel(model), writersPhrase(v.WriterModels))
	}
	api, err := oracle.LoadAPI(p.cr.Roots)
	if err != nil {
		return was, err.Error()
	}
	if _, named := api.Provider(oracle.CodexReviewer); named {
		return was, "a provider block is named codex, so the list cannot tell it from the Codex reviewer; rename the block"
	}
	if !slices.Contains(api.BundledContextProviders(), oracle.CodexReviewer) {
		return was, "codex is another company receiving the change and is not listed as one it may go to: add " +
			oracle.CodexReviewer + " to oracle.bundled_context_providers, in " + layered.Config.MachineOrigin()
	}
	// With a connected review in use, or a place of the round the connected
	// model's already, one of the two roles has to keep a reviewer that opens
	// files (filesFault).
	connected, err := p.setting()
	if err != nil {
		return was, "whether a connected review is in use cannot be read: " + err.Error()
	}
	role := ""
	if connected != nil {
		if home, _ := reviewsKeptHome(p.cr.Roots, connectedRole(connected), diffBase(lane)); home == "" {
			role = connectedRole(connected)
		}
	}
	inUse := role != ""
	if !inUse {
		role = lane.modelsPlaceRole()
	}
	if role != "" {
		if f := filesFault(p.cr.Roots, cfg, st, lane, role, diffBase(lane)); f != nil {
			// With the setting gone, there is no change of it to offer.
			if !inUse {
				return was, f.why
			}
			return was, f.sentence()
		}
	}
	// Codex is always another company's: the person's list and cap hold.
	bundle, err := p.bundleFor(v.Role, diffBase(lane))
	if err != nil {
		return was, err.Error()
	}
	return prepared{bundle: &bundle, base: diffBase(lane)}, ""
}

// codexStop is a launch stopped under the profile's slot, ahead of its one
// start: home says the repository now keeps the review at the host, and gone
// that the place is no longer this call's.
type codexStop struct {
	why        string
	home, gone bool
	// until is the run's wait on the profile, where that is what stopped it.
	until *time.Time
}

func (s *codexStop) Error() string { return s.why }

// codexSince asks again, with the profile's slot held, for what the request was
// prepared under with the model asked: nil where all of it stands. A launch
// can have waited for the slot as long as another review takes. model is the
// one the start would name.
func (p *placeCall) codexSince(was prepared, asked, model string) error {
	codexUnderSlot()
	changed := func(why string) error {
		return &codexStop{why: why + " while this launch waited, so nothing was sent"}
	}
	st, lane, r, vi, ours, err := p.stillOurs()
	switch {
	case err != nil:
		return changed("the run could not be read again (" + err.Error() + ")")
	case !ours:
		return &codexStop{gone: true, why: "the place is no longer this call's"}
	}
	v := r.Validators[vi]
	if home, _ := reviewsKeptHome(p.cr.Roots, v.Role, diffBase(lane)); home != "" {
		return &codexStop{home: true, why: home}
	}
	// The person's runner configuration is read again too: the route, the
	// profile, the model and the repositories codex may be sent.
	cfg, err := runner.Load(p.cr.Roots)
	if err != nil {
		return changed("the runner configuration could not be read again (" + err.Error() + ")")
	}
	if cfg.RouteFor(v.Role).Runner != runner.Codex {
		return changed("the " + v.Role + " is no longer routed to codex")
	}
	fresh := codexOf(p.cr.Codex, cfg)
	profile, set, err := fresh.Settings()
	was0, set0, _ := codexOf(p.cr.Codex, p.cr.Runners).Settings()
	switch {
	case err != nil:
		return changed("codex's settings changed (" + err.Error() + ")")
	case set != asked || set0 != asked || model != asked:
		return changed("runner.codex.model changed")
	case profile != was0:
		return changed("runner.codex.profile changed")
	}
	if _, err := landreview.AdmitCodexRepository(lane.Worktree, fresh.Repositories()); err != nil {
		var r *landreview.Refusal
		said := err.Error()
		if errors.As(err, &r) {
			if r.Unread {
				// Nothing was read, so nothing is said to have changed.
				return changed("the repository's addresses could not be read")
			}
			said = strings.TrimSuffix(r.Msg, "; nothing was sent")
		}
		return changed(said + "; runner.codex.repositories changed")
	}
	now, why := p.codexRules(cfg, st, lane, v, model)
	switch {
	case why != "":
		return changed(why + "; that changed")
	case !reflect.DeepEqual(now.bundle, was.bundle):
		return changed(bundleMoved)
	}
	// A launch that held the profile ahead of this one may have met the limit.
	if until := p.codexLimitMet(st, profile); until != nil {
		return &codexStop{until: until, why: "another Codex review of this run met the plan's allowance or the sign-in while this launch waited, so nothing was sent"}
	}
	return nil
}

// codexLimitMet is the time codex is next started on profile, as st holds it or
// as another place's launch kept it and has not yet recorded: that launch keeps
// its outcome before it gives up the profile, and records it only afterwards.
func (p *placeCall) codexLimitMet(st State, profile string) *time.Time {
	until := st.codexWaitsUntil(p.o.now(), profile)
	for _, at := range openConnectedPlaces(st) {
		li, vi, ok := at.find(&st)
		if !ok || at == p.at {
			continue
		}
		rounds := st.Lanes[li].Validation
		r := rounds[len(rounds)-1]
		c := r.Validators[vi].Connected
		if !c.Codex || c.Status != ConnectedSent || c.Profile != profile {
			continue
		}
		k, ok := (&placeCall{root: p.root, at: at}).keptCodex(*c, r.HeadSHA)
		if ok && k.Waits && k.Until != nil && p.o.now().Before(*k.Until) && (until == nil || until.Before(*k.Until)) {
			until = k.Until
		}
	}
	return until
}

// stillOurs reads the run again: this call's place, still open and still marked
// as out by the request this call made.
func (p *placeCall) stillOurs() (st State, lane Lane, r ValidationRound, vi int, ours bool, err error) {
	st, err = ReadState(p.root, p.runID)
	if err != nil {
		return st, lane, r, 0, false, err
	}
	li, vi, ok := p.at.find(&st)
	if !ok {
		return st, lane, r, 0, false, nil
	}
	lane = st.Lanes[li]
	r = lane.Validation[len(lane.Validation)-1]
	c := r.Validators[vi].Connected
	return st, lane, r, vi, c.Status == ConnectedSent && c.ReplyKey == p.sentKey, nil
}

// codexKept is what one launch of codex, or the refusal to make it, came to, as
// it is kept beside the return's path before the run's lock is asked for.
type codexKept struct {
	Head string `json:"head"`
	// Waits leaves the place waiting, until Until where only time or the
	// person's sign-in mends it.
	Waits bool       `json:"waits,omitempty"`
	Until *time.Time `json:"until,omitempty"`
	// Reason is why the host's reviewer takes the place, "" for a review and
	// for a wait.
	Reason runner.Reason `json:"reason,omitempty"`
	Why    string        `json:"why,omitempty"`
	// Said is the marked part of what codex reported.
	Said string `json:"said,omitempty"`
	// Body is the return of a review, or of an answer that was none.
	Body  string `json:"body,omitempty"`
	Filed string `json:"filed,omitempty"`
}

// keptCodex is the outcome the launch at place kept, where one stands signed by
// its call and judges head.
func (p *placeCall) keptCodex(place ConnectedPlace, head string) (codexKept, bool) {
	var k codexKept
	_, data, _ := p.unrecorded(place)
	body, _, ok := signedBody(data)
	if !ok || json.Unmarshal(body, &k) != nil || k.Head != head {
		return codexKept{}, false
	}
	return k, true
}

// codexSettle records what a launch came to on its place.
func (p *placeCall) codexSettle(out *ConnectedResult, role string, k codexKept) (*ConnectedResult, error) {
	switch {
	case k.Waits:
		return p.codexWaits(out, ConnectedSent, k.Why, k.Until)
	case k.Reason != "":
		return p.codexUnusable(out, role, k.Reason, k.Why, k.Said, k.Body)
	}
	return p.file(out, "", k.Filed, []byte(k.Body))
}

// sendCodex starts codex on a waiting place where every rule is met.
func (p *placeCall) sendCodex(out *ConnectedResult, st State, lane Lane, r ValidationRound, vi int) (*ConnectedResult, error) {
	v := r.Validators[vi]
	cfg := p.cr.Runners
	if cfg == nil || cfg.RouteFor(v.Role).Runner != runner.Codex {
		return p.codexReturned(out, v.Role, ConnectedWaiting, "your settings no longer route the "+v.Role+" to codex")
	}
	// Refused for the fence, the review goes to no one: the move ends here with
	// that reason, and nothing is written.
	if fl := cfg.Refused(runner.Codex); fl != nil {
		return nil, fencedRefusal(p.at.lane, "the "+v.Role+"'s codex review", fl)
	}
	refused := func(reason runner.Reason, why string) (*ConnectedResult, error) {
		return p.codexToHost(out, v.Role, ConnectedWaiting, reason, p.reason(why), "", "")
	}
	reviewer := codexOf(p.cr.Codex, cfg)
	profile, model, err := reviewer.Settings()
	if err != nil {
		return refused(runner.ReasonAbsent, err.Error())
	}
	out.Model = model
	was, why := p.codexRules(cfg, st, lane, v, model)
	if why != "" {
		return refused(runner.ReasonRefused, why)
	}
	p.applied = p.clean(was.applied())
	given, err := p.given(st, lane, r, v, was)
	if err != nil {
		return refused(runner.ReasonRefused, err.Error())
	}
	role := landreview.RoleCode
	if v.Role == RoleSecurity {
		role = landreview.RoleSecurity
	}
	screened, err := landreview.ScreenForCodex(p.ctx, given, role)
	if p.ctx.Err() != nil {
		return p.codexWaits(out, ConnectedWaiting, "the step was stopped before codex was started", nil)
	}
	if err != nil {
		return refused(runner.ReasonRefused, err.Error())
	}

	// What the launch comes to is signed with this request's own key, as a
	// connected reply is, so only this call's word is taken for it.
	public, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return refused(runner.ReasonFailed, "no key could be made to sign the answer with: "+err.Error())
	}
	replyKey := hex.EncodeToString(public)
	note := fmt.Sprintf("round %d: codex is about to be started on the %s's review", p.at.round, v.Role)
	if p.applied != "" {
		note += ", " + p.applied
	}
	p.once = true
	read := v.Connected.NotBefore
	var since *time.Time
	var sinceWhy string
	marked, err := p.mark(ConnectedWaiting, func(c *ConnectedPlace) {
		sentAt := p.o.now()
		since = nil
		if t := c.NotBefore; t != nil && sentAt.Before(*t) && (read == nil || !t.Equal(*read)) {
			since, sinceWhy = t, c.Why
			return
		}
		c.Model, c.Status, c.Why, c.SentAt, c.Kept = model, ConnectedSent, "", &sentAt, ""
		stale := sentAt.Add(codexStale(cfg, v.Role))
		c.StaleAt = &stale
		c.ReplyKey, c.NotBefore, c.Profile = replyKey, nil, profile
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	if since != nil {
		// Another step met the limit on this place as this one prepared.
		out.Model, out.Why, out.WaitingUntil = "", sinceWhy, since
		return out, nil
	}
	p.sentKey = replyKey

	// keep writes what the launch came to beside the return, with no lock. A
	// write that fails leaves it to this call alone to record.
	keep := func(k codexKept) codexKept {
		k.Head = r.HeadSHA
		_, _, _ = p.writeReply(k, replyKey, signer)
		return k
	}
	var judged *codexKept
	unmoved := func() error { return landreview.Unmoved(lane.Worktree, lane.Branch, r.HeadSHA) }
	reply, err := reviewer.Review(p.ctx, runner.CodexReview{
		Role: v.Role, Dir: lane.Worktree, Checkout: p.root, Prompt: screened.Prompt(), Timeout: landreview.CodexRunTimeout,
		Admit: func(listed []string) (string, error) {
			return landreview.AdmitCodexRepository(lane.Worktree, listed)
		},
		Still: func(named string) error {
			if err := p.codexSince(was, model, named); err != nil {
				return err
			}
			return unmoved()
		},
		Judge: func(reply runner.CodexReply) (bool, error) {
			compose := func(facts []string, answer string) string {
				return codexReturnBody(role, r.HeadSHA, given.Base, reply, screened, facts, answer)
			}
			worth := screened.JudgeCodex(reply, func(answer string) (bool, error) {
				word, err := parseVerdict(compose(nil, answer), reviewerVerdicts[v.Role], r.HeadSHA)
				return word.pass, err
			}, unmoved)
			body := compose(worth.Facts, worth.Answer)
			// theirs is what a fault says in words codex may have written.
			theirs := ""
			fault := worth.Fault
			if fault == nil && len(body) > maxReturnBytes {
				fault = fmt.Errorf("the return is over the %d bytes one may hold", maxReturnBytes)
			}
			if fault == nil {
				if _, err := parseVerdict(body, reviewerVerdicts[v.Role], r.HeadSHA); err != nil {
					fault, theirs = errors.New("it states no verdict the loop can record"), err.Error()
				}
			}
			k := keep(p.codexJudged(reply, worth, body, fault, theirs, codexFiled(model, reply)))
			judged = &k
			return worth.Declined, fault
		},
	})
	p.called = reply.Sent
	var stop *codexStop
	switch {
	case errors.As(err, &stop):
		if stop.gone {
			p.warned = append(p.warned, fmt.Sprintf("%s: codex was not started on the %s's review: %s", p.at.lane, v.Role, stop.why))
			return nil, nil
		}
		// Nothing was asked of any model, so the place names none.
		out.Model = ""
		if stop.home {
			return p.codexSettle(out, v.Role, keep(codexKept{Reason: runner.ReasonRefused, Why: p.reason(stop.why)}))
		}
		return p.codexSettle(out, v.Role, keep(codexKept{Waits: true, Until: stop.until, Why: p.reason(stop.why)}))
	case errors.Is(err, runner.ErrCodexStopped):
		why := "the step was stopped while codex ran: codex was ended and nothing it answered is kept"
		if reply.LeftRunning {
			why += "; " + runner.CodexLeftRunning
		}
		return p.codexSettle(out, v.Role, keep(codexKept{Reason: reasonInterrupted, Why: why}))
	case !reply.Sent && p.ctx.Err() != nil:
		return p.codexSettle(out, v.Role, keep(codexKept{Waits: true, Why: "the step was stopped before codex was started"}))
	case !reply.Sent:
		reason, why := runner.ReasonRefused, "codex was not started"
		var failed *runner.Failure
		if errors.As(err, &failed) {
			reason, why = failed.Reason, failed.Detail
		} else if err != nil {
			why = err.Error()
		}
		return p.codexSettle(out, v.Role, keep(codexKept{Reason: reason, Why: p.reason(why)}))
	case judged == nil:
		return p.codexSettle(out, v.Role, keep(codexKept{Reason: runner.ReasonFailed, Why: "codex's run left nothing abcd could judge"}))
	}
	return p.codexSettle(out, v.Role, *judged)
}

// codexJudged is what an answered launch came to: a wait, a review to file, or
// an answer that is none.
func (p *placeCall) codexJudged(reply runner.CodexReply, worth landreview.CodexWorth, body string, fault error, theirs, filed string) codexKept {
	if reply.Waits != "" {
		now := p.o.now()
		until := now.Add(codexRetry).UTC().Truncate(time.Second)
		// Codex's words move the time only within a bound. It names a whole
		// minute, rounded down, so that minute has to end first.
		if at := reply.ResetsAt; !at.IsZero() && !at.After(now.Add(codexResetBound)) {
			if ended := at.UTC().Truncate(time.Minute).Add(time.Minute); ended.After(now) {
				until = ended
			}
		}
		why := p.reason(reply.Waits)
		if reply.Said != "" {
			why += p.words("", reply.Said)
		}
		return codexKept{Waits: true, Until: &until, Why: why}
	}
	if fault == nil {
		return codexKept{Body: body, Filed: filed}
	}
	k := codexKept{Reason: runner.ReasonInvalid, Why: "codex's answer is no review: " + p.reason(fault.Error())}
	if theirs != "" {
		k.Said = p.words("", theirs)
	}
	switch {
	case worth.Declined:
		k.Reason, k.Why, k.Said = runner.ReasonRefused, "codex declined to make this review", ""
	case reply.Broke != "":
		k.Reason, k.Why, k.Said = runner.ReasonFailed, "codex's run broke", ""
		if reply.Said == "" {
			k.Why += ": " + p.reason(reply.Broke)
			break
		}
		if reply.LeftRunning {
			k.Why += "; " + runner.CodexLeftRunning
		}
		k.Said = p.words("", reply.Said)
	}
	if strings.TrimSpace(worth.Answer) != "" {
		k.Body = body[:min(len(body), maxReturnBytes)]
	}
	return k
}

// codexUnusable keeps body, the return an answer of codex's would have made,
// under a name and a first line that say it is no review, and gives the place
// to the host. body is "" where codex answered nothing.
func (p *placeCall) codexUnusable(out *ConnectedResult, role string, reason runner.Reason, why, said, body string) (*ConnectedResult, error) {
	kept := ""
	if body != "" {
		if rel, err := p.create("codex", ".unusable.md", []byte(landing.UnusableLabel+why+"\n\n"+body)); err == nil {
			kept = rel
		}
	}
	return p.codexToHost(out, role, ConnectedSent, reason, why, kept, said)
}

// codexReturnBody is the return the loop records of codex's answer: the head
// and who answered in abcd's words, then the answer.
func codexReturnBody(role, head, base string, reply runner.CodexReply, s *landreview.Screened, facts []string, answer string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Reviewed head: %s\n\n%s %s\n", head, ReviewerModelPrefix, reply.Model)
	fmt.Fprintf(&b, "Reviewer: codex runner, %s review\n", role)
	for _, line := range facts {
		b.WriteString(line + "\n")
	}
	if u := reply.Usage; u != nil {
		fmt.Fprintf(&b, "Tokens: %d prompt, %d answer and %d reasoning tokens\n", u.PromptTokens, u.CompletionTokens, u.ReasoningTokens)
	}
	fmt.Fprintf(&b, "Range: %s..%s\nRedacted spans: %d\n", base, head, s.Redacted())
	if m := s.MaskedIn(); m != "" {
		b.WriteString("Masked before sending, by place: " + m + "\n")
	}
	b.WriteString(landing.InPartLine(s.InPart()))
	b.WriteString("The reviewer saw only what it was sent, and was given no repository.\n\n")
	b.WriteString(strings.TrimSpace(answer))
	b.WriteString("\n")
	return b.String()
}

// codexFiled is what the record says of a filed Codex review.
func codexFiled(model string, reply runner.CodexReply) string {
	return fmt.Sprintf("model %s, codex %s; on the person's subscription, so nothing is booked", model, reply.Version)
}

// codexWaitEnds is said beside every time a wait for codex names.
const codexWaitEnds = "a change to codex's lists, route or profile, or to the repository's rule, ends the wait at once"

// codexWays is what a waiting codex place's line says moves it. busy says the
// run has other work a step does now, and then no time is given: the wait holds
// back the start of codex and nothing else.
func codexWays(runID string, until *time.Time, busy bool) string {
	step := "`abcd implement step --run " + runID + "`"
	switch {
	case until == nil:
		return "the next " + step + " asks again"
	case busy:
		return "the run has other work now, and a later " + step + " starts codex again"
	}
	return step + " starts codex again from " + until.UTC().Format(time.RFC3339) + "; until then take one " + heldEvery +
		", which starts no codex and keeps the lane's reservation; " + codexWaitEnds
}

// codexWaits leaves the place waiting with why, until until where codex is not
// to be started again before then. Tries that end the same way keep one entry
// in the record.
func (p *placeCall) codexWaits(out *ConnectedResult, from, why string, until *time.Time) (*ConnectedResult, error) {
	own, theirs := splitWords(why)
	// The newest time moves from try to try, so it stays out of abcd's own
	// words, which tell two tries apart: the entry carries it, beside when the
	// wait began.
	since := p.waitSince
	if since == nil {
		t := p.o.now().UTC().Truncate(time.Second)
		since = &t
	}
	note := fmt.Sprintf("round %d: the %s's %s has waited since %s: %s; `abcd implement step --run %s` asks again, at the time the run's state holds",
		p.at.round, out.Role, reviewCalled(out.Provider, out.Model, true), since.UTC().Format(time.RFC3339), own, p.runID) + theirs
	// The launch behind this wait may have run long since the step renewed the
	// lane's reservation, and the session is about to be told to come back
	// later: what is due is renewed in the same write.
	p.once, p.renew = true, true
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		next := until
		// A try that names no time clears none that is still ahead.
		if next == nil && c.NotBefore != nil && p.o.now().Before(*c.NotBefore) {
			next = c.NotBefore
		}
		c.Model, c.Status, c.Why, c.SentAt, c.StaleAt = out.Model, ConnectedWaiting, why, nil, nil
		c.ReplyKey, c.NotBefore, c.WaitingSince = "", next, since
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	out.Status, out.Why, out.WaitingUntil = ConnectedWaiting, why, until
	return out, nil
}

// noteOnce records e where the lane has no entry saying the same in abcd's own
// words; one that does is brought to e, so what happens again adds nothing.
func (st *State) noteOnce(e Entry) {
	own, _ := splitWords(e.Note)
	for i := len(st.Record) - 1; i >= 0; i-- {
		was := st.Record[i]
		if was.Lane != e.Lane || was.Stage != e.Stage {
			continue
		}
		if said, _ := splitWords(was.Note); said == own {
			st.Record[i] = e
			return
		}
	}
	st.Record = append(st.Record, e)
}

// codexReturned gives the place to the host where nothing refused codex: a
// setting no longer asks it, or a drive holds the lane.
func (p *placeCall) codexReturned(out *ConnectedResult, role, from, why string) (*ConnectedResult, error) {
	return p.codexToHost(out, role, from, runner.ReasonRefused, why, "", "")
}

// codexToHost gives the place to the host's reviewer with a fallback receipt,
// in one write. kept is where the answer is kept, "" for none, and said the
// marked part of what codex reported.
func (p *placeCall) codexToHost(out *ConnectedResult, role, from string, reason runner.Reason, why, kept, said string) (*ConnectedResult, error) {
	by := handedTo(p.cr.Runners, role)
	fb := runner.FallbackReceipt{Role: role, Asked: runner.Codex, Reason: reason, Detail: why, Ran: by, Place: p.at.ret}
	if kept != "" {
		why += "; the answer is kept at " + kept
	}
	why += said
	done := false
	err := p.save(func(_ *os.Root, st *State) (bool, error) {
		done = false
		li, vi, ok := p.at.find(st)
		if !ok {
			return false, nil
		}
		lane := st.Lanes[li]
		v := ownValidator(&lane, vi)
		if !p.mine(v.Connected, from) {
			return false, nil
		}
		place := *v.Connected
		place.Status, place.Why, place.Kept = ConnectedHost, why, kept
		place.SentAt, place.StaleAt, place.ReplyKey, place.NotBefore = nil, nil, "", nil
		place.Profile, place.WaitingSince = "", nil
		v.Connected = &place
		now := p.o.now()
		fb.At = now
		st.nameUnmade(lane.ID, unmadeReview{receipt: fb,
			note: fmt.Sprintf("round %d: the %s was routed to codex, which was %s (%s); %s runs it", p.at.round, role, reason, why, by)})
		st.Lanes[li] = lane
		st.UpdatedAt = now
		done = true
		return true, nil
	})
	if err != nil || !done {
		return nil, err
	}
	p.fell = &fb
	out.Status, out.Why = ConnectedHost, why
	return out, nil
}

// codexStarts are the roles codex is asked for in a run starting with o on
// review: those routed to it with a place the connected model does not take.
// nil where such a start asks codex nothing.
func codexStarts(repoRoot string, o Options, review ReviewSet) []string {
	routed := codexRouted(o.Runners, "")
	if routed == nil || o.driverIsSelf || drivenBy(o) || o.Trial {
		return nil
	}
	connected, _, err := oracle.LoadConnected(o.roots(repoRoot))
	if err != nil || connected != nil && !connected.Admitted {
		connected = nil
	}
	var asked []string
	st := State{Review: &review}
	for _, role := range reviewRoles {
		places := len(roundReviewers(st, role))
		if connected != nil && connectedRole(connected) == role {
			places--
		}
		if places > 0 && routed(role) != nil {
			asked = append(asked, role)
		}
	}
	return asked
}

// codexOf is the Codex reviewer maker makes of cfg, the one on this computer
// where maker is nil.
func codexOf(maker func(*runner.Config) *runner.CodexCLI, cfg *runner.Config) *runner.CodexCLI {
	if maker == nil {
		maker = runner.NewCodexReviewer
	}
	return maker(cfg)
}

// codexStartAsks are the roles codex is asked for in a run starting with o on
// review: those routed to it that no setting of the repository's own keeps at
// the host.
func codexStartAsks(repoRoot string, o Options, review ReviewSet) []string {
	roots := o.roots(repoRoot)
	return slices.DeleteFunc(codexStarts(repoRoot, o, review), func(role string) bool {
		home, _ := reviewsKeptHome(roots, role, defaultCommit(repoRoot))
		return home != ""
	})
}

// codexCannot says why codex cannot be used as things stand for a run
// starting with o that asks it: not installed, no profile or sign-in, or no
// passing probe log for the installed version, among the checks a launch makes.
// nil where the run asks it nothing, and where it can be used.
func codexCannot(repoRoot string, o Options, asked []string) error {
	if len(asked) == 0 {
		return nil
	}
	agent := asked[0]
	return codexOf(o.Codex, o.Runners).Usable(context.Background(), agent, repoRoot)
}

// codexStartNotes are what a run's start says of codex: that it cannot be used
// as things stand and why, that a drive or a trial asks it nothing, and that no
// reviewer opens the repository's files where that is so.
func codexStartNotes(repoRoot string, o Options, review ReviewSet) []string {
	routed := codexRouted(o.Runners, "")
	if routed == nil {
		return nil
	}
	var roles []string
	for _, role := range reviewRoles {
		if routed(role) != nil && len(roundReviewers(State{Review: &review}, role)) > 0 {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		return nil
	}
	named := "the " + strings.Join(roles, " and the ")
	verb := " is"
	if len(roles) > 1 {
		verb = " are"
	}
	switch {
	case o.driverIsSelf || drivenBy(o):
		return []string{named + verb + " routed to codex, and a drive asks codex nothing: the host's reviewers take those reviews, each named with its reason"}
	case o.Trial:
		return []string{named + verb + " routed to codex, and a model trial asks codex nothing: the host's reviewers take those reviews, each named with its reason"}
	}
	var notes []string
	cannot := codexCannot(repoRoot, o, codexStartAsks(repoRoot, o, review))
	if cannot != nil {
		why := cannot.Error()
		var failed *runner.Failure
		if errors.As(cannot, &failed) {
			why = failed.Detail
		}
		notes = append(notes, fsutil.RedactHome(named+verb+" routed to codex, and codex cannot be used as things stand: "+why+
			"; the host's reviewer takes such a review, and each is named with its reason"))
	}
	if codexReviewsAll(repoRoot, o, review, cannot == nil) {
		notes = append(notes, codexAllNote)
	}
	return notes
}

// codexReviewsAll reports whether no code or security reviewer's place of a run
// of review goes to a reviewer that opens the repository's files, codex among
// its reviewers: each goes to codex or the connected model, which are sent the
// change, or to a host's place that oracle.review sends RepoPrompt as text.
// usable says codex can be used; where it cannot, its places are the host's.
func codexReviewsAll(repoRoot string, o Options, review ReviewSet, usable bool) bool {
	if codexStarts(repoRoot, o, review) == nil {
		return false
	}
	roots := o.roots(repoRoot)
	connected, _, err := oracle.LoadConnected(roots)
	if err != nil || connected != nil && !connected.Admitted {
		connected = nil
	}
	routed := codexRouted(o.Runners, "")
	rv, err := oracle.LoadReview(roots)
	text := err == nil && rv.Route == oracle.ReviewRP && rv.RP != nil
	st := State{Review: &review}
	for _, role := range reviewRoles {
		places := len(roundReviewers(st, role))
		// A review the repository keeps with the host goes to neither.
		home, _ := reviewsKeptHome(roots, role, defaultCommit(repoRoot))
		if home == "" && connected != nil && connectedRole(connected) == role && places > 0 {
			places--
		}
		if home == "" && usable && routed(role) != nil && places > 0 {
			places--
		}
		if places > 0 && (!leftToHost(o.Runners.RouteFor(role).Runner) || !text) {
			return false
		}
	}
	return true
}

// codexStartRefusal refuses a run that routes a review to codex where one of
// the person's two lists does not admit it, before anything of the run is
// written: codex is another company, so oracle.bundled_context_providers has to
// list it, and runner.codex.repositories the repository. Found at the first
// review instead, the role would fall back with nobody there to set it right.
// The same is asked again before each launch.
func codexStartRefusal(repoRoot string, o Options, review ReviewSet) error {
	asked := codexStartAsks(repoRoot, o, review)
	if len(asked) == 0 {
		return nil
	}
	// A configuration that cannot be read is the step's to answer.
	api, err := oracle.LoadAPI(o.roots(repoRoot))
	if err != nil {
		return nil
	}
	var why, change []string
	// Every launch would refuse over it (codexRules), so the start does.
	if block, named := api.Provider(oracle.CodexReviewer); named {
		why = append(why, "a provider block is named codex, so the list cannot tell it from the Codex reviewer")
		change = append(change, "rename the block oracle.api."+oracle.CodexReviewer+" in "+fsutil.RedactHome(block.Origin)+
			", and every setting that names it")
	}
	if !slices.Contains(api.BundledContextProviders(), oracle.CodexReviewer) {
		why = append(why, "oracle.bundled_context_providers does not list codex")
		change = append(change, `add "`+oracle.CodexReviewer+`" to oracle.bundled_context_providers`)
	}
	_, err = landreview.AdmitCodexRepository(repoRoot, runner.NewCodexReviewer(o.Runners).Repositories())
	if err != nil {
		var r *landreview.Refusal
		said := err.Error()
		if errors.As(err, &r) {
			said = strings.TrimSuffix(r.Msg, "; nothing was sent")
		}
		why = append(why, said)
		change = append(change, "add each address git would fetch from or push to, to runner.codex.repositories")
	}
	if len(why) == 0 {
		return nil
	}
	roles := strings.Join(asked, " and the ")
	routes := "roles." + strings.Join(asked, ".runner and roles.") + ".runner"
	return refuse(StageReview, "", "", fsutil.RedactHome(fmt.Sprintf("the %s is routed to codex, and a build asks codex only where both of your lists admit it: %s",
		roles, strings.Join(why, "; and "))),
		fmt.Sprintf("%s, in %s, or set %s to %s; nothing was written", strings.Join(change, ", and "), layered.Config.MachineOrigin(), routes, runner.Host))
}

// codexAllNote says at a run's start what its reviewers do not see.
const codexAllNote = "the code and security reviews of this run go to codex, or another reviewer that is sent each change " +
	"and not the repository: no code or security reviewer of its lanes opens the repository's files, unless a review falls " +
	"back to an agent that reads them"

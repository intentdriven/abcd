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
// starts codex. Every other refusal, a declined review and a broken or unusable
// answer among them, gives the place to the host's reviewer with a fallback
// receipt. A drive and a trial ask codex nothing: they mark no place, and a
// drive gives one a session left to the host. Every review that goes to the host
// although its role is routed to codex has a fallback receipt, so it is counted.
//
// What a request was prepared under is asked again once codex's profile is held,
// ahead of the one start (codexSince), as a connected review asks as its request
// leaves (since). What the launch came to is written beside the return's path,
// signed as a connected reply is, before the run's lock is asked for, so a
// later step settles it and a busy lock loses nothing.

// codexRetry is how long a waiting codex place stands before codex is started
// on it again where codex names no reset time: the drain's own wait.
const codexRetry = drainWaitMinutes * time.Minute

// codexUnderSlot stands between the profile's slot being held and the asking
// again; a test stops a step there.
var codexUnderSlot = func() {}

// codexAsk is a role the step's settings route to codex.
type codexAsk struct {
	// model is the model the person set for codex, "" where it cannot be read:
	// the send then says why.
	model string
}

// codexRouted says which review roles cfg routes to codex, nil where it routes
// none.
func codexRouted(cfg *runner.Config) func(role string) *codexAsk {
	routed := func(role string) bool {
		return slices.Contains(reviewRoles, role) && cfg.RouteFor(role).Runner == runner.Codex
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
		return &codexAsk{model: model}
	}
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

// fillCodex takes a codex place as far as this call may, as fill does a
// connected one.
func (p *placeCall) fillCodex(out *ConnectedResult, st State, lane Lane, r ValidationRound, vi int, send bool) (*ConnectedResult, error) {
	v := r.Validators[vi]
	switch out.Status {
	case ConnectedSent:
		// An outcome a step kept and could not record is settled, whatever
		// holds this call.
		if k, ok := p.keptCodex(*v.Connected, r.HeadSHA); ok {
			p.sentKey = v.Connected.ReplyKey
			return p.codexSettle(out, v.Role, k)
		}
		at := v.Connected.SentAt
		if at != nil && p.o.now().Sub(*at) < codexStale(p.cr.Runners, v.Role) {
			out.Why = "codex was started on it at " + at.Format(time.RFC3339) + " and may still answer"
			return out, nil
		}
		return p.codexToHost(out, v.Role, ConnectedSent, reasonInterrupted,
			"the step that started codex stopped before it kept an answer", "", "")
	case ConnectedWaiting:
		if p.hostOnly {
			return p.codexReturned(out, v.Role, ConnectedWaiting, "a drive asks codex nothing, so the host's reviewer takes the place")
		}
		cfg := p.cr.Runners
		routed := cfg != nil && cfg.RouteFor(v.Role).Runner == runner.Codex
		// The allowance and the sign-in are the profile's, so one place's wait
		// is every codex place's of the run, and until it ends nothing is
		// started and nothing written.
		if until := st.codexWaitsUntil(p.o.now()); until != nil && routed {
			out.WaitingUntil = until
			if out.Why == "" {
				out.Why = "another Codex review of this run waits on the plan's allowance or the sign-in"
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

// codexWaitsUntil is the latest time ahead of now that an open codex place of
// st waits for, nil for none.
func (st State) codexWaitsUntil(now time.Time) *time.Time {
	var until *time.Time
	for _, at := range openConnectedPlaces(st) {
		li, vi, ok := at.find(&st)
		if !ok {
			continue
		}
		rounds := st.Lanes[li].Validation
		c := rounds[len(rounds)-1].Validators[vi].Connected
		if c.Codex && c.Status == ConnectedWaiting && c.NotBefore != nil && now.Before(*c.NotBefore) &&
			(until == nil || until.Before(*c.NotBefore)) {
			until = c.NotBefore
		}
	}
	return until
}

// codexRules asks for every rule v's codex review of lane is held to with
// model, and returns the list and cap in force; why says which does not hold.
// It is asked as the request is prepared and again as it is about to leave.
func (p *placeCall) codexRules(lane Lane, v ValidatorRun, model string) (was prepared, why string) {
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
	_, lane, r, vi, ours, err := p.stillOurs()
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
			said = strings.TrimSuffix(r.Msg, "; nothing was sent")
		}
		return changed(said + "; runner.codex.repositories changed")
	}
	now, why := p.codexRules(lane, v, model)
	switch {
	case why != "":
		return changed(why + "; that changed")
	case !reflect.DeepEqual(now.bundle, was.bundle):
		return changed(bundleMoved)
	}
	return nil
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
	refused := func(reason runner.Reason, why string) (*ConnectedResult, error) {
		return p.codexToHost(out, v.Role, ConnectedWaiting, reason, p.reason(why), "", "")
	}
	reviewer := codexOf(p.cr.Codex, cfg)
	_, model, err := reviewer.Settings()
	if err != nil {
		return refused(runner.ReasonAbsent, err.Error())
	}
	out.Model = model
	was, why := p.codexRules(lane, v, model)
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
	marked, err := p.mark(ConnectedWaiting, func(c *ConnectedPlace) {
		sentAt := p.o.now()
		c.Model, c.Status, c.Why, c.SentAt, c.Kept = model, ConnectedSent, "", &sentAt, ""
		c.ReplyKey, c.NotBefore = replyKey, nil
	}, note)
	if err != nil || !marked {
		return nil, err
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
		return p.codexSettle(out, v.Role, keep(codexKept{Waits: true, Why: p.reason(stop.why)}))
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
		until := now.Add(codexRetry)
		if reply.ResetsAt.After(now) {
			until = reply.ResetsAt.UTC().Truncate(time.Second)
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

// codexWays is what a waiting codex place's line says moves it.
func codexWays(runID string, until *time.Time) string {
	step := "`abcd implement step --run " + runID + "`"
	if until == nil {
		return "the next " + step + " asks again"
	}
	return "run " + step + " again at or after " + until.UTC().Format(time.RFC3339) + ", which starts codex again"
}

// codexWaits leaves the place waiting with why, until until where codex is not
// to be started again before then. Tries that end the same way keep one entry
// in the record.
func (p *placeCall) codexWaits(out *ConnectedResult, from, why string, until *time.Time) (*ConnectedResult, error) {
	own, theirs := splitWords(why)
	// The time moves from try to try, so it stays out of abcd's own words,
	// which tell two tries apart.
	note := fmt.Sprintf("round %d: the %s waits: %s; `abcd implement step --run %s` asks again, at the time the run's state holds",
		p.at.round, reviewCalled(out.Provider, out.Model, true), own, p.runID) + theirs
	p.once = true
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		c.Model, c.Status, c.Why, c.SentAt = out.Model, ConnectedWaiting, why, nil
		c.ReplyKey, c.NotBefore = "", until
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
	fb := runner.FallbackReceipt{Role: role, Asked: runner.Codex, Reason: reason, Detail: why, Ran: runner.Host}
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
		place.SentAt, place.ReplyKey, place.NotBefore = nil, "", nil
		v.Connected = &place
		now := p.o.now()
		fb.At = now
		st.Fallbacks = append(st.Fallbacks, fb)
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: StageFallback,
			Note: fmt.Sprintf("round %d: the %s was routed to codex, which was %s (%s); %s runs it", p.at.round, role, reason, why, runner.Host)})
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

// nameUnasked records a review res hands to the host although its role is
// routed to codex and codex was never asked for the place, so that a count of
// the reviews made elsewhere misses none. A place codex was given and lost has
// its receipt already.
func nameUnasked(repoRoot, runID string, res *StepResult, o Options, cfg *runner.Config) error {
	if cfg == nil || !res.handed || res.Awaiting == nil {
		return nil
	}
	aw := *res.Awaiting
	if !slices.Contains(reviewRoles, aw.Role) || cfg.RouteFor(aw.Role).Runner != runner.Codex {
		return nil
	}
	var named *runner.FallbackReceipt
	err := saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
		named = nil
		round, another := 0, false
		for _, l := range st.Lanes {
			if l.ID != res.Lane || len(l.Validation) == 0 {
				continue
			}
			r := l.Validation[len(l.Validation)-1]
			for i, v := range r.Validators {
				if v.Return != aw.Receipt {
					continue
				}
				if v.Connected != nil {
					return false, nil
				}
				round, another = r.Round, codexHasOther(r.Validators, i)
			}
		}
		why := "codex was not asked for this place"
		switch {
		case st.autoPlanning():
			why = "an auto-plan run's reviews stay with the host"
		case o.driverIsSelf || drivenBy(o):
			why = "a drive asks codex nothing"
		case st.Trial:
			why = "a model trial asks codex nothing"
		case another:
			why = "codex takes one place of a role in a round, and this is another"
		}
		note := fmt.Sprintf("round %d: the %s was routed to codex, which was not asked (%s); %s runs it, its return at %s",
			round, aw.Role, why, runner.Host, aw.Receipt)
		if slices.ContainsFunc(st.Record, func(e Entry) bool { return e.Lane == res.Lane && e.Note == note }) {
			return false, nil
		}
		now := o.now()
		fb := runner.FallbackReceipt{At: now, Role: aw.Role, Asked: runner.Codex, Reason: runner.ReasonRefused, Detail: why, Ran: runner.Host}
		st.Fallbacks = append(st.Fallbacks, fb)
		st.Record = append(st.Record, Entry{At: now, Lane: res.Lane, Stage: StageFallback, Note: note})
		st.UpdatedAt = now
		named = &fb
		return true, nil
	})
	if err == nil && named != nil && res.Fallback == nil {
		res.Fallback = named
		res.Next = joinNext(res.Next, fmt.Sprintf("the %s is routed to codex, which was not asked: %s", named.Role, named.Detail))
	}
	return err
}

// codexStarts are the roles codex is asked for in a run starting with o on
// review: those routed to it with a place the connected model does not take.
// nil where such a start asks codex nothing.
func codexStarts(repoRoot string, o Options, review ReviewSet) []string {
	routed := codexRouted(o.Runners)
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
	routed := codexRouted(o.Runners)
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
	routed := codexRouted(o.Runners)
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

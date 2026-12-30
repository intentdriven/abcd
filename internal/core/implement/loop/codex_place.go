package loop

import (
	"errors"
	"fmt"
	"os"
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
// leaves the place waiting and is never answered by another reviewer. Every
// other refusal, a declined review and a broken or unusable answer among them,
// gives the place to the host's reviewer with a fallback receipt. A drive asks
// codex nothing: it marks no place, and gives one a session left to the host.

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
		at := v.Connected.SentAt
		if at != nil && p.o.now().Sub(*at) < codexStale(p.cr.Runners, v.Role) {
			out.Why = "codex was started on it at " + at.Format(time.RFC3339) + " and may still answer"
			return out, nil
		}
		return p.codexToHost(out, v.Role, ConnectedSent, reasonInterrupted,
			"the step that started codex stopped before it filed an answer", "", "")
	case ConnectedWaiting:
		if p.hostOnly {
			return p.codexReturned(out, ConnectedWaiting, "a drive asks codex nothing, so the host's reviewer takes the place")
		}
		if !send {
			return out, nil
		}
	default:
		return out, nil
	}
	return p.sendCodex(out, st, lane, r, vi)
}

// sendCodex starts codex on a waiting place where every rule is met.
func (p *placeCall) sendCodex(out *ConnectedResult, st State, lane Lane, r ValidationRound, vi int) (*ConnectedResult, error) {
	v := r.Validators[vi]
	cfg := p.cr.Runners
	if cfg == nil || cfg.RouteFor(v.Role).Runner != runner.Codex {
		return p.codexReturned(out, ConnectedWaiting, "your settings no longer route the "+v.Role+" to codex")
	}
	refused := func(reason runner.Reason, why string) (*ConnectedResult, error) {
		return p.codexToHost(out, v.Role, ConnectedWaiting, reason, p.reason(why), "", "")
	}
	home, homeErr := reviewsKeptHome(p.cr.Roots, v.Role, diffBase(lane))
	if home != "" {
		return refused(runner.ReasonRefused, home)
	}
	if homeErr != nil {
		return refused(runner.ReasonRefused, homeErr.Error())
	}
	reviewerOf := p.cr.Codex
	if reviewerOf == nil {
		reviewerOf = runner.NewCodexReviewer
	}
	reviewer := reviewerOf(cfg)
	_, model, err := reviewer.Settings()
	if err != nil {
		return refused(runner.ReasonAbsent, err.Error())
	}
	out.Model = model
	if !matrix.KnownModel(model) || !differsFromAll(v.WriterModels, model) {
		return refused(runner.ReasonRefused, fmt.Sprintf("codex's model %s cannot be shown to be another than every model that wrote the change (%s)",
			spannedModel(model), writersPhrase(v.WriterModels)))
	}
	api, err := oracle.LoadAPI(p.cr.Roots)
	if err != nil {
		return refused(runner.ReasonRefused, err.Error())
	}
	if _, named := api.Provider(oracle.CodexReviewer); named {
		return refused(runner.ReasonRefused, "a provider block is named codex, so the list cannot tell it from the Codex reviewer; rename the block")
	}
	if !slices.Contains(api.BundledContextProviders(), oracle.CodexReviewer) {
		return refused(runner.ReasonRefused, "codex is another company receiving the change and is not listed as one it may go to: add "+
			oracle.CodexReviewer+" to oracle.bundled_context_providers, in "+layered.Config.MachineOrigin())
	}
	// Codex is always another company's: the person's list and cap hold.
	bundle, err := p.bundleFor(v.Role, diffBase(lane))
	if err != nil {
		return refused(runner.ReasonRefused, err.Error())
	}
	was := prepared{bundle: &bundle, base: diffBase(lane)}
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
		return p.codexWaits(out, ConnectedWaiting, "the step was stopped before codex was started")
	}
	if err != nil {
		return refused(runner.ReasonRefused, err.Error())
	}

	note := fmt.Sprintf("round %d: codex is about to be started on the %s's review", p.at.round, v.Role)
	if p.applied != "" {
		note += ", " + p.applied
	}
	marked, err := p.mark(ConnectedWaiting, func(c *ConnectedPlace) {
		sentAt := p.o.now()
		c.Model, c.Status, c.Why, c.SentAt, c.Kept = model, ConnectedSent, "", &sentAt, ""
	}, note)
	if err != nil || !marked {
		return nil, err
	}

	var worth landreview.CodexWorth
	var body string
	var fault error
	// theirs is what a fault says in words codex may have written.
	var theirs string
	unmoved := func() error { return landreview.Unmoved(lane.Worktree, lane.Branch, r.HeadSHA) }
	reply, err := reviewer.Review(p.ctx, runner.CodexReview{
		Role: v.Role, Dir: lane.Worktree, Checkout: p.root, Prompt: screened.Prompt(), Timeout: landreview.CodexRunTimeout,
		Admit: func(listed []string) (string, error) {
			return landreview.AdmitCodexRepository(lane.Worktree, listed)
		},
		Still: unmoved,
		Judge: func(reply runner.CodexReply) (bool, error) {
			compose := func(facts []string, answer string) string {
				return codexReturnBody(role, r.HeadSHA, given.Base, reply, screened, facts, answer)
			}
			worth = screened.JudgeCodex(reply, func(answer string) (bool, error) {
				word, err := parseVerdict(compose(nil, answer), reviewerVerdicts[v.Role], r.HeadSHA)
				return word.pass, err
			}, unmoved)
			body = compose(worth.Facts, worth.Answer)
			fault = worth.Fault
			if fault == nil && len(body) > maxReturnBytes {
				fault = fmt.Errorf("the return is over the %d bytes one may hold", maxReturnBytes)
			}
			if fault == nil {
				if _, err := parseVerdict(body, reviewerVerdicts[v.Role], r.HeadSHA); err != nil {
					fault, theirs = errors.New("it states no verdict the loop can record"), err.Error()
				}
			}
			return worth.Declined, fault
		},
	})
	p.called = reply.Sent
	switch {
	case errors.Is(err, runner.ErrCodexStopped):
		why := "the step was stopped while codex ran: codex was ended and nothing it answered is kept"
		if reply.LeftRunning {
			why += "; " + runner.CodexLeftRunning
		}
		return p.codexToHost(out, v.Role, ConnectedSent, reasonInterrupted, why, "", "")
	case !reply.Sent && p.ctx.Err() != nil:
		return p.codexWaits(out, ConnectedSent, "the step was stopped before codex was started")
	case !reply.Sent:
		reason, why := runner.ReasonRefused, "codex was not started"
		var failed *runner.Failure
		if errors.As(err, &failed) {
			reason, why = failed.Reason, failed.Detail
		} else if err != nil {
			why = err.Error()
		}
		return p.codexToHost(out, v.Role, ConnectedSent, reason, p.reason(why), "", "")
	case reply.Waits != "":
		why := p.reason(reply.Waits)
		if reply.Said != "" {
			why += p.words("", reply.Said)
		}
		return p.codexWaits(out, ConnectedSent, why)
	case fault == nil:
		return p.file(out, "", codexFiled(model, reply), []byte(body))
	}
	reason, why := runner.ReasonInvalid, "codex's answer is no review: "+p.reason(fault.Error())
	said := ""
	if theirs != "" {
		said = p.words("", theirs)
	}
	switch {
	case worth.Declined:
		reason, why, said = runner.ReasonRefused, "codex declined to make this review", ""
	case reply.Broke != "":
		reason, why, said = runner.ReasonFailed, "codex's run broke", ""
		if reply.Said == "" {
			why += ": " + p.reason(reply.Broke)
			break
		}
		if reply.LeftRunning {
			why += "; " + runner.CodexLeftRunning
		}
		said = p.words("", reply.Said)
	}
	if strings.TrimSpace(worth.Answer) == "" {
		body = ""
	}
	return p.codexUnusable(out, reason, why, said, body)
}

// codexUnusable keeps body, the return an answer of codex's would have made,
// under a name and a first line that say it is no review, and gives the place
// to the host. body is "" where codex answered nothing.
func (p *placeCall) codexUnusable(out *ConnectedResult, reason runner.Reason, why, said, body string) (*ConnectedResult, error) {
	kept := ""
	if body != "" {
		if rel, err := p.create("codex", ".unusable.md", []byte(landing.UnusableLabel+why+"\n\n"+body)); err == nil {
			kept = rel
		}
	}
	return p.codexToHost(out, out.Role, ConnectedSent, reason, why, kept, said)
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

// codexWaits leaves the place waiting with why.
func (p *placeCall) codexWaits(out *ConnectedResult, from, why string) (*ConnectedResult, error) {
	note := fmt.Sprintf("round %d: the %s waits: %s; %s", p.at.round, reviewCalled(out.Provider, out.Model, true), why,
		connectedWays(p.runID, p.at.lane, ConnectedWaiting, false))
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		c.Model, c.Status, c.Why, c.SentAt = out.Model, ConnectedWaiting, why, nil
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	out.Status, out.Why = ConnectedWaiting, why
	return out, nil
}

// codexReturned gives the place to the host where nothing refused codex: a
// setting no longer asks it, or a drive holds the lane.
func (p *placeCall) codexReturned(out *ConnectedResult, from, why string) (*ConnectedResult, error) {
	note := fmt.Sprintf("round %d: codex is not asked, and the host's reviewer takes the place: %s", p.at.round, why)
	marked, err := p.mark(from, func(c *ConnectedPlace) {
		c.Status, c.Why, c.SentAt = ConnectedHost, why, nil
	}, note)
	if err != nil || !marked {
		return nil, err
	}
	out.Status, out.Why = ConnectedHost, why
	return out, nil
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
		if v.Connected.Status != from {
			return false, nil
		}
		place := *v.Connected
		place.Status, place.Why, place.Kept = ConnectedHost, why, kept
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
	out.Status, out.Why = ConnectedHost, why
	return out, nil
}

// codexStarts are the roles codex is asked for in a run starting with o on
// review, and how many places of the two review roles go to neither codex nor
// the connected model. asked is nil where such a start asks codex nothing.
func codexStarts(repoRoot string, o Options, review ReviewSet) (asked []string, others int) {
	routed := codexRouted(o.Runners)
	if routed == nil || o.driverIsSelf || drivenBy(o) || o.Trial {
		return nil, 0
	}
	connected, _, err := oracle.LoadConnected(o.roots(repoRoot))
	if err != nil || connected != nil && !connected.Admitted {
		connected = nil
	}
	st := State{Review: &review}
	for _, role := range reviewRoles {
		places := len(roundReviewers(st, role))
		if connected != nil && connectedRole(connected) == role {
			places--
		}
		if places > 0 && routed(role) != nil {
			asked = append(asked, role)
			places--
		}
		others += places
	}
	return asked, others
}

// codexReviewsAll reports whether every code and security reviewer's place of a
// run of review goes to codex or the connected model, codex among them.
func codexReviewsAll(repoRoot string, o Options, review ReviewSet) bool {
	asked, others := codexStarts(repoRoot, o, review)
	return asked != nil && others == 0
}

// codexStartRefusal refuses a run that routes a review to codex where one of
// the person's two lists does not admit it, before anything of the run is
// written: codex is another company, so oracle.bundled_context_providers has to
// list it, and runner.codex.repositories the repository. Found at the first
// review instead, the role would fall back with nobody there to set it right.
// The same is asked again before each launch.
func codexStartRefusal(repoRoot string, o Options, review ReviewSet) error {
	asked, _ := codexStarts(repoRoot, o, review)
	roots := o.roots(repoRoot)
	asked = slices.DeleteFunc(asked, func(role string) bool {
		home, _ := reviewsKeptHome(roots, role, defaultCommit(repoRoot))
		return home != ""
	})
	if len(asked) == 0 {
		return nil
	}
	// A configuration that cannot be read is the step's to answer.
	api, err := oracle.LoadAPI(roots)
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
const codexAllNote = "the code and security reviews of this run go to codex, or the connected model, which are sent each change " +
	"and not the repository: no code or security reviewer of its lanes opens the repository's files, unless a review falls " +
	"back to the host's reviewer"

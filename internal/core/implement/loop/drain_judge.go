package loop

// drain_judge.go is the drain's judge routed to a runner (spc-2610161044461448
// step 14; iss-2610161015422306; dcn-2610161040390001). The judgement over an
// issue's remedy is a role, drain-judge, on the same routing the build roles
// take (roles.drain-judge.runner, the person's own layer alone): routed to a
// runner, the move that writes the host's request also hands the runner a
// brief of its own, takes its answer under the same validation a host's
// answer passes, and goes on as `--judgement` would have, so no person writes
// the answer. The routed answer carries no digest: abcd computes the digest
// of the remedy it showed, and the move that asked is the move that takes it,
// so the remedy cannot have been rewritten in between.
//
// A runner that is absent, refuses, fails, answers unparsably or writes an
// answer the validation refuses is a fallback, recorded in the drain's state
// (JudgeFallbacks, the latest maxJudgeFallbacks kept), and the host's
// request, written beside it, stands, as it does with no route; the runner is
// started once per request (DrainJudging.RoutedAsked), so a poll while the
// host's request stands starts no runner and records no receipt; a rate limit or any other failure leaves the request
// standing too, with the reason in the move's next step. The judge never
// stops the drain.
//
// The runner is started under the drain's lock, so another `abcd drain` in
// this checkout backs off while it judges; the run is bounded by
// drainJudgeTimeout, a small part of the reservation's lease the drain took
// to ask it, and by the drain's own context (DrainOptions.Context): a drain
// interrupted or terminated while its judge runs kills the runner's process
// group before the move returns, records no fallback for the stop, and
// refuses the move saying so, so the judge is asked again by the next move.
//
// The judge runs in a directory of its own (judgeDir): a new private
// directory outside every working tree, holding the brief and, once it
// answers, its answer, and removed when the move has read it. The judge may
// read only that directory and write only its answer file there, and is
// refused reading or writing anywhere in the checkout (drainJudgeGrants); the
// checkout is otherwise named to the runner only as the place whose programs
// are never run: the answer steers an unattended lane, and the brief quotes a
// record a stranger may have written, so the judge decides from the brief
// alone and can change nothing the drain or a peer relies on.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// RoleDrainJudge is the drain's judge, the role roles.drain-judge.runner
// routes.
const RoleDrainJudge = "drain-judge"

// drainJudgeBriefName is the brief the routed judge follows, and
// drainJudgeAnswerName where it writes its answer, each in the judge's own
// directory (judgeDir): apart from the host's, so an answer a runner left can
// never be taken for the host's.
const (
	drainJudgeBriefName  = "drain-judgement.md"
	drainJudgeAnswerName = "drain-judgement.json"
)

// maxJudgeFallbacks bounds the fallback receipts a drain's state keeps, the
// latest last: each request is asked of the runner once, so the receipts
// grow with the issues a drain judges, and past the bound the oldest go.
const maxJudgeFallbacks = 32

// drainJudgeTimeout bounds one routed judgement when the caller names none:
// one question over one record, read and answered, well inside the lease of
// the reservation the drain took to ask it.
const drainJudgeTimeout = 15 * time.Minute

// drainJudgeGrants are the tools the routed judge is granted and refused,
// built from its own directory dir and the checkout: it may read only dir and
// write only its answer file there, and it is refused both reading and
// writing anywhere in the checkout. Each rule names its real absolute path in
// the harness's permission-rule form (`//` anchors at the filesystem root),
// and a grant matches only where the path asked and the file it resolves to
// both match, so dir is named by its real path (judgeDir). A harness that
// edits files judges a write against the Edit rules, so the answer's grant is
// Edit's; under dontAsk anything no grant names is refused, not asked, and a
// refusal is judged before any grant.
func drainJudgeGrants(dir, checkout string) (granted, denied []string) {
	granted = []string{"Read(" + absPathRule(dir) + "/**)", "Edit(" + absPathRule(filepath.Join(dir, drainJudgeAnswerName)) + ")"}
	c := absPathRule(checkout)
	denied = []string{"Read(" + c + "/**)", "Edit(" + c + "/**)"}
	return granted, denied
}

// absPathRule is the absolute path p as a permission rule names it: `//`
// before the path, and every character the rule's pattern syntax (gitignore's)
// reads as a wildcard or an escape escaped, so the rule matches p alone.
func absPathRule(p string) string {
	var b strings.Builder
	b.WriteString("/")
	for _, r := range filepath.ToSlash(p) {
		if strings.ContainsRune(`\*?[]`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// RoutedJudgementAnswer is the routed judge's answer, read strictly: the
// host's shape less the digest, which abcd computes itself.
type RoutedJudgementAnswer struct {
	SchemaVersion int      `json:"schema_version"`
	Issue         string   `json:"issue"`
	Answer        string   `json:"answer"`
	Kind          string   `json:"kind,omitempty"`
	Reason        string   `json:"reason"`
	Wordings      []string `json:"wordings,omitempty"`
}

// judgeRouted reports whether the drain's judge is routed to a runner this
// call can start: a runner configuration naming one for the role, and a
// store for its transcript.
func judgeRouted(o Options, d DrainOptions) bool {
	return o.Runners != nil && d.Transcripts != nil && o.Runners.RouteFor(RoleDrainJudge).Runner != runner.Host
}

// markFencedEnd marks the request st awaits over issue as a fenced judge's,
// or takes the mark off.
func markFencedEnd(st *DrainState, issue string, ended bool) {
	if j := st.Judging; j != nil && j.Issue == issue {
		j.FencedEnd = ended
	}
}

// fencedJudge reports whether the drain's judge is fenced and routed to a
// runner, which is when a request marked as its own stays with it: a run
// without the fence, or with the judge routed to the host, is the person's own
// choice of who reads the request.
func fencedJudge(o Options) bool {
	return o.Runners != nil && o.Runners.Fenced() && o.Runners.RouteFor(RoleDrainJudge).Runner != runner.Host
}

// drainJudgeFailedRel lists the failures of a fenced judge's own, one line of
// issue and remedy digest each. It is a file beside the state for the reason
// drainFencedJudgeRel is, and because a first move that is refused saves no
// state. It is removed as the drain ends.
const drainJudgeFailedRel = RunRelDir + "/drain-judge-failed"

// judgeFailureLimit is how many failures of its own over one issue and remedy
// a fenced judge is given before the drain passes the issue over, and
// maxJudgeFailedBytes bounds the file that counts them.
const (
	judgeFailureLimit   = 2
	maxJudgeFailedBytes = 64 << 10
)

// judgeGaveUp ends a call to the fenced judge over an issue it has now failed
// judgeFailureLimit times: the move passes the issue over and takes the next.
type judgeGaveUp struct{ issue string }

func (e *judgeGaveUp) Error() string {
	return "the drain judge failed over " + e.issue + " as often as it is given"
}

// judgeGaveUpPassed is the pass-over of an issue the fenced judge failed over.
func judgeGaveUpPassed(id string) Excluded {
	return Excluded{ID: id, Check: CheckNeedsPerson, Reason: "its judge, fenced, failed twice over this remedy, so this drain passes it over; " +
		"it is asked again once its remedy is rewritten, or by the next drain"}
}

// readJudgeFailures is the failure list's lines, none when there is no file.
func readJudgeFailures(root *os.Root) ([]string, error) {
	data, err := localtier.ReadInRoot(root, drainJudgeFailedRel, maxJudgeFailedBytes)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if rf := tierRefusal(StageDrain, "", err); rf != nil {
		return nil, rf
	}
	if err != nil {
		return nil, refuse(StageDrain, "", "", fmt.Sprintf("%s cannot be read: %v", drainJudgeFailedRel, err),
			"the drain writes a regular file there; remove "+drainJudgeFailedRel)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n"), nil
}

// judgeFailures is how often the fenced judge has failed of its own over
// issue's remedy of this digest.
func judgeFailures(repoRoot, issue, digest string) (int, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return 0, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	lines, err := readJudgeFailures(root)
	n := 0
	for _, l := range lines {
		if l == issue+" "+digest {
			n++
		}
	}
	return n, err
}

// recordJudgeFailure adds one failure to the list and returns how many it now
// holds over issue and digest. Past the file's bound the oldest lines go.
func recordJudgeFailure(repoRoot, issue, digest string) (int, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return 0, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	lines, err := readJudgeFailures(root)
	if err != nil {
		return 0, err
	}
	lines = append(lines, issue+" "+digest)
	body := strings.Join(lines, "\n") + "\n"
	for len(body) > maxJudgeFailedBytes && len(lines) > 1 {
		lines = lines[1:]
		body = strings.Join(lines, "\n") + "\n"
	}
	if err := fsutil.WriteFileAtomicInRoot(root, drainJudgeFailedRel, []byte(body), filePerm); err != nil {
		return 0, fmt.Errorf("writing %s: %w", drainJudgeFailedRel, err)
	}
	n := 0
	for _, l := range lines {
		if l == issue+" "+digest {
			n++
		}
	}
	return n, nil
}

// routedJudgement asks the routed judge for the judgement j over iss and
// returns the judgement it answered, taken as a host's answer would be under
// plan. With no route it returns nil and asks nothing. When the runner did not
// answer, it returns nil with the clause the move's next step adds, and the
// host's request stands; each fallback receipt is kept in st. started reports
// whether the runner was dispatched, so a request is marked as asked of it
// (DrainJudging.RoutedAsked) only once it was: a judge that never started, its
// directory not made or its request refused before any launch, is asked again
// by the next move.
func routedJudgement(repoRoot string, iss capture.Issue, v capture.DrainVerdict, j DrainJudging, plan capture.DrainPlan,
	st *DrainState, o Options, d DrainOptions, now time.Time) (taken *DrainJudgement, clause string, started bool, err error) {
	if !judgeRouted(o, d) {
		return nil, "", false, nil
	}
	ctx := d.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return nil, "", false, judgeStopped(iss.ID)
	}
	// Refused for the fence, or not judged by a judge that may have started
	// where the run is fenced, the judgement goes to no one: the move ends, and
	// the request is not marked as asked.
	const judge = "the drain judge"
	fenced := o.Runners.Fenced()
	// stood is a mark an earlier fenced judge left on this request.
	stood := st.Judging != nil && st.Judging.Issue == iss.ID && st.Judging.FencedEnd
	// never is a judge that was not started, for why: a request marked before
	// stays the judge's and the move ends, and any other is the host's, no
	// judge having read it.
	never := func(why string) error {
		if stood {
			return refuse("fence", "", "", judge+" was not started for "+iss.ID+" ("+why+
				"), and a fenced judge had its request before, so it goes to no one",
				"mend that, then run `abcd drain` again, which asks the judge again")
		}
		markFencedEnd(st, iss.ID, false)
		return nil
	}
	notStarted := func(err error) (string, error) {
		why := termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		if rf := never(why); rf != nil {
			return "", rf
		}
		return "the drain judge was not started for " + iss.ID + " (" + why + "), so the request is the host's", nil
	}
	if fl := o.Runners.Refused(o.Runners.RouteFor(RoleDrainJudge).Runner); fl != nil {
		markFencedEnd(st, iss.ID, true)
		return nil, "", false, fencedRefusal("", judge, fl)
	}
	dir, remove, err := judgeDir(o.Runners, repoRoot)
	if err != nil {
		if o.Runners.Fenced() {
			markFencedEnd(st, iss.ID, true)
			return nil, "", false, refuse(StageDrain, "", "", judge+"'s own directory could not be made: "+
				termsafe.Sanitize(fsutil.RedactHome(err.Error())), "mend that, then run `abcd drain` again")
		}
		clause, rf := notStarted(err)
		return nil, clause, false, rf
	}
	defer remove()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, "", false, fmt.Errorf("opening the drain judge's directory: %w", err)
	}
	defer root.Close()
	routed := j
	routed.Request, routed.Answer = filepath.Join(dir, drainJudgeBriefName), filepath.Join(dir, drainJudgeAnswerName)
	if err := fsutil.WriteFileAtomicInRoot(root, drainJudgeBriefName, []byte(judgementRequest(iss, v, routed, true)), filePerm); err != nil {
		return nil, "", false, fmt.Errorf("writing the drain judge's brief: %w", err)
	}
	timeout := d.JudgeTimeout
	if timeout == 0 {
		timeout = drainJudgeTimeout
	}
	// The runner runs in the judge's directory, may read only that and write
	// only its answer, and is refused the checkout, which is named otherwise
	// only as the place whose programs are never run.
	granted, denied := drainJudgeGrants(dir, fsutil.RealExistingPath(filepath.Clean(repoRoot)))
	req := runner.Request{
		Role:      RoleDrainJudge,
		Brief:     routed.Request,
		Receipt:   routed.Answer,
		Dir:       dir,
		Checkout:  filepath.Clean(repoRoot),
		Tools:     granted,
		Denied:    denied,
		SessionID: fmt.Sprintf("%s-%s-%d", RoleDrainJudge, iss.ID, now.Unix()),
		Timeout:   timeout,
		Work:      runner.LaunchWork{Run: "drain-" + st.StartedAt.UTC().Format("060102150405"), Lane: iss.ID, Await: RoleDrainJudge},
	}
	// A request no runner may be started with (a path its grants cannot
	// carry) starts nothing, and is no request asked of the runner.
	if err := req.Check(); err != nil {
		clause, rf := notStarted(err)
		return nil, clause, false, rf
	}
	dsp := &runner.Dispatcher{
		Config:      o.Runners,
		HostSession: true,
		Transcripts: d.Transcripts,
		Validate: func(_ string, _ runner.Request, _ runner.Answer) error {
			out, err := readRoutedAnswer(root, j, plan, now)
			if err != nil {
				return err
			}
			taken = &out
			return nil
		},
		Record: func(fb runner.FallbackReceipt) error {
			// A runner stopped with the drain is no fallback: the
			// move refuses below, and the next one asks again.
			if ctx.Err() == nil {
				keepJudgeFallback(st, fb)
			}
			return nil
		},
		Now: func() time.Time { return now },
	}
	// Marked, on disk, before a fenced judge starts, so a move that ends by
	// any path, a process killed outright included, leaves the request its own.
	if fenced {
		markFencedEnd(st, iss.ID, true)
		if err := writeFencedMark(repoRoot, j); err != nil {
			return nil, "", false, err
		}
	}
	o.startingJudge(iss.ID)
	out, err := dsp.Dispatch(ctx, req)
	if ctx.Err() != nil {
		return nil, "", true, judgeStopped(iss.ID)
	}
	// Where the run is fenced, a judge that may have started and gave no
	// judgement hands its request on to no one.
	failure := out.Failure
	errors.As(err, &failure)
	ends := fenced && taken == nil && (failure == nil || failure.NotRun() != runner.NotRunUnstarted)
	if ends {
		out.Handoff = false
		if n := len(st.JudgeFallbacks); out.Fallback != nil && n > 0 {
			st.JudgeFallbacks[n-1].Ran = "none"
		}
	}
	o.failedLaunch(RoleDrainJudge, err, out.Failure)
	noteJudgeOutcome(d, out, err, taken)
	o.judgeEnded(iss.ID, judgeSaid(iss.ID, out, err, taken))
	var refused *runner.Failure
	if errors.As(err, &refused) && refused.Reason == runner.ReasonFenced {
		return nil, "", false, fencedRefusal("", judge, refused)
	}
	gave := func() string {
		switch {
		case err != nil:
			return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		case failure != nil:
			return termsafe.Sanitize(fsutil.RedactHome(failure.Error()))
		}
		return "it handed no answer back"
	}
	if ends {
		said := judge + " did not judge " + iss.ID + " (" + gave() + "), and this run is fenced, so its request goes to no one"
		// A usage limit, a login, a provider or anything else apart from the
		// judge ends the move and counts against no issue.
		own := err == nil && failure == nil ||
			failure != nil && failure.NotRun() == "" && failure.Reason != runner.ReasonRateLimited
		if !own {
			return nil, "", false, refuse("fence", "", "", said, "mend that, then run `abcd drain` again, which asks the judge again")
		}
		n, err := recordJudgeFailure(repoRoot, iss.ID, j.RemedySHA256)
		if err != nil {
			return nil, "", false, err
		}
		if n >= judgeFailureLimit {
			return nil, "", false, &judgeGaveUp{issue: iss.ID}
		}
		return nil, "", false, refuse("fence", "", "", said+"; one more failure of the judge's own over this remedy passes the issue over",
			"run `abcd drain` again, which asks the judge again, or leave the issue out with `abcd drain --skip "+
				iss.ID+" --reason <why>`")
	}
	// A fenced run's judge that reaches here with no judgement never started.
	// One that answered keeps its mark until the answer is taken.
	if fenced && taken == nil {
		if rf := never(gave()); rf != nil {
			return nil, "", false, rf
		}
	}
	switch {
	case err != nil:
		return nil, "the drain judge's runner did not judge " + iss.ID + " (" + termsafe.Sanitize(fsutil.RedactHome(err.Error())) +
			"), so the request is the host's", true, nil
	case out.Handoff:
		listWithHost(ctx, o.Runners, RoleDrainJudge, filepath.Clean(repoRoot), req.Work)
		why := "it handed the role back"
		if fb := out.Fallback; fb != nil {
			why = fmt.Sprintf("the %s runner was %s, recorded as a fallback", fb.Asked, fb.Reason)
		}
		return nil, "the drain judge did not judge " + iss.ID + " (" + why + "), so the request is the host's", true, nil
	case taken == nil:
		return nil, "the drain judge ran but handed no answer back, so the request is the host's", true, nil
	}
	route := out.Receipt.Route
	taken.Route = &route
	return taken, "", true, nil
}

// judgeSaid is what came of the judge's launch over issue, in one line a person
// reads: its answer and where that sends the issue, or that it gave none and why.
func judgeSaid(issue string, out runner.Outcome, err error, taken *DrainJudgement) string {
	var fl *runner.Failure
	switch {
	case taken != nil && taken.Answer == JudgementNo:
		return issue + " judged: it needs no decision, so a lane can open on it"
	case taken != nil && taken.Answer == JudgementYes:
		kind := ""
		if slices.Contains(judgementKinds, taken.Kind) {
			kind = " (" + taken.Kind + ")"
		}
		return issue + " judged: it needs a person's decision" + kind + ", so it is handed back"
	case taken != nil:
		return issue + " judged"
	case errors.As(err, &fl) && fl.Reason == runner.ReasonRateLimited:
		return issue + ": the judge gave no answer, as the account met its limit"
	case err != nil:
		return issue + ": the judge gave no answer, as its launch failed"
	case out.Handoff:
		return issue + ": the judge gave no answer, and handed the role back"
	}
	return issue + ": the judge gave no answer"
}

// noteJudgeOutcome tells the caller who asked what a judgement came to.
func noteJudgeOutcome(d DrainOptions, out runner.Outcome, err error, taken *DrainJudgement) {
	if d.JudgeOutcome == nil || taken != nil {
		return
	}
	var fl *runner.Failure
	switch {
	case errors.As(err, &fl) && fl.Reason == runner.ReasonRateLimited:
		*d.JudgeOutcome = JudgeOutcome{Kind: JudgeLimited, ResetsAt: fl.ResetsAt}
	case err != nil:
		*d.JudgeOutcome = JudgeOutcome{Kind: JudgeRunnerFailed}
	case out.Failure != nil && out.Failure.Reason != runner.ReasonInvalid:
		*d.JudgeOutcome = JudgeOutcome{Kind: JudgeRunnerFailed}
	default:
		*d.JudgeOutcome = JudgeOutcome{Kind: JudgeNoAnswer}
	}
}

// keepJudgeFallback records fb in st, keeping the latest maxJudgeFallbacks.
func keepJudgeFallback(st *DrainState, fb runner.FallbackReceipt) {
	st.JudgeFallbacks = append(st.JudgeFallbacks, fb)
	if over := len(st.JudgeFallbacks) - maxJudgeFallbacks; over > 0 {
		st.JudgeFallbacks = slices.Delete(st.JudgeFallbacks, 0, over)
	}
}

// judgeAskedClause is the move's clause for a request the routed judge was
// started on in an earlier move and did not answer: it is not started again.
func judgeAskedClause(issue string) string {
	return "the drain judge was already asked over " + issue + " for this request and did not answer, so it is not started again and the request is the host's"
}

// judgeStopped is the move's refusal when the drain was stopped while its
// judge ran over issue, or before it could start.
func judgeStopped(issue string) error {
	return refuse(StageDrain, "", "", "the drain was stopped while its judge ran over "+issue+
		", and the judge's runner was stopped with it, its process group killed; the move took no answer",
		"run `abcd drain` again, which asks the judge again")
}

// judgeDir makes the routed judge's directory: a new one, private to this
// account, in the system's temporary directory, or below abcd's fence folder
// where the run is fenced (runner.Config.OwnDir), and refused, removed again,
// when that lies inside the checkout, so the judge's directory is never a part
// of the working tree the drain and its peers read. It returns the directory's
// real path, since the judge's grants name that path and a grant holds only
// where the real path matches, and what removes it.
func judgeDir(cfg *runner.Config, repoRoot string) (string, func(), error) {
	dir, remove, err := cfg.OwnDir("", "abcd-drain-judge-")
	if err != nil {
		return "", nil, fmt.Errorf("making a directory of its own: %w", err)
	}
	real, checkout := fsutil.RealExistingPath(dir), fsutil.RealExistingPath(filepath.Clean(repoRoot))
	if fsutil.PathWithin(real, checkout, fsutil.CaseFoldingFS()) {
		remove()
		return "", nil, errors.New("the judge's own directory lies inside the checkout, and the judge runs only in a directory outside it")
	}
	return real, remove, nil
}

// fencedRefusal ends a move on a launch refused for the fence: what was to make
// it, and why. The runner's words say how to run without one.
func fencedRefusal(lane, what string, fl *runner.Failure) *Refusal {
	return refuse("fence", "", lane, what+" did not run: "+termsafe.Sanitize(fsutil.RedactHome(fl.Detail)),
		"mend what the reason names, or follow its last sentence")
}

// readRoutedAnswer reads the routed judge's answer to j, strictly, fills in
// the digest abcd computed over the remedy the brief showed, and judges it
// as a host's answer is judged. Every refusal is the validator's, so the
// dispatch records a fallback and the host's request stands.
func readRoutedAnswer(root *os.Root, j DrainJudging, plan capture.DrainPlan, now time.Time) (DrainJudgement, error) {
	data, err := fsutil.ReadGuardedInRoot(root, drainJudgeAnswerName, maxJudgementBytes)
	if err != nil {
		return DrainJudgement{}, fmt.Errorf("the answer %s cannot be read: %v", drainJudgeAnswerName, fsutil.RedactHome(err.Error()))
	}
	var ra RoutedJudgementAnswer
	// Neither refusal quotes the answer.
	if err := jsonstrict.Decode(data, &ra); err != nil {
		return DrainJudgement{}, fmt.Errorf("the answer %s does not parse as a judgement", drainJudgeAnswerName)
	}
	a := JudgementAnswer{SchemaVersion: ra.SchemaVersion, Issue: ra.Issue, RemedySHA256: j.RemedySHA256,
		Answer: ra.Answer, Kind: ra.Kind, Reason: ra.Reason, Wordings: ra.Wordings}
	if gaps := judgementGaps(a, j); len(gaps) > 0 {
		return DrainJudgement{}, fmt.Errorf("the answer %s does not fit the judgement's shape", drainJudgeAnswerName)
	}
	return judgeAnswer(a, j, plan, now)
}

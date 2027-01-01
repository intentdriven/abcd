// Package runner runs a delegated role through a command-line harness the
// operator named, with the same brief, inputs and output contract the host's
// own sub-agent gets (itd-2609201916056194, spc-2609221533057881).
//
// A role's route is roles.<role>.runner in the layered configuration
// (config.go): host, the default, or a runner this machine enabled under
// runner.<name>. The shipped runners are the claude CLI in print mode with the
// bare flag (claude.go) and opencode's run mode (opencode.go). Each is started
// as a process (proc.go): the argv is a vector and never a shell line, the
// binary is resolved on PATH and refused inside the repository, the
// environment is the parent's scrubbed of every git repository-selection and
// config-injection variable, stdin is the null device, output is bounded, and
// a run past its time is killed with the process group it leads.
//
// The fallback is decided in one place (dispatch.go): an absent, refusing,
// failing or unparsable runner, or an answer the contract's validator refuses,
// hands the role to the host session, or with no host session to the host the
// operator configured (runner.fallback_host), and writes one receipt naming
// the role, the runner asked for, the reason and the route that ran. Tally
// counts those receipts per runner and per role for the run's summary.
//
// The package never prints. It starts processes only through Dispatch and the
// adapters' Run, and never logs a harness in: a harness's credential is its
// own, read from its own environment or configuration, save a model-matrix
// cell's, which is handed the one key its route names (cellenv.go), and abcd
// never puts one on a command line, in an error or in a receipt.
package runner

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The routes a role may name. Host is the default.
const (
	Host     = "host"
	Claude   = "claude"
	OpenCode = "opencode"
	Codex    = "codex"
)

// runnerNames are the runners this build ships, in the order a refusal names
// them. Each has its entry in runnerKinds.
var runnerNames = []string{Claude, OpenCode, Codex}

// DefaultTimeout bounds one run when the request names no timeout and the
// person set no roles.<role>.timeout (Config.TimeoutFor).
const DefaultTimeout = 60 * time.Minute

// DefaultImplementerTimeout bounds an implementer's run when the person set no
// roles.implementer.timeout. An implementer builds, commits, writes its report
// and runs its scoped definition of done, which waits at the load gate behind
// other preflights on a shared machine; on 2026-11-01 three routed
// implementers were killed at the hour with their work committed and their
// receipts unwritten (iss-2611012202511008).
const DefaultImplementerTimeout = 3 * time.Hour

// MinTimeout and MaxTimeout bound a roles.<role>.timeout the person sets.
const (
	MinTimeout = 5 * time.Minute
	MaxTimeout = 12 * time.Hour
)

// EffortLevels are the efforts a request may run at, least first
// (itd-2611101419006280): the levels the claude harness's effort flag takes,
// and the only ones a request carries, whoever built it.
var EffortLevels = []string{"low", "medium", "high", "xhigh", "max"}

// Request is what a role is handed: the same the host sub-agent is handed.
type Request struct {
	// Role is the agent the run plays: an agent in the roster, or the
	// implementer.
	Role string
	// Brief is the absolute path of the brief the role follows; it states the
	// task and the output contract.
	Brief string
	// Receipt is the absolute path the contract says the answer is written to.
	Receipt string
	// Dir is the absolute path of the working tree the role runs in.
	Dir string
	// Checkout is the absolute path of the checkout the run belongs to when
	// Dir is a worktree of it (a lane's worktree lives outside it); a program
	// inside it is repository content and is never run, as one inside Dir is
	// not. Empty when Dir is the checkout itself.
	Checkout string
	// Tools are the tools the role's contract grants, granted without a
	// prompt; none granted when empty.
	Tools []string
	// Base is the full object name of the commit the run's working tree was
	// cut from: a lane's base, or the HEAD an interview launched on. A launch
	// that grants the shell needs it, since the approver judges every
	// command against the hazard registry at that commit.
	Base string
	// Declared are the paths the work declares it changes, relative to Dir.
	Declared []string
	// Denied are the tools the role is refused outright, whatever else would
	// grant them: a harness that keeps a deny list takes them there, ahead of
	// every grant.
	Denied []string
	// Model is the <provider>/<model> route this request runs at, over the
	// model the runner's own route names, so one runner serves two reviewers
	// at two classes (itd-2610240922461281 decision 4); "" keeps the route's.
	// It is admitted when the request is dispatched, never trusted because a
	// caller stored it: against the provider's allowlist, as a configured
	// route is when it is read, or, on a drive's walled launch of the claude
	// harness for a route of the harness's own vendor, by its being one the
	// machine's class map resolves, with the denylist still refusing it
	// (Config.admitModelFor).
	Model string
	// Class is the model class the request runs at, and Effort that class's
	// effort (itd-2611101419006280 decision 7): a runner that can pass an
	// effort passes it, and its record says what was asked. Both are "" for a
	// role launched with no class, the implementer among them, which keeps the
	// harness's default effort, as a runner's own configured model does.
	Class  string
	Effort string
	// Thinking is the thinking level the person chose for a model-matrix cell
	// (thinking.go), "" for none. It is not a class's effort: a runner that
	// cannot pass an effort says so and runs, and one that cannot pass this is
	// not started.
	Thinking string
	// Turn, when set, lays out a fenced interview turn's files for one start
	// (wrap.go); an unfenced launch never calls it.
	Turn *TurnFiles
	// SessionID names the run's transcript record when the harness reports no
	// session of its own.
	SessionID string
	// Timeout bounds the run; DefaultTimeout when zero.
	Timeout time.Duration
	// Work is the piece of work the launch is for, as the ledger lists it.
	Work LaunchWork
	// SearchPath, when set, is the search path the harness and the shell it
	// works in are started with, over abcd's own (SearchPathOutside).
	SearchPath string
	// Spend, when set, follows what the launch costs while it runs (spend.go).
	Spend *SpendMeter
	// Key is the configured name of the key abcd hands this launch, never its
	// value, which the ledger's route reads; "" when it hands none.
	Key string
	// OnActivity, when set, is called with each step the agent takes as the
	// runner reads its harness's stream (activity.go): a kind from the closed
	// list and the time it was read, never a word the agent wrote. It is
	// called on a goroutine of the runner's own, one call at a time and in
	// order, and never holds the read of the stream. Run's return waits for
	// the calls still due, each given up to activityDrain (1 s) before the
	// rest are dropped, and at most activityQueue (64) wait: a callback that
	// never returns holds Run's return about a second, but one slow on every
	// call can hold it up to about a minute, so a callback should return at
	// once. A panic in it is recovered and costs only that activity, counted
	// in ActivityLost. No call begins after Run returns, but one call given up
	// on may still be running then and return after it, so the caller must
	// tolerate one late call landing once its run has ended (the loop's
	// activity event, step 4 of spc-2611251805244246). A runner whose harness
	// gives no such stream never calls it.
	OnActivity func(Activity)
	// ActivityLost, when set beside OnActivity, is written as Run returns
	// with what the callback was not handed whole: calls that panicked and
	// activities dropped. A late call's panic after Run returns is not in it.
	ActivityLost *ActivityLoss
}

// searchPathSealed is seal with req's search path set over the parent's, where
// req names one.
func searchPathSealed(seal []string, req Request) []string {
	if req.SearchPath == "" {
		return seal
	}
	return append(slices.Clone(seal), "PATH="+req.SearchPath)
}

// Answer is the one answer shape every adapter parses its harness's events
// into. The contract's own answer is the receipt file; this is what the
// harness said about the run.
type Answer struct {
	// Text is the harness's final message.
	Text string
	// Model is the model the harness reports, "" when it reports none: the
	// model the runner asked for is Sides.ModelAsked, and never stands in for
	// the one that answered (itd-166, iss-2610161709506207).
	Model string
	// SessionID is the harness's own session id, "" when it reports none.
	SessionID string
	// Sides is both sides of the run: what the runner asked for, and the
	// token counts, cost and served models the harness's events report.
	Sides
	// counted is which token counts the harness's events carried, read
	// with them, for the record's list of what it could not pin.
	counted counted
	// lost is which summed counts stopped being readable (a sum that would
	// overflow), and costLost whether the summed cost did (a sum that is no
	// longer finite): each stays unread for the rest of the run.
	lost     counted
	costLost bool
	// endedOn is Failure.EndedOn, read with the events: it fails the launch
	// only where the contract's validator refuses the answer.
	endedOn string
	// refusedOn is Failure.RefusedOn, read with the events.
	refusedOn string
}

// Runner is one route a role can run through.
type Runner interface {
	// Name is the route's name, as roles.<role>.runner spells it.
	Name() string
	// Run runs the role and returns the parsed answer and the transcript, the
	// harness's raw event stream. A failure is a *Failure; the transcript is
	// returned whenever the harness produced one, failure or not.
	Run(ctx context.Context, req Request) (Answer, []byte, error)
}

// Reason is why a runner did not answer: the kinds the fallback records.
type Reason string

const (
	// ReasonAbsent: the runner is not enabled on this machine, or its binary
	// is not on PATH or is refused.
	ReasonAbsent Reason = "absent"
	// ReasonRefused: the harness ran and reported that it refused or erred.
	ReasonRefused Reason = "refused"
	// ReasonFailed: the harness could not start, exited non-zero, ran out of
	// time or overran its output bound.
	ReasonFailed Reason = "failed"
	// ReasonUnparsable: the harness's output is not its structured events.
	ReasonUnparsable Reason = "unparsable"
	// ReasonInvalid: the answer failed the contract's validator.
	ReasonInvalid Reason = "invalid"
	// ReasonRateLimited: the harness reported a rate-limit response and did
	// not finish. It is never fallen back on (dispatch.go): every route spends
	// the budget the run's window paces, so the caller ends the window
	// (itd-2609201925079472 criterion 8).
	ReasonRateLimited Reason = "rate-limited"
	// ReasonLogin: the harness answered that its login failed to authenticate
	// (authentication_failed): the login has lapsed or was revoked. Only a person
	// can log in again, so a drive never waits it out as an outage
	// (iss-2612071552382466).
	ReasonLogin Reason = "login"
	// ReasonFenced: the run is to be fenced and nothing here shows the fence
	// was checked, so nothing was started (fenced.go). No other route is given
	// the role: it is the machine that is not ready, not the runner.
	ReasonFenced Reason = "fenced"
)

// Quota is what a runner reports of its budget before a run starts
// (itd-2609201925079472 criterion 7): the agent runs it can still start in its
// current window. A runner whose harness counts its budget in another unit
// converts it, or reports none.
type Quota struct {
	Remaining int `json:"remaining"`
}

// QuotaReporter is a Runner that reports its remaining quota. Neither shipped
// runner is one: the claude CLI and opencode expose no remaining quota a
// launch can read before it starts, so a run routed to either names it and
// skips the budget check out loud.
type QuotaReporter interface {
	Quota(ctx context.Context) (Quota, error)
}

// quotaOf asks r for its remaining quota. reported is false when r reports
// none; an error is r's failure to report the one it keeps. The deadline is
// the caller's, held here rather than trusted to the reporter: when ctx ends
// first, quotaOf returns ctx's error and the reporter's answer, whenever it
// comes, is discarded.
func quotaOf(ctx context.Context, r Runner) (q Quota, reported bool, err error) {
	qr, ok := r.(QuotaReporter)
	if !ok {
		return Quota{}, false, nil
	}
	type answer struct {
		q   Quota
		err error
	}
	got := make(chan answer, 1)
	go func() {
		q, err := qr.Quota(ctx)
		got <- answer{q, err}
	}()
	select {
	case a := <-got:
		return a.q, true, a.err
	case <-ctx.Done():
		return Quota{}, true, ctx.Err()
	}
}

// Failure is a runner's failure. Detail is written by abcd, never copied from
// the harness's output, so it cannot carry anything the harness printed, a
// credential it echoed included.
type Failure struct {
	Runner string
	Reason Reason
	Detail string
	// Spent is what a killed launch spent, read from its transcript
	// (ErrKilled, Spend); nil for every other failure.
	Spent *Spend
	// ResetsAt is when a rate limit resets, as the harness reported it; zero
	// when it reported none or the failure is no limit.
	ResetsAt time.Time
	// Seen is what the harness showed of its failure, for a run's evidence
	// file; nil when no launch ran. It stays out of Detail, which is abcd's.
	Seen *HarnessSeen
	// Model is the model route the failed launch asked for, "" for the
	// harness's own default.
	Model string
	// Unstarted says the failure came before the role's harness was started,
	// so no model was called.
	Unstarted bool
	// EndedOn is which of the two things abcd told the model to do the harness
	// refused and ended its session on, "brief" (reading it) or "receipt"
	// (writing it); "" for neither.
	EndedOn string
	// RefusedOn is the path, as the model wrote it, of a file call the harness
	// refused and ended its session on, where that is no path abcd named
	// (EndedOn): a launch that ended so is its model's failure, and says on
	// what. "" for none, and for a shell call, which names no path. It is the
	// model's own text, so whoever shows it masks it.
	RefusedOn string
	// Worked says the launch's stream shows its model at work, in text, its
	// reasoning or a tool call, whether or not it reports a spend, or, for one
	// ended over its spending, in a step it had started (atWork). Otherwise it is
	// read for opencode alone; the claude harness reports the tokens of each
	// message.
	Worked bool
	// Used is what a model-matrix cell's launch had spent when it failed, its
	// model's failure or not (NotRun); nil for every failure outside a cell,
	// and where its stream shows none. It is apart from Spent, which a
	// fallback receipt carries and a budget is charged by.
	Used *Spend
	// FinishReason is why the harness says the launch's last turn stopped,
	// where it ran far enough to say, so a failure that follows a turn cut
	// short (an answer never written) can name it (Sides.StoppedShort); ""
	// where it said none or the failure came before any turn.
	FinishReason string
	// Cut says the launch's output passed its bound and the rest was
	// discarded, so what it reported of its spending may be short.
	Cut bool
	// cause is the launch stage that failed (ErrNotOnPath, ErrRefused,
	// ErrNotStarted), nil for every other failure; errors.Is reads it.
	cause error
}

// Sides is the finish reason the failed launch reported, as the sides of a
// run carry it, so StoppedShort and HitOutputLimit read it alike.
func (f *Failure) Sides() Sides { return Sides{FinishReason: f.FinishReason} }

// HarnessSeen is what a launch that failed showed, in the terms a person needs
// to learn how a harness behaves at a limit: nothing here is read to decide
// anything. The strings are the harness's own and not yet redacted, so whoever
// keeps them passes them through the scanner first.
type HarnessSeen struct {
	// ExitCode is the process's status, -1 when it was killed or did not exit.
	ExitCode int
	// Shape is the end of its event stream, one line per event, with every
	// identifier dropped and free text reduced to its length.
	Shape []string
	// Stderr is the first line it wrote to stderr.
	Stderr string
	// SilentFor is how long it had written nothing when it ended.
	SilentFor time.Duration
	// Spent says its stream shows tokens or a cost above zero.
	Spent bool
	// APIStatus is the status a failed result names, "" for none.
	APIStatus string
	// Retries counts the retries of the model service its stream reports, and
	// Retrying says the stream ended on one.
	Retries  int
	Retrying bool
}

// Blame is what a failed launch says of the work it was launched for.
type Blame int

// What a failed launch says.
const (
	// BlameNone: nothing: it shows an outage, or no launch ran.
	BlameNone Blame = iota
	// BlameAsk: it does not say; a probe answering shows the account is alive,
	// which leaves the work.
	BlameAsk
	// BlameWork: its answer was refused, so the work is what failed.
	BlameWork
)

// NoVerdictError is the live proof's launch ending with no verdict on any check:
// which an outage may look like, or a limit waited out inside it. It reads as the launch's own
// failure, wrapped.
type NoVerdictError struct {
	// Detail is abcd's own words for how it ended.
	Detail string
	// Seen is what the launch showed.
	Seen *HarnessSeen
	// RetryAfter is how long to wait before the next try, when the attempt sets that
	// itself rather than following the outage's schedule.
	RetryAfter time.Duration
}

func (e *NoVerdictError) Error() string { return e.wall().Error() }

// Unwrap reads as the failed launch to whoever does not ask for this type.
func (e *NoVerdictError) Unwrap() error { return e.wall() }

func (e *NoVerdictError) wall() *WallError { return &WallError{WallLaunch, e.Detail} }

// LoginError is a launch the harness answered that its login failed to
// authenticate (authentication_failed): a verdict on the login wall, never a
// launch that came to no verdict. A lapsed login is not an outage: only a person
// can log in again, so nothing waits it out or tries it again
// (iss-2612071552382466). It reads as the login wall to whoever does not ask
// for this type.
type LoginError struct {
	// Seen is what the launch showed.
	Seen *HarnessSeen
	// Dir is the profile directory the launch ran on, "" when not known.
	Dir string
}

func (e *LoginError) Error() string { return e.wall().Error() }

// Unwrap reads as the login wall to whoever does not ask for this type.
func (e *LoginError) Unwrap() error { return e.wall() }

// wall is the login wall's detail for a login the harness refused, naming the
// profile's directory where the launch knew it.
func (e *LoginError) wall() *WallError {
	return &WallError{WallLogin, "the harness answered that the login failed to authenticate (authentication_failed, or API status 401), so it has lapsed; " +
		"log in again, " + LoginSteps(e.Dir)}
}

// LimitError is a limit a launch met before it could show anything else: a
// limit, never the thing it was launched to check.
type LimitError struct {
	// ResetsAt is the reset the launch named, zero when it named none.
	ResetsAt time.Time
	// Seen is what the launch showed.
	Seen *HarnessSeen
}

func (e *LimitError) Error() string { return "the account has met its rate limit" }

// Blame is what this launch says of the work it was launched for. Only an answer the
// contract refused shows that by itself. A launch that spent may have lost the service
// afterwards, so that is the probe's to settle: a live account answers, and a service
// that is down does not. With nothing spent, a launch that was retrying the model
// service, or a result naming a status that is the account's or the service's, says
// nothing of the work. An init event shows nothing either: on 2.1.318 it was seen to
// come before any contact with the model. Anything else does not say, so the caller
// may ask a probe.
func (f *Failure) Blame() Blame {
	if f.Reason == ReasonInvalid {
		return BlameWork
	}
	s := f.Seen
	switch {
	case s == nil:
		return BlameNone
	case s.Spent:
		return BlameAsk
	case serviceStatus(s.APIStatus), f.Outage():
		return BlameNone
	}
	return BlameAsk
}

// Outage reports whether this launch was retrying the model service when it ended,
// or ran out of retries having spent nothing.
func (f *Failure) Outage() bool {
	s := f.Seen
	return s != nil && (s.Retrying || (s.Retries > 0 && !s.Spent))
}

// ProviderDown reports whether the launch met the model service down, or
// throttling it, before it spent anything: it was retrying the service, ran
// out of retries, or its result named a 5xx status or the provider's
// throttling answer (429), with nothing spent. A model-matrix copy that ends
// so never started (decision 6 of itd-2610161733316518): it is retried on the
// same pin and never scored as the model's failure, since a rate limit is the
// window's and not the model's. One that spent had begun, so it is not retried
// on what it left behind, and an account's refusal (401, 403) is no outage;
// NotRun keeps both apart from the model's failures.
func (f *Failure) ProviderDown() bool {
	s := f.Seen
	if s == nil || s.Spent {
		return false
	}
	return f.Outage() || s.APIStatus == "429" || (len(s.APIStatus) == 3 && s.APIStatus[0] == '5')
}

// serviceStatus reports whether an API status is the account's or the service's,
// never the work's: 401, 403, 429 and any 5xx.
func serviceStatus(status string) bool {
	return status == "401" || status == "403" || status == "429" || (len(status) == 3 && status[0] == '5')
}

func (f *Failure) Error() string {
	return fmt.Sprintf("runner %s %s: %s", f.Runner, f.Reason, f.Detail)
}

// Unwrap is the launch stage that failed, nil when the failure is not one.
func (f *Failure) Unwrap() error { return f.cause }

func fail(runner string, reason Reason, format string, args ...any) *Failure {
	return &Failure{Runner: runner, Reason: reason, Detail: fmt.Sprintf(format, args...)}
}

// failAt is fail for a launch stage: the same failure, carrying cause.
func failAt(cause error, runner string, reason Reason, format string, args ...any) *Failure {
	f := fail(runner, reason, format, args...)
	f.cause = cause
	return f
}

var (
	roleRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	sessionRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	// modelRe is a model id as a harness reports it (claude-opus-4-6,
	// provider/model, a bracketed context suffix): bounded and plain, as a
	// session id is, since it is written into the run's state and records.
	modelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,127}(\[[A-Za-z0-9._-]{1,16}\])?$`)
	// toolRe is one tool as a contract names it (Read, Bash(git log:*),
	// Read(//abs/dir/**)). A comma or a line break would split the one flag
	// the tools travel in. The specifier is bounded to hold an absolute path
	// (Go's regexp bounds a repeat at 1000).
	toolRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\([^,\r\n()]{1,1000}\))?$`)
)

// Check refuses a request no runner may be started with, as every launch
// does before it starts anything: a caller that must know whether a runner
// was started asks it first.
func (r Request) Check() error { return r.check() }

// check refuses a request no runner may be started with, before any launch.
func (r Request) check() error {
	if !roleRe.MatchString(r.Role) {
		return fmt.Errorf("runner: role %q is not a plain lower-case name", termsafe.Sanitize(r.Role))
	}
	if r.Checkout != "" && (!filepath.IsAbs(r.Checkout) || filepath.Clean(r.Checkout) != r.Checkout) {
		return fmt.Errorf("runner: the checkout %q is not a clean absolute path", termsafe.Sanitize(r.Checkout))
	}
	for _, p := range []struct{ name, path string }{{"brief", r.Brief}, {"receipt", r.Receipt}, {"directory", r.Dir}} {
		if !filepath.IsAbs(p.path) || filepath.Clean(p.path) != p.path {
			return fmt.Errorf("runner: the %s %q is not a clean absolute path", p.name, termsafe.Sanitize(p.path))
		}
	}
	for _, t := range slices.Concat(r.Tools, r.Denied) {
		if !toolRe.MatchString(t) {
			return fmt.Errorf("runner: tool %q is not a tool name as a contract spells it", termsafe.Sanitize(t))
		}
	}
	if r.Base != "" && !gitutil.IsFullSHA(r.Base) {
		return fmt.Errorf("runner: the base %q is not a commit's full object name", termsafe.Sanitize(r.Base))
	}
	if r.Model != "" {
		provider, model, ok := strings.Cut(r.Model, "/")
		if !ok || provider == "" || model == "" || !modelRe.MatchString(r.Model) {
			return fmt.Errorf("runner: the request's model %q is not a <provider>/<model> route of at most 128 plain characters",
				termsafe.Sanitize(r.Model))
		}
	}
	if r.Effort != "" && !slices.Contains(EffortLevels, r.Effort) {
		return fmt.Errorf("runner: the request's effort %q is not one of %s", termsafe.Sanitize(layered.BoundKey(r.Effort)),
			strings.Join(EffortLevels, ", "))
	}
	if r.Effort != "" && r.Thinking != "" {
		return errors.New("runner: the request carries a class's effort and a chosen thinking level; a launch runs at one")
	}
	if !sessionRe.MatchString(r.SessionID) {
		return errors.New("runner: the request names no session id for its transcript")
	}
	if r.Timeout < 0 {
		return errors.New("runner: a negative timeout")
	}
	return nil
}

// modelOr is the model route the request runs at: its own when it names one,
// else route, the model the runner's configuration names ("" for the
// harness's own default).
func (r Request) modelOr(route string) string {
	if r.Model != "" {
		return r.Model
	}
	return route
}

func (r Request) timeout() time.Duration {
	if r.Timeout == 0 {
		return DefaultTimeout
	}
	return r.Timeout
}

// prompt is the one prompt every route hands a role: the role, the brief and
// the receipt path, which are what the host sub-agent is handed. Everything
// else the role needs is in the brief.
func prompt(r Request) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are the %s agent, started by abcd.\n", r.Role)
	fmt.Fprintf(&b, "Brief: %s\n", r.Brief)
	fmt.Fprintf(&b, "Receipt: %s\n", r.Receipt)
	b.WriteString("Read the brief and follow it exactly: it states your task and the output contract. " +
		"Write your receipt to the Receipt path, in the shape the brief names.\n")
	fmt.Fprintf(&b, "Time: this run is stopped %s after it starts, receipt written or not, "+
		"not counting up to as long again that it waits queued at abcd's load gate; "+
		"leave time to write your receipt.\n", r.timeout())
	return b.String()
}

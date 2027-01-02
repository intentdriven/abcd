package cli

// ahoy_connect_flow.go is the setup's run once its flags are read (the
// Connect lab, approved 11 Dec): the key, trimmed of the white space
// a paste carries; the verification, asked again at a terminal for the model
// a 404 names or the key a 401 or 403 refuses, every other answer kept; the
// "What should <name> do?" step, or --use, writing the routes of each use;
// and a short end screen. --use on a provider already configured changes
// only its uses: no key and no call.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// connectTries bounds how often one run asks again after a refused
// verification, so a service that refuses everything ends the run.
const connectTries = 6

// connectOutput is the setup's JSON: the result, the uses it set, and the
// routing note the plain render no longer prints.
type connectOutput struct {
	oracle.ConnectResult
	UsesSet *oracle.UsesResult `json:"uses_set,omitempty"`
	// WeeklyLimit is the weekly spending limit in force, set for a metered account.
	WeeklyLimit *limitView `json:"weekly_limit,omitempty"`
	otherLimits
	Dispatch string `json:"dispatch"`
}

// connectRun is one setup's state: the request, where it runs, and the
// --use it was given ("" when none).
type connectRun struct {
	cmd        *cobra.Command
	req        oracle.ConnectRequest
	asJSON     bool
	atTerminal bool
	use        string
	useGiven   bool
	// trimmed is set when the key pasted carried white space at an end.
	trimmed bool
	// args are the command's arguments, and apiGiven whether --api was.
	args     []string
	apiGiven bool
	// wiz asks what the flags leave out, in a terminal; nil elsewhere.
	wiz *connectWizard
	// keptKey is the credential a verification in this run stored, and
	// undone is set while the block that verification wrote is taken
	// back (ESC at the uses step), so a cancel says what still stands.
	keptKey string
	undone  bool
	// usesSet is what the uses step last wrote, nil before it is answered.
	usesSet *oracle.UsesResult
	// limits are the limit flags given, and limitAsked is whether the weekly
	// limit's question was put in this run.
	limits     []givenLimit
	limitAsked bool
	// answeredFor is the name and the kind of the account that answer, and the
	// limits agreed to (oracle.ConnectRequest.KeptLimits), are for.
	answeredFor [2]string
	// strayGiven is set by --limits-to (limitsTo, the provider it names) and
	// --clear-limits, and besideStray are the other flags given with them.
	strayGiven  bool
	limitsTo    string
	clearLimits bool
	besideStray []string
}

// errKeyBack is ESC at a key step the setup asked again after a refusal:
// it goes back past the key, as ESC at the key step does.
var errKeyBack = errors.New("went back from the key")

// cancelNote is what a run that ends early says it left: nothing, or, once
// a verification stored the key and the block was taken back, the key that
// stays and how to manage it.
func (r *connectRun) cancelNote() string {
	if !r.undone || r.keptKey == "" {
		return "nothing was written"
	}
	return "the provider block this run wrote was taken back, and the key stays stored under " + r.keptKey +
		"; `abcd ahoy credential " + r.keptKey + "` says where it lives and how to change it"
}

// run is runSetup, with an early end's "nothing was written" made true when
// this run's key is still stored.
func (r *connectRun) run() error {
	err := r.runSetup()
	var ee *exitError
	if r.undone && r.keptKey != "" && errors.As(err, &ee) {
		ee.Msg = strings.Replace(ee.Msg, "nothing was written", r.cancelNote(), 1)
	}
	return err
}

// runSetup is the setup after its flags: --use alone on a configured
// provider, or the whole setup. In a terminal with a human render, the steps no flag
// answers are asked first (connectWizard), and every screen draws the
// answers so far above it.
func (r *connectRun) runSetup() error {
	errOut := r.cmd.ErrOrStderr()
	var uses []string
	if r.strayGiven {
		return r.strayLimits()
	}
	if len(r.limits) > 0 {
		if err := r.readLimits(); err != nil {
			return err
		}
		first := "--" + r.limits[0].name
		if cfg, err := oracle.LoadAPI(r.req.Roots); err == nil {
			if p, ok := cfg.Provider(r.req.Provider); ok {
				if r.useGiven {
					return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: "+first+" and --use on a provider already configured are two changes; make one at a time")
				}
				return r.setLimitOnly(p, false)
			}
		}
		if r.req.Home == oracle.KeyHomeNone && r.req.Limits.Any() {
			return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: "+first+" is refused with --home none: a server that takes no key spends nothing")
		}
	} else if r.limitOnlyRerun() {
		// A block already connected: the name alone offers its limit.
		if cfg, err := oracle.LoadAPI(r.req.Roots); err == nil {
			if p, ok := cfg.Provider(r.req.Provider); ok && p.Metered() {
				return r.setLimitOnly(p, true)
			}
		}
	}
	if r.useGiven {
		// Which work goes to a provider is the person's choice, so --use
		// is refused off a terminal: a mistake filter (adr-42), not a wall,
		// since a pseudo-terminal passes it.
		if !r.atTerminal {
			return refused(2, refusal.AhoyUseOutsideATerminal, "abcd ahoy connect: --use chooses which work goes to a provider, and that is the person's own choice; "+
				"run the command in your own terminal. Nothing was written")
		}
		var err error
		if uses, err = oracle.ParseUses(r.use); err != nil {
			return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: "+termsafe.Sanitize(err.Error()))
		}
		if r.req.Provider != "" {
			// A configuration that cannot be read ends the run here, in
			// SetUses's words, before any question is asked.
			cfg, err := oracle.LoadAPI(r.req.Roots)
			if err != nil {
				return r.setUsesOnly(uses)
			}
			if _, ok := cfg.Provider(r.req.Provider); ok {
				return r.setUsesOnly(uses)
			}
		}
	}
	if r.atTerminal && !r.asJSON {
		r.wiz = newConnectWizard(r, r.args, r.apiGiven)
	} else if r.req.Provider == "" {
		return refused(2, refusal.UsageMissingArgument, "abcd ahoy connect: name the provider to set up; `abcd ahoy --providers` explains the adapter and where its key can live")
	}
	models := r.req.Models
	// checkFirst refuses, before the key is read or any call made, what the
	// setup could not finish whatever the key: the request's own faults,
	// a --use that ruling DR5 keeps off a provider holding a key, and limits
	// kept under the name that the person, at a terminal, does not agree to.
	checkFirst := func() error {
		r.forThisAccount()
		req := r.req
		var kept oracle.Provider
		if r.atTerminal && req.KeptLimits == nil {
			kept, req.KeptLimits = r.keptUnder()
		}
		req.Models, req.Beside = models, nil
		if len(models) == 0 && r.atTerminal {
			req.Pick = connectPick(r.cmd, r.req.Roots, r.req.BaseURL, nil)
		}
		if err := oracle.CheckConnect(req); err != nil {
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(err.Error()))+"; nothing was written")
		}
		if r.useGiven && req.Home != "" {
			offered := oracle.UsesFor(req.Home != oracle.KeyHomeNone)
			for _, u := range uses {
				if !slices.ContainsFunc(offered, func(o oracle.Use) bool { return o.Name == u }) {
					return refused(2, refusal.UsageInvalidFlagValue, fmt.Sprintf("abcd ahoy connect: --use %s: a provider that holds a key takes only %s, "+
						"since ruling DR5 keeps the agents that read files off it; nothing was read, sent or written", u, usesFlag(useNamesOf(offered))))
				}
			}
		}
		if req.KeptLimits != nil && r.req.KeptLimits == nil {
			// The screen says of each model named what its price rests on.
			kept.Models = models
			return r.agreeToKept(kept, req.KeptLimits)
		}
		return nil
	}
	if r.wiz != nil {
		r.wiz.beforeKey = checkFirst
	}
	start, back := 0, false
	ticked := []string{}
	for {
		if w := r.wiz; w != nil {
			err := w.askBefore(start, back)
			if errors.Is(err, errCancelled) {
				fmt.Fprintln(errOut, "  "+r.cancelNote())
				return nil
			}
			if err != nil {
				return err
			}
		}
		r.req.Models, r.req.Beside = models, nil
		if len(models) == 0 && r.atTerminal {
			r.req.Pick = connectPick(r.cmd, r.req.Roots, r.req.BaseURL, r.pickAbove())
		}
		if err := checkFirst(); err != nil {
			return err
		}
		if r.atTerminal {
			r.req.Progress = connectSpinner(errOut)
			if r.wiz != nil {
				r.req.Progress = r.wiz.spinnerUnder(stepModel)
			}
		}
		// Off the setup's own steps (--json, or off a terminal) the key is
		// always read: a saved key is reused only where the person chose it.
		if r.storesKey() && r.wiz == nil && r.req.Key == "" {
			if err := r.readKey(); err != nil {
				return err
			}
		}
		res, err := r.connect()
		if r.wiz != nil && errors.Is(err, ask.ErrBack) {
			// ESC at the model list goes back to the step asked before it;
			// ESC at a key asked again after a refusal goes back past it.
			from := stepModel
			if errors.Is(err, errKeyBack) {
				from = stepKey
			}
			j := r.wiz.lastAskedBefore(from)
			if j < 0 {
				fmt.Fprintln(errOut, "  "+r.cancelNote())
				return nil
			}
			start, back = j, true
			continue
		}
		if err != nil {
			return err
		}
		r.undone = false
		if res.KeyHome == oracle.KeyHomeABCD || res.KeyHome == oracle.KeyHomeKeychain {
			r.keptKey = res.KeyName
			if r.keptKey == "" {
				r.keptKey = res.Provider
			}
		}
		// With the model given and nothing asked before it, ESC at the uses
		// step has nowhere to go: the step is asked again.
		canBack := r.wiz != nil && (len(models) == 0 || r.wiz.lastAskedBefore(stepModel) >= 0)
		done, err := r.finish(res, uses, &ticked)
		for errors.Is(err, ask.ErrBack) && !canBack {
			done, err = r.finish(res, uses, &ticked)
		}
		if errors.Is(err, ask.ErrBack) {
			// ESC at the uses step: the block this run wrote is taken back
			// (oracle.UndoConnect), and the setup returns to the model, or
			// to the step asked before it, with the ticks kept.
			var routes []string
			if r.usesSet != nil {
				routes = r.usesSet.Routes
			}
			if err := oracle.UndoConnect(r.req.Roots, res.Provider, routes, res.LimitsBefore); err != nil {
				// The take-back is one locked write, so a failed one changed
				// nothing: the provider stays set up as the run left it.
				return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its uses stay as last written, "+
					"since going back could not take the setup back: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
			r.undone, r.usesSet = true, nil
			delete(r.wiz.vals, stepUse)
			if len(models) == 0 {
				delete(r.wiz.vals, stepModel)
				start, back = len(r.wiz.steps()), false
			} else {
				j := r.wiz.lastAskedBefore(stepModel)
				start, back = j, true
			}
			continue
		}
		if err != nil || done {
			return err
		}
	}
}

// useNamesOf is the --use words of uses.
func useNamesOf(uses []oracle.Use) []string {
	out := make([]string, len(uses))
	for i, u := range uses {
		out[i] = u.Name
	}
	return out
}

// finish is the setup after its verification: the uses (asked, or --use),
// the end screen, and the render. ESC at the uses step returns ask.ErrBack
// with ticked holding the ticks on screen; done is true when the run ends.
func (r *connectRun) finish(res oracle.ConnectResult, uses []string, ticked *[]string) (done bool, err error) {
	errOut := r.cmd.ErrOrStderr()
	if r.wiz != nil {
		from := r.wiz.vals[stepModel].from
		if !strings.HasPrefix(from, "--") {
			from = fromAsked
		}
		r.wiz.vals[stepModel] = wizardAnswer{res.Models[0], from}
	}
	// A route the configuration read skipped (ruling CD2) is said on
	// stderr, in the text and the JSON form alike, and the setup stands.
	printConfigDiagnostics(errOut, res.Diagnostics)
	out := connectOutput{ConnectResult: res, Dispatch: dispatchNote}
	p, err := r.settleLimit(res)
	if err != nil {
		return true, err
	}
	if p.Metered() {
		out.WeeklyLimit = limitViewOf(p)
		out.otherLimits = r.otherLimits(p)
	}
	answered := []string{fmt.Sprintf("%s answered in %s", res.Verified.ModelAsked, answeredIn(res.AnsweredIn))}
	if r.trimmed {
		answered = append(answered, trimmedNote)
	}
	switch {
	case res.StreamUsageNote != "":
		// The block differs from what was asked: say so, in one line.
		answered = append(answered, res.StreamUsageNote)
	case res.StreamUsage != nil && !*res.StreamUsage:
		answered = append(answered, "stream_usage: false, as given")
	}
	if out.WeeklyLimit != nil {
		answered = append(append(answered, limitLines(p)...), r.accountLines(p)...)
	}
	keyed := res.KeyHome != oracle.KeyHomeNone
	setUses := func(uses []string) error {
		set, err := oracle.SetUses(r.req.Roots, res.Provider, uses)
		if err != nil {
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its uses were not written: "+
				termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		out.UsesSet = &set
		r.usesSet = &set
		if r.wiz != nil {
			r.wiz.vals[stepUse] = wizardAnswer{usesFlag(set.Uses), r.wiz.vals[stepUse].from}
		}
		return nil
	}
	if !r.useGiven && r.wiz != nil {
		// "What should <name> do?", then the end screen, ESC there going
		// back to the uses with the ticks kept and nothing asked or called
		// again. The uses are written each time the step is answered, so
		// the file matches the screen the run ends on.
		offered := oracle.UsesFor(keyed)
		for {
			picked, err := connectChooseUses(r.cmd, r.wiz.tree(stepUse), res.Provider, offered, *ticked)
			if errors.Is(err, ask.ErrBack) {
				*ticked = picked
				return false, ask.ErrBack
			}
			if err != nil {
				if errors.Is(err, ask.ErrInterrupted) {
					break
				}
				return true, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its uses were not asked: "+termsafe.Sanitize(err.Error()))
			}
			*ticked = picked
			r.wiz.vals[stepUse] = wizardAnswer{usesFlag(picked), fromAsked}
			if err := setUses(picked); err != nil {
				return true, err
			}
			var b strings.Builder
			writeConnectEnd(&b, summaryFrame(errOut, false), r.wiz.tree(""), res.Provider, keyed, answered, out.UsesSet)
			screen := b.String() + "\n" + ask.KeyLine(summaryFrame(errOut, false).Mode, "ESC", "back", "ENTER", "done") + "\n"
			fmt.Fprint(errOut, screen)
			back, err := connectBackOrDone(r.cmd)
			fmt.Fprintf(errOut, "\x1b[%dA\r\x1b[J", strings.Count(screen, "\n"))
			if err != nil || !back {
				break
			}
		}
	} else if r.useGiven {
		if err := setUses(uses); err != nil {
			return true, err
		}
	}
	var tree []string
	if r.wiz != nil {
		tree = r.wiz.tree("")
	}
	return true, render(r.cmd.OutOrStdout(), r.asJSON, out, func(w io.Writer) {
		writeConnectEnd(w, summaryFrame(w, false), tree, res.Provider, keyed, answered, out.UsesSet)
	})
}

// usesFlag is uses as --use spells them: comma-separated, or none.
func usesFlag(uses []string) string {
	if len(uses) == 0 {
		return "none"
	}
	return strings.Join(uses, ",")
}

// pickAbove is what the model list draws above it: the tree, with the
// model step asked, when the setup asks in a terminal.
func (r *connectRun) pickAbove() func() []string {
	if r.wiz == nil {
		return nil
	}
	return func() []string { return r.wiz.above(stepModel) }
}

// trimmedNote is the grey line that says a pasted key was trimmed.
const trimmedNote = "trimmed white space from the pasted key"

// setUsesOnly is --use on a provider already configured: its uses change,
// and nothing else is asked, read or called.
func (r *connectRun) setUsesOnly(uses []string) error {
	set, err := oracle.SetUses(r.req.Roots, r.req.Provider, uses)
	if err != nil {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	return render(r.cmd.OutOrStdout(), r.asJSON, set, func(w io.Writer) {
		writeConnectEnd(w, summaryFrame(w, false), nil, set.Provider, set.Keyed, []string{set.Model}, &set)
	})
}

// storesKey reports whether the setup's home keeps the key itself, so it is
// read from the person.
func (r *connectRun) storesKey() bool {
	return r.req.Home == oracle.KeyHomeABCD || r.req.Home == oracle.KeyHomeKeychain
}

// readKey reads the key into the request, saying in one grey line when white
// space around it was trimmed.
func (r *connectRun) readKey() error {
	key, trimmed, err := readConnectKey(r.cmd, r.req.Provider)
	if errors.Is(err, term.ErrBack) {
		// Off the setup's own steps there is no step to go back to.
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: the key was not pasted; nothing was written")
	}
	if errors.Is(err, term.ErrInterrupted) {
		return exitWith(ask.ExitInterrupted, refusal.None, "abcd ahoy connect: interrupted while the key was pasted; nothing was written")
	}
	if err != nil {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+err.Error())
	}
	if trimmed {
		errOut := r.cmd.ErrOrStderr()
		fmt.Fprintln(errOut, "  "+summaryFrame(errOut, false).Mode.Paint(term.RoleHint, trimmedNote))
		r.trimmed = true
	}
	r.req.Key = key
	return nil
}

// connect runs the setup. At a terminal a verification refused for its model
// (404) asks for another model and one refused for its key (401, 403) asks
// for the key again, every other answer kept; off one, or past connectTries,
// the refusal ends the run, naming the model and where it was asked.
func (r *connectRun) connect() (oracle.ConnectResult, error) {
	errOut := r.cmd.ErrOrStderr()
	for try := 1; ; try++ {
		res, err := oracle.Connect(context.Background(), r.req)
		if err == nil {
			return res, nil
		}
		if errors.Is(err, ask.ErrBack) {
			return oracle.ConnectResult{}, err
		}
		var ve *oracle.VerifyError
		isVerify := errors.As(err, &ve)
		retry := r.atTerminal && try < connectTries && isVerify
		f := summaryFrame(errOut, false)
		switch {
		case retry && ve.ModelNotFound():
			msg := fmt.Sprintf("%s isn't available to %s. Pick another; the key is kept.", ve.Model, r.where(ve.BaseURL))
			said := r.said(ve)
			if r.wiz != nil {
				r.wiz.errLine, r.wiz.errDetail = msg, said
				delete(r.wiz.vals, stepModel)
			} else {
				r.printRetry(f, msg, said)
			}
			// The other models the person named stay listed, beside the one
			// picked now.
			if len(r.req.Models) > 0 {
				r.req.Beside = r.req.Models
			}
			r.req.Beside = withoutModel(r.req.Beside, ve.Model)
			r.req.Models = nil
			r.req.Pick = connectPick(r.cmd, r.req.Roots, r.req.BaseURL, r.pickAbove())
			continue
		case retry && ve.KeyRefused && r.storesKey():
			msg := fmt.Sprintf("%s refused the key (HTTP %d). The other answers are kept.", r.req.Provider, ve.Status)
			said := r.said(ve)
			// The models are kept with the rest: only the key is asked. A
			// model picked from the list is kept first, before the others
			// named. A refusal at the list itself names no model, and the
			// list is drawn again.
			if len(r.req.Models) == 0 && ve.Model != "" {
				r.req.Models = append([]string{ve.Model}, withoutModel(r.req.Beside, ve.Model)...)
				r.req.Beside = nil
			}
			if r.wiz != nil {
				r.wiz.errLine, r.wiz.errDetail = msg, said
				var err error
				if r.wiz.usingSaved {
					// The saved key was refused: only the person's yes
					// lets a new one replace it.
					err = r.wiz.refusedSaved()
				} else {
					_, err = r.wiz.askKey()
				}
				if errors.Is(err, ask.ErrBack) {
					// ESC at the key asked again goes back past the key, as
					// ESC at the key step does, leaving it unanswered.
					r.wiz.dropKey()
					return oracle.ConnectResult{}, fmt.Errorf("%w: %w", errKeyBack, ask.ErrBack)
				}
				if err != nil {
					return oracle.ConnectResult{}, err
				}
				continue
			}
			r.printRetry(f, msg, said)
			if err := r.readKey(); err != nil {
				return oracle.ConnectResult{}, err
			}
			continue
		}
		// Every representation of the key, not only its literal form: the
		// adapter scrubs first, and this is the last time.
		msg := modelapi.Scrub(err.Error(), r.req.Key)
		if isVerify && ve.ModelNotFound() {
			msg = fmt.Sprintf("model %s was not found at %s: %s", ve.Model, r.where(ve.BaseURL), msg)
		}
		code, ref := 2, refusal.AhoyConnectRefused
		if errors.Is(err, ask.ErrInterrupted) {
			code, ref = ask.ExitInterrupted, refusal.None
		}
		return oracle.ConnectResult{}, exitWith(code, ref, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(msg)))
	}
}

// withoutModel is models but for gone, in a list of its own.
func withoutModel(models []string, gone string) []string {
	return slices.DeleteFunc(slices.Clone(models), func(m string) bool { return m == gone })
}

// said is the service's own reason for a refusal, scrubbed of the key in
// every form, the home redacted and made one terminal-safe line; "" when it
// gave none.
func (r *connectRun) said(ve *oracle.VerifyError) string {
	if ve.Said == "" {
		return ""
	}
	return termsafe.SanitizeLine(fsutil.RedactHome(modelapi.Scrub(ve.Said, r.req.Key)))
}

// printRetry prints a retry's line, with the service's reason grey under it.
func (r *connectRun) printRetry(f summary.Frame, msg, said string) {
	errOut := r.cmd.ErrOrStderr()
	fmt.Fprintf(errOut, "  %s %s\n", f.Mode.Paint(term.RoleDanger, "✗"), wholeField(f, msg))
	if said != "" {
		fmt.Fprintf(errOut, "    %s\n", f.Mode.Paint(term.RoleHint, wholeField(f, "the service said: "+said)))
	}
}

// where names where a model was asked: a vertex block's project and
// location, or the address's host.
func (r *connectRun) where(base string) string {
	if r.req.API == oracle.KindVertex && r.req.Project != "" {
		loc := r.req.Location
		if loc == "" {
			loc = "global"
		}
		return r.req.Project + " at " + loc
	}
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return u.Host
	}
	return base
}

// answeredIn spells a verification's time as the end screen does: 1.4s.
func answeredIn(ms int64) string {
	return fmt.Sprintf("%.1fs", float64(ms)/1000)
}

// writeConnectEnd draws the end screen: the title and running version, the
// provider ready with what answered under it in grey, one line per use, and
// how to change them later; with no use, the one command that sets one.
func writeConnectEnd(w io.Writer, f summary.Frame, tree []string, provider string, keyed bool, answered []string, set *oracle.UsesResult) {
	m := f.Mode
	version := core.Version
	if version == "" {
		version = "dev"
	}
	mark, arrow := "✓", "→"
	if f.ASCII {
		mark, arrow = "+", "->"
	}
	field := func(s string) string { return termsafe.Sanitize(s) }
	if len(tree) > 0 {
		for _, l := range tree {
			fmt.Fprintln(w, l)
		}
	} else {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "  %s  %s\n", m.Paint(term.RoleTitle, "abcd ahoy connect"), m.Paint(term.RoleMode, field(version)))
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "  %s %s\n", m.Paint(term.RolePositive, mark), m.Paint(term.RoleTitle, field(provider)+" is ready"))
	for _, a := range answered {
		fmt.Fprintf(w, "    %s\n", m.Paint(term.RoleHint, field(a)))
	}
	fmt.Fprintln(w)
	// A use left unchosen loses its routes, one set by hand among them, so
	// each is named by the key that puts it back.
	if set != nil && len(set.Cleared) > 0 {
		fmt.Fprintf(w, "  Routes to %s removed:\n", field(provider))
		for _, c := range set.Cleared {
			fmt.Fprintf(w, "    %s\n", m.Paint(term.RoleHint, field(c)))
		}
		fmt.Fprintln(w)
	}
	if set == nil || len(set.Uses) == 0 {
		fmt.Fprintln(w, "  Not used for anything yet, to use it, run e.g.")
		// The example lists two uses the provider can take, to show a list
		// is comma-separated: readings,notes, or readings,drain for a
		// provider that holds a key (DR5 keeps release notes off it).
		ex := oracle.UsesFor(keyed)
		fmt.Fprintf(w, "  %s\n", m.Paint(term.RoleHint, "abcd ahoy connect "+field(provider)+" --use "+ex[0].Name+","+ex[1].Name))
		return
	}
	labels := map[string]string{}
	for _, u := range oracle.UsesFor(false) {
		labels[u.Name] = u.Label
	}
	for _, u := range set.Uses {
		fmt.Fprintf(w, "  %s %s\n", arrow, field(labels[u]))
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s\n", m.Paint(term.RoleHint, "To change later: Run abcd ahoy connect "+field(provider)+" --use "+strings.Join(set.Uses, ",")))
}

// The seams of the setup's terminal steps beyond the key and the model list:
// the end screen's key, the spinner, and the uses step. Tests replace them.
var (
	connectBackOrDone = func(cmd *cobra.Command) (bool, error) {
		in, ok := cmd.InOrStdin().(*os.File)
		if !ok {
			return false, nil
		}
		return ask.WaitBackOrDone(in)
	}
	connectSpinner    = terminalSpinner
	connectChooseUses = terminalChooseUses
)

// terminalSpinner draws what the setup waits on, with a turning mark, on w
// while it waits; off a terminal it draws nothing.
func terminalSpinner(w io.Writer) func(string) func() {
	f, ok := streamOf(w).(*os.File)
	if !ok || !term.IsTerminal(f) {
		return nil
	}
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return func(what string) func() {
		what = termsafe.Sanitize(what)
		stop := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			t := time.NewTicker(100 * time.Millisecond)
			defer t.Stop()
			for i := 0; ; i++ {
				fmt.Fprintf(f, "\r\x1b[K  %s %s", frames[i%len(frames)], what)
				select {
				case <-stop:
					fmt.Fprint(f, "\r\x1b[K")
					return
				case <-t.C:
				}
			}
		}()
		var once sync.Once
		return func() { once.Do(func() { close(stop); wg.Wait() }) }
	}
}

// terminalChooseUses is the "What should <name> do?" step: a multi-select of
// the uses provider may take, nothing ticked to start.
func terminalChooseUses(cmd *cobra.Command, above []string, provider string, offered []oracle.Use, ticked []string) ([]string, error) {
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return nil, errors.New("the question needs a terminal, and stdin is not one")
	}
	opts := make([]ask.MultiOption, len(offered))
	for i, u := range offered {
		opts[i] = ask.MultiOption{Value: u.Name, Label: u.Label, Note: u.Note}
	}
	errOut := cmd.ErrOrStderr()
	f := summaryFrame(errOut, false)
	return ask.MultiSelect(in, errOut, above, "What should "+termsafe.Sanitize(provider)+" do?", opts, ticked, f.Mode, f.ASCII)
}

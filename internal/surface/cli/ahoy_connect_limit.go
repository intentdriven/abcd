package cli

// ahoy_connect_limit.go is the spending limits of a provider account
// (iss-2612181504252516, part one; itd-2612232132490271): the one question
// connect asks for a metered account, its weekly limit; the flags that set the
// day's, the week's, the month's and a run's (limitFlags); and the re-run for a
// block already connected that sets or changes the week's. The figures are kept
// in the spending block of the person's machine config
// (~/.abcd.noindex/config.json), under the account's name and nowhere else: a
// committed file never sets anybody's spending. --limits-to and --clear-limits
// see to figures kept under a name no provider has any more. With no answer an
// account has no weekly limit and nothing is written. One call is held to them, a
// build's connected review on a keyed account of an admitted kind (holdsReview),
// and every screen says which holds for its account.
//
// Like --use, a limit is the person's own choice, so each of these flags is
// refused off a terminal: a mistake filter (adr-42), not a wall.
//
// Figures that stand under a new provider's name are drawn, and hold only once the
// person agrees to them (agreeToKept).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// limitAnswer is what the limit question was answered with: Keep leaves what
// is set as it is, an amount sets it, and neither is no weekly limit (USD nil,
// Keep false).
type limitAnswer struct {
	USD  *float64
	Keep bool
}

// Rows of the limit question.
const (
	limitKeep = "#keep"
	limitNone = "#none"
)

// limitQuestion is the account whose week is asked: what it is called, its figure
// in force, whether one stands that cannot be used, and whether its figures hold
// a build's connected review.
type limitQuestion struct {
	Provider string
	Current  *float64
	Unusable bool
	Held     bool
}

// connectAskLimit asks the limit step; tests replace it.
var connectAskLimit = terminalAskLimit

// limitView is the limit as the JSON says it, USD absent where none is set.
type limitView struct {
	USD *float64 `json:"usd,omitempty"`
	// Setting is the key the limit is kept under.
	Setting string `json:"setting"`
}

// otherLimits is what every JSON that sets or shows a limit says beside the
// week's: the other figures, those that stand in the file and cannot be used, what
// a figure does today, the environment variable the key is kept in, by name alone,
// and, for a Vertex account, the prices its models have.
type otherLimits struct {
	Daily       *float64                        `json:"daily_limit_usd,omitempty"`
	Monthly     *float64                        `json:"monthly_limit_usd,omitempty"`
	Run         *float64                        `json:"run_limit_usd,omitempty"`
	Unusable    map[string]oracle.UnusableLimit `json:"unusable_limits,omitempty"`
	Note        string                          `json:"limits_note,omitempty"`
	KeyVariable string                          `json:"key_variable,omitempty"`
	Prices      *pricesView                     `json:"prices,omitempty"`
}

func (r *connectRun) otherLimits(p oracle.Provider) otherLimits {
	return otherLimits{Daily: p.DailyLimitUSD, Monthly: p.MonthlyLimitUSD, Run: p.RunLimitUSD, Unusable: p.UnusableLimits,
		Note: limitsNoteOf(p), KeyVariable: keyVariable(r.req.Roots.Home, p.Key), Prices: pricesOf(p)}
}

// limitsNow is a provider's limits in force, as the JSON of a run that only
// changes limits says them.
type limitsNow struct {
	Provider    string   `json:"provider"`
	WeeklyLimit *float64 `json:"weekly_limit_usd"`
	otherLimits
}

func (r *connectRun) limitsNow(p oracle.Provider) limitsNow {
	v := limitViewOf(p)
	return limitsNow{Provider: p.Name, WeeklyLimit: v.USD, otherLimits: r.otherLimits(p)}
}

// limitOutput is the JSON of a run that only sets limits.
type limitOutput struct {
	limitsNow
	Wrote []string `json:"wrote"`
}

// movedOutput is the JSON of --limits-to and --clear-limits: the name the figures
// were kept under and the provider they are now, with its limits in force, none
// where they were taken out.
type movedOutput struct {
	Entry   string `json:"entry"`
	MovedTo string `json:"moved_to,omitempty"`
	*limitsNow
	Wrote []string `json:"wrote"`
}

// limitFlag is a flag that sets one spending figure.
type limitFlag struct {
	name, key string
	// what is the figure in the flag's own description.
	what string
}

// limitFlags are the flags that set a figure, one for each oracle.LimitFigures
// key.
var limitFlags = []limitFlag{
	{"daily-limit", oracle.DailyLimitKey, "the most the provider may spend in a UTC day, in US dollars (a figure such as 0.50, or default to clear it: there is none unless you set one)"},
	{"weekly-limit", oracle.WeeklyLimitKey, "the most the provider may spend in a week, in US dollars (a figure such as 2.50, or default to clear it: there is none unless you set one)"},
	{"monthly-limit", oracle.MonthlyLimitKey, "the most the provider may spend in a UTC month, in US dollars (a figure such as 8.00, or default to clear it: there is none unless you set one)"},
	{"run-limit", oracle.RunLimitKey, "the most one run may spend on the provider, in US dollars (a figure such as 1.00, or default to clear it: there is none unless you set one)"},
}

// givenLimit is a limit flag as the person typed it.
type givenLimit struct {
	limitFlag
	text string
}

// addLimitFlags declares the flags that set a figure and returns what reads the
// ones given.
func addLimitFlags(cmd *cobra.Command) func() []givenLimit {
	texts := make([]string, len(limitFlags))
	for i, f := range limitFlags {
		kept := "asked and kept now; on a vertex provider with a key it holds a build's connected review, and no other call yet"
		switch f.key {
		case oracle.DailyLimitKey, oracle.MonthlyLimitKey:
			kept = "kept now; on a vertex provider with a key it holds a build's connected review, and no other call yet"
		case oracle.RunLimitKey:
			kept = "read now, and no call is held by it yet"
		}
		cmd.Flags().StringVar(&texts[i], f.name, "", f.what+"; "+kept+"; "+
			"kept only in "+limitHome()+", never in a repository; on a provider already configured, changes only its limits, "+
			"with no key and no call; a provider that holds no key spends nothing and takes none; the person's own choice, so refused off a terminal")
	}
	return func() []givenLimit {
		var given []givenLimit
		for i, f := range limitFlags {
			if cmd.Flags().Changed(f.name) {
				given = append(given, givenLimit{f, texts[i]})
			}
		}
		return given
	}
}

// parseLimit reads a limit flag or a typed answer: an amount in US dollars, a
// leading $ allowed, or "default", which clears the setting (nil).
func parseLimit(s string) (*float64, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "default") {
		return nil, nil
	}
	v, err := strconv.ParseFloat(strings.TrimPrefix(s, "$"), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 100000 {
		return nil, fmt.Errorf("%q is not a limit: give an amount in US dollars above 0 and at most 100000, such as 2.50, or default to clear it",
			termsafe.Sanitize(s))
	}
	return &v, nil
}

// holdsReview says whether p's day, week and month figures hold a call abcd
// makes: a build's connected review, which reserves on the spend ledger
// (spendlimit) and goes to a provider of an admitted kind that names a key. No
// other call reserves on it yet.
func holdsReview(p oracle.Provider) bool { return p.Key != "" && oracle.ConnectedAdmits(p.Kind()) }

// heldForReview is said beside every statement of such a provider's figures, and
// notEnforced beside every other's: the limit is asked and kept, and nothing
// refuses on it yet.
const (
	heldForReview = " (holds a build's connected review, and no other call yet)"
	notEnforced   = " (kept for now, not yet enforced)"
)

// runNotHeld is said beside the figure for one run, which no launch reads yet.
const runNotHeld = " (read, and no call is held by it yet)"

// limitsNote and limitsNoteHeld are both, as the JSON says them.
const (
	limitsNote     = "the day, week and month figures are kept for now and not yet enforced; the figure for one run is read, and no call is held by it yet"
	limitsNoteHeld = "the day, week and month figures hold a build's connected review, and no other call yet; the figure for one run is read, and no call is held by it yet"
)

func limitsNoteOf(p oracle.Provider) string {
	if holdsReview(p) {
		return limitsNoteHeld
	}
	return limitsNote
}

// usdSpelled is a dollar amount as the screens spell it: with the cents, and with
// as many decimals more as it has, so a small figure is never shown as another.
func usdSpelled(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if _, decimals, _ := strings.Cut(s, "."); len(decimals) < 2 {
		s = strconv.FormatFloat(v, 'f', 2, 64)
	}
	return "$" + s
}

// limitLines are the lines that say p's figures in force, the week's first and
// always there, saying so where none is set. A figure that stands and cannot be
// used is said in its own place. A Vertex account's lines say what the figure for
// one run does whether or not it has one.
func limitLines(p oracle.Provider) []string {
	var out []string
	kept, noWeek := notEnforced, "no weekly limit is set; calls are not held to a limit yet"
	if holdsReview(p) {
		kept, noWeek = heldForReview, "no weekly limit is set, so a build's connected review is not sent; no other call is held to a limit yet"
	}
	for _, l := range []struct{ key, name, after string }{
		{oracle.WeeklyLimitKey, "weekly limit", kept},
		{oracle.DailyLimitKey, "daily limit", kept},
		{oracle.MonthlyLimitKey, "monthly limit", kept},
		{oracle.RunLimitKey, "limit for one run", runNotHeld},
	} {
		usd, err := p.LimitUSD(l.key)
		switch {
		case err != nil:
			out = append(out, l.name+": "+err.Error()+l.after)
		case usd != nil:
			out = append(out, l.name+" "+usdSpelled(*usd)+l.after)
		case l.key == oracle.RunLimitKey && p.Kind() == oracle.KindVertex:
			out = append(out, l.name+": none set"+l.after)
		case l.key != oracle.WeeklyLimitKey:
		default:
			out = append(out, noWeek)
		}
	}
	return out
}

// accountLines are the lines beneath p's limits that say what they rest on: the
// environment variable its key is kept in, and the prices of its models.
func (r *connectRun) accountLines(p oracle.Provider) []string {
	return linesOfAccount(p, keyVariable(r.req.Roots.Home, p.Key))
}

// newAccountLines are accountLines for p, a provider this run has yet to set up.
// The credential store holds its variable only once the setup has run, so the
// variable is the one the request takes the key from, and there is none where
// the setup is to keep the key itself.
func (r *connectRun) newAccountLines(p oracle.Provider) []string {
	env := ""
	if r.req.Home == oracle.KeyHomeExternal {
		env = r.req.Pointer.Env
	}
	return linesOfAccount(p, env)
}

// linesOfAccount is accountLines with the key kept in the variable env, "" for
// none.
func linesOfAccount(p oracle.Provider, env string) []string {
	var out []string
	if env != "" {
		out = append(out, "the key is kept in the environment variable "+env)
	}
	return append(out, pricesOf(p).lines()...)
}

// limitViewOf is p's weekly limit in force. One that stands and cannot be used is
// no figure.
func limitViewOf(p oracle.Provider) *limitView {
	v := &limitView{Setting: spendlimit.SettingKey(p.Name)}
	if usd, err := p.LimitUSD(oracle.WeeklyLimitKey); err == nil {
		v.USD = usd
	}
	return v
}

// inForce is provider as the configuration holds it now, after a write.
func (r *connectRun) inForce(provider string) (oracle.Provider, error) {
	cfg, err := oracle.LoadAPI(r.req.Roots)
	if err != nil {
		return oracle.Provider{}, err
	}
	p, ok := cfg.Provider(provider)
	if !ok {
		return oracle.Provider{}, fmt.Errorf("provider %s is no longer configured", provider)
	}
	return p, nil
}

// limitOnlyRerun reports whether the run is `abcd ahoy connect <name>` at a
// terminal with nothing else said, which on a block already connected offers to
// set or change its limit.
func (r *connectRun) limitOnlyRerun() bool {
	q := r.req
	return r.atTerminal && !r.asJSON && !r.useGiven && len(r.limits) == 0 && r.args != nil && len(r.args) == 1 &&
		q.API == "" && q.BaseURL == "" && q.Project == "" && q.Location == "" && len(q.Models) == 0 &&
		q.Home == "" && q.KeyName == "" && q.StreamUsage == nil && !r.apiGiven
}

// readLimits reads the limit flags given into the request: refused off a
// terminal, since what a provider may spend is the person's own choice, and
// refused where one is no figure.
func (r *connectRun) readLimits() error {
	figures := oracle.LimitFigures{}
	for _, g := range r.limits {
		usd, err := parseLimit(g.text)
		if err != nil {
			return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: --"+g.name+" "+termsafe.Sanitize(err.Error()))
		}
		figures[g.key] = usd
	}
	first := "--" + r.limits[0].name
	if !r.atTerminal {
		return refused(2, refusal.AhoyUseOutsideATerminal, "abcd ahoy connect: "+first+" sets what a provider may spend, and that is the person's own choice; "+
			"run the command in your own terminal. Nothing was written")
	}
	if r.req.Provider == "" {
		return refused(2, refusal.UsageMissingArgument, "abcd ahoy connect: "+first+" needs the provider's name")
	}
	r.req.Limits = figures
	return nil
}

// setLimitOnly is the limit flags, or the re-run, on a provider already
// connected: its figures are set or changed and nothing else is asked, read or
// called. asking is the re-run, which asks the week's. Keeping what is set is no
// write, whatever it equals.
func (r *connectRun) setLimitOnly(p oracle.Provider, asking bool) error {
	if !p.Metered() {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(p.Name)+" holds no key and is not a Vertex block, "+
			"so it spends nothing and has no spending limit; nothing was written")
	}
	// No figure is asked for, or written to, an entry no command can put right.
	if bad := p.LimitsByHand(); bad != nil {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(bad.Error())+"; nothing was written")
	}
	figures := r.req.Limits
	if asking {
		ans, err := r.askWeek(p, nil)
		switch {
		case errors.Is(err, ask.ErrBack), errors.Is(err, ask.ErrInterrupted):
			fmt.Fprintln(r.cmd.ErrOrStderr(), "  nothing was written")
			return nil
		case err != nil:
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+p.Name+"'s weekly limit was not asked: "+termsafe.Sanitize(err.Error()))
		}
		if !ans.Keep {
			figures = oracle.LimitFigures{oracle.WeeklyLimitKey: ans.USD}
		}
	}
	out := limitOutput{Wrote: []string{}}
	if len(figures) > 0 {
		changed, err := oracle.SetLimits(r.req.Roots, p.Name, figures)
		if err != nil {
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		if changed {
			out.Wrote = []string{limitHome()}
		}
		if p, err = r.inForce(p.Name); err != nil {
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: the limits were written, and could not be read back: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
	}
	out.limitsNow = r.limitsNow(p)
	return render(r.cmd.OutOrStdout(), r.asJSON, out, func(w io.Writer) { r.writeLimits(w, p, "") })
}

// writeLimits draws a run that only changed limits: p's figures in force under
// what was done, the week's beside p's name where nothing else was. A week that
// cannot be used is marked as a fault, never as done.
func (r *connectRun) writeLimits(w io.Writer, p oracle.Provider, done string) {
	f := summaryFrame(w, false)
	mark, ascii, role := "✓", "+", term.RolePositive
	lines := limitLines(p)
	if done == "" {
		done, lines = p.Name+": "+lines[0], lines[1:]
		if _, err := p.LimitUSD(oracle.WeeklyLimitKey); err != nil {
			mark, ascii, role = "✗", "x", term.RoleDanger
		}
	}
	if f.ASCII {
		mark = ascii
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s %s\n", f.Mode.Paint(role, mark), f.Mode.Paint(term.RoleTitle, termsafe.Sanitize(done)))
	lines = append(lines, "kept in "+limitHome()+", never in a repository")
	for _, l := range append(lines, r.accountLines(p)...) {
		fmt.Fprintf(w, "    %s\n", f.Mode.Paint(term.RoleHint, termsafe.Sanitize(l)))
	}
}

// askWeek asks p's weekly limit, offering what is in force, under what the limit
// rests on. One that stands and cannot be used is named above it, and the question
// then offers to leave the file as it is.
func (r *connectRun) askWeek(p oracle.Provider, above []string) (limitAnswer, error) {
	f := summaryFrame(r.cmd.ErrOrStderr(), false)
	current, err := p.LimitUSD(oracle.WeeklyLimitKey)
	if err != nil {
		fmt.Fprintf(r.cmd.ErrOrStderr(), "  %s\n", wholeField(f, err.Error()))
	}
	lines := r.accountLines(p)
	if p.Kind() == oracle.KindVertex {
		lines = append([]string{"a limit for one run is a setting of its own" + runNotHeld}, lines...)
	}
	for _, l := range lines {
		above = append(above, "  "+f.Mode.Paint(term.RoleHint, wholeField(f, l)))
	}
	if len(lines) > 0 {
		above = append(above, "")
	}
	return connectAskLimit(r.cmd, above, limitQuestion{Provider: p.Name, Current: current, Unusable: err != nil, Held: holdsReview(p)})
}

// strayLimits is --limits-to and --clear-limits: figures kept under a name no
// provider has any more are given to one that has none, or taken out. It starts
// no setup, reads no key and makes no call.
func (r *connectRun) strayLimits() error {
	flag := "--limits-to"
	if r.clearLimits {
		flag = "--clear-limits"
	}
	switch {
	case !r.atTerminal:
		return refused(2, refusal.AhoyUseOutsideATerminal, "abcd ahoy connect: "+flag+" changes what a provider may spend, and that is the person's own choice; "+
			"run the command in your own terminal. Nothing was written")
	case len(r.besideStray) > 0:
		return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: "+flag+" takes the name the limits are kept under and no other flag; take out --"+
			strings.Join(r.besideStray, " and --")+". Nothing was written")
	case r.req.Provider == "":
		return refused(2, refusal.UsageMissingArgument, "abcd ahoy connect: "+flag+" needs the name the limits are kept under")
	case !r.clearLimits && r.limitsTo == "":
		return refused(2, refusal.UsageInvalidFlagValue, "abcd ahoy connect: --limits-to needs the name of the provider that takes the limits")
	}
	out := movedOutput{Entry: r.req.Provider, MovedTo: r.limitsTo}
	var err error
	if r.clearLimits {
		err = oracle.ClearLimits(r.req.Roots, r.req.Provider)
	} else {
		err = oracle.MoveLimits(r.req.Roots, r.req.Provider, r.limitsTo)
	}
	if err != nil {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	out.Wrote = []string{limitHome()}
	if r.clearLimits {
		return render(r.cmd.OutOrStdout(), r.asJSON, out, func(w io.Writer) {
			fmt.Fprintf(w, "\n  the limits kept under %s are taken out of %s\n", wholeField(summaryFrame(w, false), r.req.Provider), limitHome())
		})
	}
	p, err := r.inForce(r.limitsTo)
	if err != nil {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: the limits were moved, and could not be read back: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	now := r.limitsNow(p)
	out.limitsNow = &now
	return render(r.cmd.OutOrStdout(), r.asJSON, out, func(w io.Writer) {
		r.writeLimits(w, p, "the limits kept under "+r.req.Provider+" are "+p.Name+"'s now")
	})
}

func limitHome() string { return abcdhome.Display("config.json") }

// forThisAccount drops what was answered for another account: after going back to
// the name or the kind, the week is asked again and the limits kept under the new
// name are agreed to in their own turn.
func (r *connectRun) forThisAccount() {
	if now := [2]string{r.req.Provider, r.req.API}; r.answeredFor != now {
		if r.limitAsked {
			delete(r.req.Limits, oracle.WeeklyLimitKey)
		}
		r.answeredFor, r.limitAsked, r.req.KeptLimits = now, false, nil
	}
}

// keptUnder is what the person's file keeps under the new provider's name, nil
// where it keeps nothing or cannot be read, which the setup's own check says.
func (r *connectRun) keptUnder() (oracle.Provider, json.RawMessage) {
	p := oracle.Provider{Name: r.req.Provider, API: r.req.API, Key: r.req.Provider}
	cfg, err := oracle.LoadAPI(r.req.Roots)
	if err != nil {
		return p, nil
	}
	return cfg.KeptLimits(p)
}

// agreeToKept draws the figures kept under the new provider's name, and what each
// limit flag given then changes, and asks whether they hold for it. Only a yes, at the person's terminal, takes them over.
func (r *connectRun) agreeToKept(p oracle.Provider, kept json.RawMessage) error {
	errOut := r.cmd.ErrOrStderr()
	f := summaryFrame(errOut, false)
	name := termsafe.Sanitize(p.Name)
	fmt.Fprintf(errOut, "\n  %s\n", f.Mode.Paint(term.RoleTitle, wholeField(f, limitHome()+" keeps limits under "+name+" already:")))
	for _, l := range limitLines(p) {
		fmt.Fprintf(errOut, "    %s\n", f.Mode.Paint(term.RoleHint, wholeField(f, l)))
	}
	for _, g := range r.limits {
		usd, stood := r.req.Limits[g.key], false
		if was, err := p.LimitUSD(g.key); was != nil || err != nil {
			stood = true
		}
		says := "--" + g.name
		switch {
		case usd == nil && !stood:
			continue
		case usd == nil:
			says += " default then takes that figure out"
		case stood:
			says += " then sets " + usdSpelled(*usd) + " in its place"
		default:
			says += " then sets " + usdSpelled(*usd)
		}
		fmt.Fprintf(errOut, "    %s\n", f.Mode.Paint(term.RoleHint, wholeField(f, says)))
	}
	for _, l := range r.newAccountLines(p) {
		fmt.Fprintf(errOut, "    %s\n", f.Mode.Paint(term.RoleHint, wholeField(f, l)))
	}
	yes, err := connectConfirm(r.cmd, "Use these limits for the new "+name+"?")
	if err != nil {
		return err
	}
	if !yes {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: the limits kept as "+oracle.LimitsEntry(p.Name)+" were not agreed to, so nothing was set up and nothing was written; "+
			"give them to the provider they are for with `abcd ahoy connect "+name+" --limits-to <provider>`, or take them out with `abcd ahoy connect "+name+" --clear-limits`")
	}
	r.req.KeptLimits = kept
	return nil
}

// settleLimit is the limit step of a new setup, after the verification: nothing
// where a flag gave the week's figure or the account spends nothing, the question
// at a terminal, or no limit. It returns the provider with its figures in force.
func (r *connectRun) settleLimit(res oracle.ConnectResult) (oracle.Provider, error) {
	readBack := func() (oracle.Provider, error) {
		p, err := r.inForce(res.Provider)
		if err != nil {
			return p, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its limits could not be read back: "+
				termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		return p, nil
	}
	p, err := readBack()
	// Going back past the uses writes the block again with the answer, so the
	// week is asked once in a run.
	_, settled := r.req.Limits[oracle.WeeklyLimitKey]
	if err != nil || !p.Metered() || settled || r.limitAsked || r.wiz == nil {
		return p, err
	}
	ans, err := r.askWeek(p, r.wiz.tree(stepUse))
	r.limitAsked = true
	switch {
	case errors.Is(err, ask.ErrInterrupted), errors.Is(err, ask.ErrBack):
		// ESC or Ctrl-C leaves what is set, or no limit; the account is
		// already set up, so this ends the step, as it does at the uses.
		return p, nil
	case err != nil:
		return p, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its weekly limit was not asked: "+termsafe.Sanitize(err.Error()))
	case ans.Keep:
		return p, nil
	}
	if r.req.Limits == nil {
		r.req.Limits = oracle.LimitFigures{}
	}
	r.req.Limits[oracle.WeeklyLimitKey] = ans.USD
	if _, err := oracle.SetLimits(r.req.Roots, res.Provider, oracle.LimitFigures{oracle.WeeklyLimitKey: ans.USD}); err != nil {
		return p, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its weekly limit was not written: "+
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	return readBack()
}

// terminalAskLimit is the limit question: what is set now when something is, a
// row for no weekly limit, and a typed amount. Where the figure that stands cannot
// be used the question opens on leaving it, so no other figure takes its place
// unless the person chooses one. A typed answer that is not an amount is refused
// and asked again.
func terminalAskLimit(cmd *cobra.Command, above []string, of limitQuestion) (limitAnswer, error) {
	in, _ := cmd.InOrStdin().(*os.File)
	errOut := cmd.ErrOrStderr()
	f := summaryFrame(errOut, false)
	cwd, _ := os.Getwd()
	roots, _ := layered.RootsFor(cwd)
	opts := []question.Option{}
	def := limitNone
	now, none := "what it is now"+notEnforced, "none is set, and calls are not held to a limit yet"
	if of.Held {
		now, none = "what it is now; it holds a build's connected review", "none is set, so a build's connected review is not sent"
	}
	switch {
	case of.Unusable:
		opts = append(opts, question.Option{Value: limitKeep, Label: "Leave it as it is", Meaning: "nothing is written, and the figure in the file still cannot be used"})
		def = limitKeep
	case of.Current != nil:
		opts = append(opts, question.Option{Value: limitKeep, Label: "Keep " + usdSpelled(*of.Current) + " a week", Meaning: now})
		def = limitKeep
	}
	opts = append(opts, question.Option{Value: limitNone, Label: "No weekly limit", Meaning: none})
	for try := 1; ; try++ {
		q := question.Question{ID: "limit", Chip: "Setup", Ask: "What may " + termsafe.Sanitize(of.Provider) + " spend in a week?",
			Options: opts, Typed: "An amount in US dollars, then ENTER", Default: def, Choice: true, Later: backRow,
			Now: "kept only in " + limitHome() + ", never in a repository"}
		got, err := connectPut(ask.Terminal{In: in, Out: errOut, Getenv: os.Getenv, Mode: f.Mode, ASCII: !term.UTF8Locale(os.Getenv),
			Roots: roots, Above: above, Back: true, Erase: true}, question.Ask{Questions: []question.Question{q}})
		switch {
		case errors.Is(err, ask.ErrInterrupted):
			return limitAnswer{}, ask.ErrInterrupted
		case err != nil:
			return limitAnswer{}, err
		case len(got) != 1 || got[0].Later:
			return limitAnswer{}, ask.ErrBack
		}
		switch v := got[0].Value; v {
		case limitKeep:
			return limitAnswer{Keep: true}, nil
		case limitNone:
			return limitAnswer{}, nil
		default:
			usd, perr := parseLimit(v)
			if perr == nil {
				return limitAnswer{USD: usd}, nil
			}
			if try >= connectTries {
				return limitAnswer{}, perr
			}
			fmt.Fprintf(errOut, "  %s %s\n", f.Mode.Paint(term.RoleDanger, "✗"), wholeField(f, perr.Error()))
		}
	}
}

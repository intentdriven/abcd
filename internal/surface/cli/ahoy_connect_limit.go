package cli

// ahoy_connect_limit.go is the weekly spending limit of a provider account
// (iss-2612181504252516, part one): the one question connect asks for a
// metered account, the --weekly-limit flag, and the re-run for a block already
// connected that sets or changes it. The answer is kept in the person's
// machine config (~/.abcd.noindex/config.json) as oracle.api.<name>.weekly_limit_usd,
// beside that account's block and nowhere else: a committed file never sets
// anybody's spending. With no answer a Vertex account has the shipped default
// of one US dollar a week (spendlimit.DefaultWeeklyUSD, the person's ruling
// for Vertex alone, dcn-2612181503259527); any other metered account has no
// default, nothing is written, and its route stays refused until a limit is set
// (adr-2611011231015519).
//
// Like --use, the limit is the person's own choice, so --weekly-limit is refused
// off a terminal: a mistake filter (adr-42), not a wall.
//
// The routes that will refuse a start once the week's limit is reached call
// spendlimit.Check; none does yet (the runner's launches and `abcd land
// review` come in later parts of the issue).

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"time"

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
// is set as it is, an amount sets it, and neither takes the shipped default
// (USD nil, Keep false).
type limitAnswer struct {
	USD  *float64
	Keep bool
}

// Rows of the limit question.
const (
	limitKeep    = "#keep"
	limitDefault = "#default"
)

// connectAskLimit asks the limit step; tests replace it.
var connectAskLimit = terminalAskLimit

// limitView is the limit as the JSON says it. Only a Vertex account has the
// shipped default (dcn-2612181503259527); any other metered account with no
// limit has none (USD absent) and is refused until one is set, which Refused
// says.
type limitView struct {
	USD     *float64 `json:"usd,omitempty"`
	Default bool     `json:"default"`
	Refused bool     `json:"refused_until_set,omitempty"`
	// Setting is the key the limit is kept under, WeekStarts the UTC Monday
	// the week began, and SpentMicroUSD what the ledger holds for the week
	// (micro-dollars): the limit is kept, not enforced, and the ledger shows
	// what a route would be held to.
	Setting       string `json:"setting"`
	WeekStarts    string `json:"week_starts"`
	SpentMicroUSD int64  `json:"spent_micro_usd"`
}

// limitOutput is the JSON of a run that only sets the limit.
type limitOutput struct {
	Provider    string   `json:"provider"`
	WeeklyLimit *float64 `json:"weekly_limit_usd"`
	IsDefault   bool     `json:"default"`
	Refused     bool     `json:"refused_until_set,omitempty"`
	Wrote       []string `json:"wrote"`
}

// parseLimit reads a --weekly-limit or a typed answer: an amount in US
// dollars, a leading $ allowed, or "default", which clears the setting (nil):
// a Vertex account then has the shipped default.
func parseLimit(s string) (*float64, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "default") {
		return nil, nil
	}
	v, err := strconv.ParseFloat(strings.TrimPrefix(s, "$"), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 100000 {
		return nil, fmt.Errorf("%q is not a weekly limit: give an amount in US dollars above 0 and at most 100000, such as 2.50, or default to clear it",
			termsafe.Sanitize(s))
	}
	return &v, nil
}

// notEnforced is said beside every statement of the limit until a route calls
// the spend ledger (spendlimit): the limit is asked and kept, and nothing
// refuses on it yet.
const notEnforced = " (kept for now, not yet enforced)"

// usdSpelled is a dollar amount as the screens spell it.
func usdSpelled(v float64) string { return fmt.Sprintf("$%.2f", v) }

// limitLine is the end screen's grey line for the limit in force. With none
// set, a Vertex account has the shipped default; any other account is refused
// until a limit is set.
func limitLine(usd *float64, vertex bool) string {
	switch {
	case usd != nil:
		return "weekly limit " + usdSpelled(*usd) + notEnforced
	case vertex:
		return "weekly limit " + usdSpelled(spendlimit.DefaultWeeklyUSD) + ", the default" + notEnforced
	}
	return "no weekly limit yet: a route is refused on this account until one is set" + notEnforced
}

// withWeek adds what the ledger holds for provider this week to the view.
func (v *limitView) withWeek(roots layered.Roots, provider string) *limitView {
	v.Setting = spendlimit.SettingKey(provider)
	v.WeekStarts = spendlimit.WeekStart(time.Now()).Format("2006-01-02")
	if s, err := spendlimit.New(roots).Spent(provider); err == nil {
		v.SpentMicroUSD = s
	}
	return v
}

func limitViewOf(usd *float64, vertex bool) *limitView {
	switch {
	case usd != nil:
		return &limitView{USD: usd}
	case vertex:
		d := spendlimit.DefaultWeeklyUSD
		return &limitView{USD: &d, Default: true}
	}
	return &limitView{Refused: true}
}

// metered reports whether a block that holds a key (or a Vertex block) spends
// money: a server on this machine that takes no key does not.
func meteredBlock(p oracle.Provider) bool { return p.Key != "" || p.Kind() == oracle.KindVertex }

// limitOnlyRerun reports whether the run is `abcd ahoy connect <name>` at a
// terminal with nothing else said, which on a block already connected offers to
// set or change its limit.
func (r *connectRun) limitOnlyRerun() bool {
	q := r.req
	return r.atTerminal && !r.asJSON && !r.useGiven && !r.limitGiven && r.args != nil && len(r.args) == 1 &&
		q.API == "" && q.BaseURL == "" && q.Project == "" && q.Location == "" && len(q.Models) == 0 &&
		q.Home == "" && q.KeyName == "" && q.StreamUsage == nil && !r.apiGiven
}

// setLimitOnly is --weekly-limit, or the re-run, on a provider already
// connected: its limit is set or changed and nothing else is asked, read or
// called. asking is the re-run, which asks.
func (r *connectRun) setLimitOnly(p oracle.Provider, asking bool) error {
	if !meteredBlock(p) {
		return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(p.Name)+" holds no key and is not a Vertex block, "+
			"so it spends nothing and has no weekly limit; nothing was written")
	}
	usd := r.limit
	vertex := p.Kind() == oracle.KindVertex
	if asking {
		ans, err := connectAskLimit(r.cmd, nil, p.Name, p.WeeklyLimitUSD, vertex)
		switch {
		case errors.Is(err, ask.ErrBack), errors.Is(err, ask.ErrInterrupted):
			fmt.Fprintln(r.cmd.ErrOrStderr(), "  nothing was written")
			return nil
		case err != nil:
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+p.Name+"'s weekly limit was not asked: "+termsafe.Sanitize(err.Error()))
		}
		if ans.Keep {
			usd = p.WeeklyLimitUSD
		} else {
			usd = ans.USD
		}
	}
	out := limitOutput{Provider: p.Name, Wrote: []string{}}
	if !sameLimit(usd, p.WeeklyLimitUSD) {
		if err := oracle.SetWeeklyLimit(r.req.Roots, p.Name, usd); err != nil {
			return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		out.Wrote = []string{abcdhome.Display("config.json")}
	}
	v := limitViewOf(usd, vertex).withWeek(r.req.Roots, p.Name)
	out.WeeklyLimit, out.IsDefault, out.Refused = v.USD, v.Default, v.Refused
	return render(r.cmd.OutOrStdout(), r.asJSON, out, func(w io.Writer) {
		f := summaryFrame(w, false)
		mark := "✓"
		if f.ASCII {
			mark = "+"
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "  %s %s\n", f.Mode.Paint(term.RolePositive, mark), f.Mode.Paint(term.RoleTitle, termsafe.Sanitize(p.Name)+": "+limitLine(usd, vertex)))
		fmt.Fprintf(w, "    %s\n", f.Mode.Paint(term.RoleHint, "kept in "+limitHome()+" beside the block, never in a repository"))
	})
}

// sameLimit reports whether two limits are the same figure, or both unset.
func sameLimit(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func limitHome() string { return abcdhome.Display("config.json") }

// settleLimit is the limit step of a new setup, after the verification: the
// answer a flag gave, the question at a terminal, or the default. It adds the
// limit's line to answered and returns the limit in force.
func (r *connectRun) settleLimit(res oracle.ConnectResult) (*float64, error) {
	if res.KeyHome == oracle.KeyHomeNone && r.req.API != oracle.KindVertex {
		return nil, nil
	}
	if r.limitGiven || r.wiz == nil {
		return r.limit, nil
	}
	if r.limitAsked {
		// Going back past the uses wrote the block again, with the answer.
		return r.limit, nil
	}
	ans, err := connectAskLimit(r.cmd, r.wiz.tree(stepUse), res.Provider, nil, r.req.API == oracle.KindVertex)
	switch {
	case errors.Is(err, ask.ErrInterrupted), errors.Is(err, ask.ErrBack):
		// ESC or Ctrl-C leaves the default, as no answer does; the account is
		// already set up, so this ends the step, as it does at the uses.
	case err != nil:
		return nil, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its weekly limit was not asked: "+termsafe.Sanitize(err.Error()))
	default:
		r.limit = ans.USD
	}
	r.limitAsked = true
	if r.limit != nil {
		r.req.WeeklyLimitUSD = r.limit
		if err := oracle.SetWeeklyLimit(r.req.Roots, res.Provider, r.limit); err != nil {
			return nil, refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+res.Provider+" is set up, and its weekly limit was not written: "+
				termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
	}
	return r.limit, nil
}

// terminalAskLimit is the limit question: what is set now when something is, a
// row for no answer, and a typed amount. The no-answer row is the shipped
// default of one US dollar for a Vertex account (vertex) and, for any other
// account, no limit, which leaves it refused until one is set. A typed answer
// that is not an amount is refused and asked again.
func terminalAskLimit(cmd *cobra.Command, above []string, provider string, current *float64, vertex bool) (limitAnswer, error) {
	in, _ := cmd.InOrStdin().(*os.File)
	errOut := cmd.ErrOrStderr()
	f := summaryFrame(errOut, false)
	cwd, _ := os.Getwd()
	roots, _ := layered.RootsFor(cwd)
	opts := []question.Option{}
	def := limitDefault
	if current != nil {
		opts = append(opts, question.Option{Value: limitKeep, Label: "Keep " + usdSpelled(*current) + " a week", Meaning: "what it is now"})
		def = limitKeep
	}
	if vertex {
		opts = append(opts, question.Option{Value: limitDefault, Label: usdSpelled(spendlimit.DefaultWeeklyUSD) + " a week", Meaning: "the shipped default, used when you set none" + notEnforced})
	} else {
		opts = append(opts, question.Option{Value: limitDefault, Label: "No limit yet", Meaning: "a route is refused on this account until you set one" + notEnforced})
	}
	for try := 1; ; try++ {
		q := question.Question{ID: "limit", Chip: "Setup", Ask: "What may " + termsafe.Sanitize(provider) + " spend in a week?",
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
		case limitDefault:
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

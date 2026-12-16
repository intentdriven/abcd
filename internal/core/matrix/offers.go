package matrix

// offers.go is what this machine's configured models may do in an experiment
// (spc-2612160118357936 step 8): each model is put to the lab's own checks, in
// one role at a time, so whatever a screen offers is what a plan takes and
// what a launch would start, and a model that cannot be used carries the
// lab's own reason.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// ModelOffer is one model a provider block of this machine lists, or that the
// person's subscription brings, and what it may do in an experiment.
type ModelOffer struct {
	// Model is the route <provider>/<model>, and Name the model's own part.
	Model, Name string
	// Route is where it runs, as a screen names it: local, or its provider's
	// block. Detail is what is known of it there, "" for nothing: a local
	// model's quantisation, or the person's price for one copy.
	Route, Detail string
	// CostPerCopy is the person's own price for one copy of a metered model,
	// nil where they set none.
	CostPerCopy *Money
	// Reviewer and Builder are the two roles.
	Reviewer, Builder Seat
}

// Seat is one role a model is asked for: the runner it would run in, or, where
// the lab refuses it there, no runner and the reason.
type Seat struct {
	Runner, Reason string
}

// seatRunners is the order the runners are tried in for a role, the first that
// takes the model being its seat. A reviewer runs only where the lab confines
// it. Builders run in opencode where they can, so that a comparison is of
// models and not of harnesses.
var seatRunners = map[Role][]string{
	RoleReviewer: {runner.Claude, runner.OpenCode},
	RoleBuilder:  {runner.OpenCode, runner.Claude},
}

// ModelOffers is every model this machine's provider blocks list, as an
// experiment on a machine of cores cores may use it. Each is asked of the
// plan's own checks and of the launch's question before it claims a copy
// (runner.Config.CellReady), so a model with no pin, with no key, refused by
// the allowlist or that the lab cannot confine says so here and not after the
// yes; and one that spends says so where it has no price or the machine no
// cap. The notes are for the front door to print.
func ModelOffers(ctx context.Context, repoRoot string, cores int) ([]ModelOffer, []string, error) {
	roots, notes := layered.RootsFor(repoRoot)
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		return nil, notes, err
	}
	limit, err := resolveCap(roots, nil)
	if err != nil {
		return nil, notes, err
	}
	prices, more, err := costsPerCopy(roots)
	notes = append(notes, more...)
	if err != nil {
		return nil, notes, err
	}
	cfg, err := runner.Load(roots)
	if err != nil {
		return nil, notes, err
	}
	o := offering{repoRoot: repoRoot, cores: cores, roots: roots, api: api, limit: limit, runners: map[Role][]string{}, ready: map[string]error{}}
	for role, names := range seatRunners {
		for _, n := range names {
			if _, on := cfg.Runner(n); on {
				o.runners[role] = append(o.runners[role], n)
			}
		}
		if len(o.runners[role]) == 0 {
			// The lab's own refusal of a runner that is not enabled.
			o.runners[role] = names[:1]
		}
	}
	var out []ModelOffer
	for _, p := range api.Providers() {
		for _, name := range p.Models {
			m := ModelOffer{Model: p.Name + "/" + name, Name: name, Route: p.Name}
			if price, ok := prices[m.Model]; ok {
				m.CostPerCopy, m.Detail = &price, "~$"+strconv.FormatFloat(price.Amount, 'f', max(2, decimals(price.Amount)), 64)+" a try"
			}
			if api.IsLocal(p.Name) {
				m.Route, m.CostPerCopy, m.Detail = string(SourceLocal), nil, ""
				if pin, ok := api.LocalPinFor(p.Name, name); ok {
					m.Detail = pin.Quantisation
				}
			}
			m.Reviewer, m.Builder = o.seat(ctx, RoleReviewer, m), o.seat(ctx, RoleBuilder, m)
			if err := ctx.Err(); err != nil {
				return nil, notes, err
			}
			out = append(out, m)
		}
	}
	return out, notes, nil
}

// decimals is how many places an amount under a cent needs to show its first
// figure, 0 for any other.
func decimals(amount float64) int {
	n := 0
	for ; amount > 0 && amount < 0.01 && n < 12; n++ {
		amount *= 10
	}
	if n == 0 {
		return 0
	}
	return n + 2
}

// probeCell is the id of the one cell a model is asked about in.
const probeCell = "model"

// offering is the machine every model is asked of.
type offering struct {
	repoRoot string
	cores    int
	roots    layered.Roots
	api      *oracle.APIConfig
	limit    ResolvedCap
	runners  map[Role][]string
	// ready is the launch's answer by runner and provider, whose key and
	// address it is about, so many models of one block ask it once.
	ready map[string]error
}

// seat is m in role: the first runner the lab takes it on, or the first
// runner's reason.
func (o offering) seat(ctx context.Context, role Role, m ModelOffer) Seat {
	why := ""
	for _, r := range o.runners[role] {
		err := o.ask(ctx, role, r, m)
		if err == nil {
			return Seat{Runner: r}
		}
		if why == "" {
			// The probe's own cell id is no name the person gave.
			why = strings.TrimPrefix(strings.TrimPrefix(err.Error(), "cell "+probeCell+": "), "runner: ")
		}
	}
	return Seat{Reason: why}
}

// ask puts m on runner r to the plan of a run with that one cell in role, as
// an experiment would declare it, then to the launch.
func (o offering) ask(ctx context.Context, role Role, r string, m ModelOffer) error {
	route, err := RunnerRoute(role, r, m.Model)
	if err != nil {
		return err
	}
	loadCap := ExperimentLoadCap(o.cores)
	cell := Cell{ID: probeCell, Route: route, CostPerCopy: m.CostPerCopy}
	d := Declaration{SchemaVersion: DeclarationSchema, Name: "what one model may do", Concurrency: 1, LoadCap: &loadCap,
		Tasks: []Task{{ID: "item", Kind: KindCode, Intent: "itd-1"}}, Repeats: Repeats{Pilot: MinPilot, Max: MinPilot},
		Builders: []Cell{cell}}
	if role == RoleReviewer {
		d.Builders, d.Reviewers = []Cell{{ID: "host", Route: "host"}}, []Cell{cell}
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	p, err := buildPlan(PlanInputs{Declaration: raw, API: o.api, CheckRoute: routeCheck(o.roots), Cap: o.limit, Cores: o.cores})
	if err != nil {
		return err
	}
	i := slices.IndexFunc(p.Cells, func(c PlannedCell) bool { return c.Role == role })
	if p.Cells[i].Source.Metered() && m.CostPerCopy == nil {
		return fmt.Errorf("it spends money, and you have set no price for one copy of it: set %s in %s, with an entry for %s",
			CostPerCopyKey, layered.Config.MachineOrigin(), clip(m.Model))
	}
	provider, _, _ := strings.Cut(m.Model, "/")
	key := r + " " + provider
	if _, asked := o.ready[key]; !asked {
		o.ready[key] = o.launches(ctx, d, p.Cells[i].pin())
	}
	return o.ready[key]
}

// launches asks what a launch, and an experiment before it is recorded
// (cellReady), ask of the same cell, configured by the same function.
func (o offering) launches(ctx context.Context, d Declaration, pin CellPin) error {
	cfg, err := personsCells(o.repoRoot, d)(pin)
	if err != nil {
		return err
	}
	return cfg.CellReady(ctx, loopRole[pin.Role], o.repoRoot)
}

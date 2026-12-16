package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
)

// host is where the experiment runs, which no answer may name: the checkout,
// the account's home, the abcd that drives it and the machine's cores.
type host struct {
	RepoRoot, Home      string
	Executable, Version string
	Cores               int
}

// estimate is what the Start screen says of an experiment's size.
type estimate struct {
	// Tries is every copy a builder makes; a review is none.
	Tries int
	// CeilingMinutes is the longest the tries may take, not a forecast.
	CeilingMinutes int
	// Cost is the person's prices over every try and its review, nil where a
	// model that spends has none: an unknown cost never reads as no cost.
	Cost *matrix.Money
}

// prepared is an experiment ready to start: its lab minted and checked, and
// the plan whose digest is the person's to say yes to. Nothing is recorded or
// launched until start, and one that is not started is discarded.
type prepared struct {
	Plan     matrix.Plan
	Estimate estimate
	// Notes are the configuration reader's, for the front door to print.
	Notes []string

	host        host
	lab         string
	declaration []byte
}

// prepare turns the answers into a plan in a lab of the experiment's own. The
// plan is built once before the lab is minted, so answers this machine
// refuses leave no lab behind, and again in the lab, whose id its digest
// covers. Whatever fails once the lab is minted discards it.
func prepare(h host, a answers) (prepared, error) {
	if err := a.check(); err != nil {
		return prepared{}, err
	}
	decl, err := h.declaration(a)
	if err != nil {
		return prepared{}, err
	}
	if _, notes, err := matrix.PlanExperiment(h.RepoRoot, a.Commit, decl, h.Cores); err != nil {
		return prepared{Notes: notes}, err
	}
	m, err := lab.MintExperiment(h.RepoRoot, "how do "+a.title()+"?", a.Commit)
	if err != nil {
		return prepared{}, err
	}
	minted()
	p := prepared{host: h, lab: m.ID, declaration: decl}
	if p.Plan, p.Notes, err = p.planInLab(); err != nil {
		if derr := p.discard(); derr != nil {
			err = fmt.Errorf("%w; and the lab made for the experiment is not cleared away: %w", err, derr)
		}
		return prepared{Notes: p.Notes}, err
	}
	p.Estimate = estimateOf(a, p.Plan)
	return p, nil
}

// planInLab checks the experiment's lab and builds its plan there. A check
// that fails is named with its reason, since the lab, and the finding the
// preflight wrote in it, are discarded.
func (p prepared) planInLab() (matrix.Plan, []string, error) {
	res, err := lab.Preflight(p.host.RepoRoot, p.lab)
	if errors.Is(err, lab.ErrHalted) {
		var why []string
		for _, c := range res.Checks {
			if !c.OK {
				why = append(why, c.ID+": "+c.Detail)
			}
		}
		return matrix.Plan{}, nil, fmt.Errorf("%w: the lab made for the experiment is refused by its preflight: %s", lab.ErrHalted, strings.Join(why, "; "))
	}
	if err != nil {
		return matrix.Plan{}, nil, err
	}
	return matrix.PlanExperimentIn(p.host.RepoRoot, p.lab, p.declaration, p.host.Cores)
}

// minted is a test's seam: called once the lab is minted, before its checks.
var minted = func() {}

// start records the run and launches its copies, with approve the digest of
// the plan the person said yes to: the plan is built again, and one that
// changed since it was shown starts nothing. recorded, where given, is called
// once, when the run is recorded and its copies handed off and before any is
// launched; start returns when every copy has ended or ctx does. An error
// after the run was recorded comes with its record.
func (p prepared) start(ctx context.Context, approve string, recorded func(matrix.RunRecord)) (matrix.RunRecord, matrix.LaunchResult, error) {
	h := p.host
	rec, _, err := matrix.StartExperiment(h.RepoRoot, p.lab, p.declaration, approve, h.Cores, h.Executable, h.Version,
		&matrix.Launcher{RepoRoot: h.RepoRoot, Home: h.Home})
	if err != nil {
		return rec, matrix.LaunchResult{}, err
	}
	if recorded != nil {
		recorded(rec)
	}
	res, err := matrix.LaunchExperiment(ctx, h.RepoRoot, h.Home, rec.Lab, rec.RunID)
	return rec, res, err
}

// discard clears away the experiment's lab, the clone in it and all, where it
// was not started: a front door calls it on every way out between prepare and
// a run being recorded. A lab a run is recorded in is refused and kept.
func (p prepared) discard() error { return lab.DiscardExperiment(p.host.RepoRoot, p.lab) }

// title says what is compared, in one bounded line.
func (a answers) title() string {
	return fmt.Sprintf("%d builders compare on %s", len(a.Builders), count(len(a.Work), "item"))
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// declaration writes checked answers as the matrix declaration they ask for.
// Every copy is a pilot copy: the run is never sized past the tries chosen.
func (h host) declaration(a answers) ([]byte, error) {
	roots, _ := layered.RootsFor(h.RepoRoot)
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		return nil, err
	}
	ids := newCellIDs()
	levels := map[string]string{}
	cell := func(prefix string, role matrix.Role, m modelAnswer) matrix.Cell {
		id := ids.next(prefix, m.Model)
		if m.Level != "" {
			levels[id] = m.Level
		}
		return matrix.Cell{ID: id, Route: m.route(role), CostPerCopy: m.CostPerCopy}
	}
	d := matrix.Declaration{
		SchemaVersion: matrix.DeclarationSchema,
		Name:          a.title(),
		Repeats:       matrix.Repeats{Pilot: a.Tries, Max: a.Tries, QuickLook: a.Tries < matrix.MinPilot},
		Experiment:    &matrix.Experiment{LimitMinutes: a.LimitMinutes, Metrics: []matrix.Metric{}},
	}
	for _, w := range a.Work {
		d.Tasks = append(d.Tasks, matrix.Task{ID: w.ID, Kind: matrix.KindCode, Intent: w.ID})
	}
	local, remote := false, map[string]bool{}
	for _, m := range a.Builders {
		d.Builders = append(d.Builders, cell("", matrix.RoleBuilder, m))
		if p := provider(m.Model); api.IsLocal(p) {
			local = true
		} else {
			remote[p] = true
		}
	}
	d.Reviewers = []matrix.Cell{cell("reviewer-", matrix.RoleReviewer, a.Reviewer)}
	// The run's concurrency bounds its remote copies together: one for each
	// provider, so none waits on another's queue.
	d.Concurrency = max(1, len(remote))
	if local {
		n := max(1, h.Cores/4)
		d.LoadCap = &n
		d.Experiment.Metrics = append(d.Experiment.Metrics, a.Metrics...)
	}
	if len(levels) > 0 {
		d.Experiment.Levels = levels
	}
	return json.Marshal(d)
}

// provider is the provider block a model's route runs through.
func provider(model string) string {
	p, _, _ := strings.Cut(model, "/")
	return p
}

// maxCellSlug bounds the part of a cell's id its model's name gives.
const maxCellSlug = 40

// cellIDs names an experiment's cells after their models, each id once.
type cellIDs struct{ taken map[string]bool }

func newCellIDs() *cellIDs { return &cellIDs{taken: map[string]bool{}} }

func (c *cellIDs) next(prefix, model string) string {
	_, name, _ := strings.Cut(model, "/")
	slug := recordid.Slug(name, maxCellSlug)
	if slug == "" {
		slug = "model"
	}
	base := prefix + slug
	id := base
	for n := 2; c.taken[id]; n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	c.taken[id] = true
	return id
}

// estimateOf sizes the experiment a asks for from the plan made of it. The
// local builders' tries run one after another and each remote provider's
// beside them, so the time is the larger of the local tries and the busiest
// provider's, each try at its limit. A reviewer reads every try once.
func estimateOf(a answers, p matrix.Plan) estimate {
	perBuilder := len(a.Work) * a.Tries
	e := estimate{Tries: perBuilder * len(a.Builders)}
	price := map[string]*matrix.Money{a.Reviewer.route(matrix.RoleReviewer): a.Reviewer.CostPerCopy}
	for _, m := range a.Builders {
		price[m.route(matrix.RoleBuilder)] = m.CostPerCopy
	}
	lanes := map[string]int{}
	total, known := 0.0, true
	for _, c := range p.Cells {
		copies := e.Tries
		if c.Role == matrix.RoleBuilder {
			copies = perBuilder
			lane := c.Provider
			if c.Source == matrix.SourceLocal {
				lane = ""
			}
			lanes[lane] += copies
			e.CeilingMinutes = max(e.CeilingMinutes, lanes[lane]*a.LimitMinutes)
		}
		if !c.Source.Metered() {
			continue
		}
		if m := price[c.Route]; m != nil {
			total += m.Amount * float64(copies)
		} else {
			known = false
		}
	}
	if known {
		e.Cost = &matrix.Money{Amount: math.Round(total*100) / 100, Unit: "usd"}
	}
	return e
}

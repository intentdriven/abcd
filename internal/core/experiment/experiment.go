package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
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
	// CeilingMinutes is the longest the tries may take, not a forecast: the
	// local ones one after another beside the remote ones, which wait for each
	// other on one provider, and all of them where one takes turns (takesTurns).
	CeilingMinutes int
	// Cost is the person's prices over every try and its review: a plan with a
	// model that spends and has none is refused.
	Cost matrix.Money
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
// plan is built before the lab is minted (declaration), so answers this machine
// refuses leave no lab behind, and again in the lab, whose id its digest
// covers. Each cell is then asked whether it can run here, since a run that is
// recorded keeps its lab. Whatever fails once the lab is minted discards it.
func prepare(ctx context.Context, h host, a answers) (prepared, error) {
	if err := a.check(); err != nil {
		return prepared{}, err
	}
	if a.NoReviews {
		if err := h.noReviewer(ctx); err != nil {
			return prepared{}, err
		}
	}
	decl, notes, err := h.declaration(a)
	if err != nil {
		return prepared{Notes: notes}, err
	}
	if err := h.readable(ctx, a); err != nil {
		return prepared{Notes: notes}, err
	}
	m, err := lab.MintExperiment(h.RepoRoot, "how do "+a.title()+"?", a.Commit)
	if err != nil {
		return prepared{}, err
	}
	minted()
	p := prepared{host: h, lab: m.ID, declaration: decl}
	if p.Plan, p.Notes, err = p.planInLab(); err == nil {
		err = matrix.ExperimentReady(ctx, h.RepoRoot, decl, p.Plan)
	}
	if err != nil {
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
// launched; start returns when every copy has ended and the reviewer has been
// asked about each one it can read, or ctx does. An error after the run was
// recorded comes with its record.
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

// findings is what the run rec found, for the screen that ends the experiment:
// res is what start answered with it.
func (p prepared) findings(rec matrix.RunRecord, res matrix.LaunchResult) (matrix.Findings, error) {
	return matrix.ReadFindings(p.host.RepoRoot, rec.Lab, rec.RunID, res)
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

// declaration writes checked answers as the matrix declaration they ask for,
// and plans it, so answers this machine refuses are refused here. Which models
// are local, and which remote ones share a provider, is read from a first
// plan's own cells and never from an answer's text, since the plan is what the
// run is held to. The repository's own check is read at the commit and carried
// in it, so the person's yes covers the command that scores the tries. Every
// copy is a pilot copy: the run is never sized past the tries chosen. The
// notes are the configuration reader's.
func (h host) declaration(a answers) ([]byte, []string, error) {
	check, err := matrix.ExperimentCheck(h.RepoRoot, a.Commit)
	if err != nil {
		return nil, nil, err
	}
	// A load cap is declared for the first plan, which takes one whether or
	// not a cell is local.
	loadCap := matrix.ExperimentLoadCap(h.Cores)
	d := matrix.Declaration{
		SchemaVersion: matrix.DeclarationSchema,
		Name:          a.title(),
		Repeats:       matrix.Repeats{Pilot: a.Tries, Max: a.Tries, QuickLook: a.Tries < matrix.MinPilot},
		Concurrency:   1,
		LoadCap:       &loadCap,
		Experiment:    &matrix.Experiment{LimitMinutes: a.LimitMinutes, Metrics: []matrix.Metric{}, Levels: map[string]string{}, Check: check},
	}
	for _, w := range a.Work {
		d.Tasks = append(d.Tasks, matrix.Task{ID: w.ID, Kind: matrix.KindCode, Intent: w.ID})
	}
	ids := newCellIDs()
	cell := func(prefix string, role matrix.Role, m modelAnswer) (matrix.Cell, error) {
		route, err := matrix.RunnerRoute(role, m.Runner, m.Model)
		id := ids.next(prefix, m.Model)
		if m.Level != "" {
			d.Experiment.Levels[id] = m.Level
		}
		return matrix.Cell{ID: id, Route: route, CostPerCopy: m.CostPerCopy}, err
	}
	for _, m := range a.Builders {
		c, err := cell("", matrix.RoleBuilder, m)
		if err != nil {
			return nil, nil, err
		}
		d.Builders = append(d.Builders, c)
	}
	if !a.NoReviews {
		reviewer, err := cell("reviewer-", matrix.RoleReviewer, a.Reviewer)
		if err != nil {
			return nil, nil, err
		}
		d.Reviewers = []matrix.Cell{reviewer}
	}

	_, first, notes, err := h.plan(a.Commit, d)
	if err != nil {
		return nil, notes, err
	}
	local, remote := false, map[string]bool{}
	for _, c := range first.Cells {
		switch {
		case c.Role != matrix.RoleBuilder:
		case c.Source == matrix.SourceLocal:
			local = true
		default:
			remote[c.Provider] = true
		}
	}
	// The run's concurrency bounds its remote copies together: one for each
	// provider, so none waits on another's queue.
	d.Concurrency = max(1, len(remote))
	if local {
		d.Experiment.Metrics = append(d.Experiment.Metrics, a.Metrics...)
	} else {
		d.LoadCap = nil
	}
	raw, _, notes, err := h.plan(a.Commit, d)
	return raw, notes, err
}

// plan is the plan of d at commit, in no lab yet, with the bytes it was made
// from.
func (h host) plan(commit string, d matrix.Declaration) ([]byte, matrix.Plan, []string, error) {
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, matrix.Plan{}, nil, err
	}
	p, notes, err := matrix.PlanExperiment(h.RepoRoot, commit, raw, h.Cores)
	return raw, p, notes, err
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
// provider's, each try at its limit; where one metered builder takes turns with
// the others (takesTurns), all their tries count as one provider's. A reviewer
// reads every try once, none before the last metered try is in, so no try waits
// for a reading; the readings' own time is not counted.
func estimateOf(a answers, p matrix.Plan) estimate {
	perBuilder := len(a.Work) * a.Tries
	e := estimate{Tries: perBuilder * len(a.Builders)}
	type chosen struct {
		role          matrix.Role
		runner, model string
	}
	price := map[chosen]*matrix.Money{{matrix.RoleReviewer, a.Reviewer.Runner, a.Reviewer.Model}: a.Reviewer.CostPerCopy}
	for _, m := range a.Builders {
		price[chosen{matrix.RoleBuilder, m.Runner, m.Model}] = m.CostPerCopy
	}
	lanes, metered, turns := map[string]int{}, 0, false
	total := 0.0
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
			if c.Source.Metered() {
				metered, turns = metered+copies, turns || takesTurns(c)
			}
		}
		if m := price[chosen{c.Role, c.Runner, c.Model}]; c.Source.Metered() && m != nil {
			total += m.Amount * float64(copies)
		}
	}
	if turns {
		e.CeilingMinutes = max(e.CeilingMinutes, metered*a.LimitMinutes)
	}
	e.Cost = matrix.Money{Amount: math.Round(total*100) / 100, Unit: "usd"}
	return e
}

// takesTurns reports whether a metered try on c keeps every other metered one
// from starting: its harness reports its cost only at its end, so it holds all
// that is left of the spending cap until then, whichever provider the others
// are on.
func takesTurns(c matrix.PlannedCell) bool {
	return c.Source.Metered() && runner.CostReportOf(c.Runner) == runner.CostAtEnd
}

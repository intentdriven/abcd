package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// Host is where the experiment runs, which no answer may name: the checkout,
// the account's home, the abcd that drives it and the machine's cores.
type Host struct {
	RepoRoot, Home      string
	Executable, Version string
	Cores               int
}

// Estimate is what the Start screen says of an experiment's size.
type Estimate struct {
	// Tries is every copy a builder makes; a review is none.
	Tries int
	// CeilingMinutes is the longest the tries may take, not a forecast: the
	// local ones one after another beside the remote ones, which wait for each
	// other on one provider, and all of them where one takes turns (takesTurns).
	CeilingMinutes int
	// Cost is the person's prices over every try and its review: a plan with a
	// model that spends and has none is refused.
	Cost matrix.Money
	// TryLimits is the money limit each metered builder that reports its cost
	// only at a try's end is handed for one try (takesTurns).
	TryLimits []TryLimit
}

// TryLimit is one builder's money limit for one try, in USD.
type TryLimit struct {
	Model string
	USD   float64
}

// Prepared is an experiment ready to start: its lab minted and checked, and
// the plan whose digest is the person's to say yes to. Nothing is recorded or
// launched until Start, and one that is not started is discarded.
type Prepared struct {
	Plan     matrix.Plan
	Estimate Estimate
	// Notes are the configuration reader's, for the front door to print.
	Notes []string

	host        Host
	lab         string
	declaration []byte
	// first is the check's run on the frozen commit, nil until CheckFirst.
	first *matrix.FirstCheck
}

// CheckFirst runs the repository's own check once on the frozen commit, after
// the person's yes and before anything is paid, and is nil where the plan has
// none. A run that failed starts nothing until it is accepted
// (matrix.FirstCheck.Accept).
func (p *Prepared) CheckFirst(ctx context.Context) (*matrix.FirstCheck, error) {
	f, err := p.runFirstCheck(ctx, p.Plan.Digest)
	p.first = f
	return f, err
}

func (p Prepared) runFirstCheck(ctx context.Context, approve string) (*matrix.FirstCheck, error) {
	return matrix.RunFirstCheck(ctx, p.host.RepoRoot, p.host.Home, p.lab, p.declaration, approve, p.host.Cores)
}

// Prepare turns the answers into a plan in a lab of the experiment's own. The
// plan is built before the lab is minted (declaration), so answers this machine
// refuses leave no lab behind, and again in the lab, whose id its digest
// covers. Each cell is then asked whether it can run here, since a run that is
// recorded keeps its lab. Whatever fails once the lab is minted discards it.
func Prepare(ctx context.Context, h Host, a Answers) (Prepared, error) {
	if err := a.check(); err != nil {
		return Prepared{}, err
	}
	if a.NoReviews {
		if err := h.noReviewer(ctx); err != nil {
			return Prepared{}, err
		}
	}
	decl, notes, err := h.declaration(a)
	if err != nil {
		return Prepared{Notes: notes}, err
	}
	if err := h.readable(ctx, a); err != nil {
		return Prepared{Notes: notes}, err
	}
	m, err := lab.MintExperiment(h.RepoRoot, "how do "+a.title()+"?", a.Commit)
	if err != nil {
		return Prepared{}, err
	}
	minted()
	p := Prepared{host: h, lab: m.ID, declaration: decl}
	if p.Plan, p.Notes, err = p.planInLab(); err == nil {
		err = matrix.ExperimentReady(ctx, h.RepoRoot, decl, p.Plan)
	}
	if err != nil {
		if derr := p.Discard(); derr != nil {
			err = fmt.Errorf("%w; and the lab made for the experiment is not cleared away: %w", err, derr)
		}
		return Prepared{Notes: p.Notes}, err
	}
	p.Estimate = estimateOf(a, p.Plan)
	return p, nil
}

// planInLab checks the experiment's lab and builds its plan there. A check
// that fails is named with its reason, since the lab, and the finding the
// preflight wrote in it, are discarded.
func (p Prepared) planInLab() (matrix.Plan, []string, error) {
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

// Start records the run and launches its copies, with approve the digest of
// the plan the person said yes to: the plan is built again, and one that
// changed since it was shown starts nothing. recorded, where given, is called
// once, when the run is recorded and its copies handed off and before any is
// launched; Start returns when every copy has ended and the reviewer has been
// asked about each one it can read, or ctx does. An error after the run was
// recorded comes with its record. reading, where given, is called at most once,
// when every copy is in and the reviewer still has some to read.
func (p Prepared) Start(ctx context.Context, approve string, recorded func(matrix.RunRecord), reading func()) (matrix.RunRecord, matrix.LaunchResult, error) {
	h := p.host
	first := p.first
	if first == nil && p.Plan.DeclaredCheck != nil {
		var err error
		if first, err = p.runFirstCheck(ctx, approve); err != nil {
			return matrix.RunRecord{}, matrix.LaunchResult{}, err
		}
	}
	rec, _, err := matrix.StartExperiment(h.RepoRoot, p.lab, p.declaration, approve, h.Cores, h.Executable, h.Version,
		&matrix.Launcher{RepoRoot: h.RepoRoot, Home: h.Home}, first)
	if err != nil {
		return rec, matrix.LaunchResult{}, err
	}
	if recorded != nil {
		recorded(rec)
	}
	res, err := matrix.LaunchExperiment(ctx, h.RepoRoot, h.Home, rec, reading)
	return rec, res, err
}

// Findings is what the run rec found, for the screen that ends the experiment:
// res is what Start answered with it.
func (p Prepared) Findings(rec matrix.RunRecord, res matrix.LaunchResult) (matrix.Findings, error) {
	return matrix.ReadFindings(p.host.RepoRoot, rec.Lab, rec.RunID, res)
}

// Bundle packs each scored try's copy of the project into one file and deletes
// the copy, once its task's review has been asked for (matrix.BundleScored): a
// copy whose review did not come is packed too. It answers with the copies that
// could not be packed, which stay as they are. ctx ends it: the copy being
// packed and the ones after it stay whole, what was packed stays packed, and
// the error is ctx's.
func (p Prepared) Bundle(ctx context.Context, rec matrix.RunRecord) ([]matrix.BundledCopy, error) {
	copies, err := matrix.BundleScored(ctx, p.host.RepoRoot, p.host.Home, rec.Lab, rec.RunID)
	return slices.DeleteFunc(copies, func(c matrix.BundledCopy) bool { return c.State != matrix.BundleKept }), err
}

// Discard clears away the experiment's lab, the clone in it and all, where it
// was not started: a front door calls it on every way out between Prepare and
// a run being recorded. A lab a run is recorded in is refused and kept.
func (p Prepared) Discard() error { return lab.DiscardExperiment(p.host.RepoRoot, p.lab) }

// Kept is how many of a launch's tries were made and have their result: one
// stopped before its end, refused, held back by the spending cap or that an
// outage kept from its model is none of them.
func Kept(res matrix.LaunchResult) int {
	n := 0
	for _, c := range res.Copies {
		if c.State == matrix.HandOffLaunched && c.Status != "" && c.Status != matrix.StatusNotStarted {
			n++
		}
	}
	return n
}

// title says what is compared, in one bounded line.
func (a Answers) title() string {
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
func (h Host) declaration(a Answers) ([]byte, []string, error) {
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
		t := matrix.Task{ID: w.ID, Kind: matrix.KindCode, Intent: w.ID}
		if h, ok := a.Hidden[w.ID]; ok {
			t.HiddenTests, t.TestCommand = h.Folder, slices.Clone(h.Command)
		}
		d.Tasks = append(d.Tasks, t)
	}
	ids := newCellIDs()
	cell := func(prefix string, role matrix.Role, m ModelAnswer) (matrix.Cell, error) {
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
	for _, m := range a.reviewers() {
		c, err := cell("reviewer-", matrix.RoleReviewer, m)
		if err != nil {
			return nil, nil, err
		}
		d.Reviewers = append(d.Reviewers, c)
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
func (h Host) plan(commit string, d matrix.Declaration) ([]byte, matrix.Plan, []string, error) {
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
func estimateOf(a Answers, p matrix.Plan) Estimate {
	perBuilder := len(a.Work) * a.Tries
	e := Estimate{Tries: perBuilder * len(a.Builders)}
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
		m := price[chosen{c.Role, c.Runner, c.Model}]
		if m != nil && c.Role == matrix.RoleBuilder && takesTurns(c) {
			e.TryLimits = append(e.TryLimits, TryLimit{Model: c.Model, USD: matrix.TryLimit(m.Amount)})
		}
		if c.Source.Metered() && m != nil {
			total += m.Amount * float64(copies)
		}
	}
	if turns {
		e.CeilingMinutes = max(e.CeilingMinutes, metered*a.LimitMinutes)
	}
	e.Cost = matrix.Money{Amount: math.Round(total*100) / 100, Unit: "usd"}
	return e
}

// takesTurns reports whether a metered try on c may keep every other metered
// one from starting: its harness reports its cost only at its end, so it holds
// up to five times its price until then, all that is left of the spending cap
// where that is less, whichever provider the others are on.
func takesTurns(c matrix.PlannedCell) bool {
	return c.Source.Metered() && runner.CostReportOf(c.Runner) == runner.CostAtEnd
}

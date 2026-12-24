package matrix

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// A matrix run starts only once the person has seen its plan and said yes to
// it (acceptance criterion 1, decisions 12 and 17). The plan names, before
// anything runs or spends: how many copies each cell makes, the expected cost
// by source against the cap, the load cap, the time, and the judges the run
// needs. Building it reads the declaration and this machine's configuration
// and nothing else: no network call, no price fetched (decision 12), nothing
// written.

// PlannedCell is one cell as the plan resolved it: its role, the source its
// route reaches (decision 2), and the runner and model it asks for.
type PlannedCell struct {
	Cell   string `json:"cell"`
	Role   Role   `json:"role"`
	Route  string `json:"route"`
	Source Source `json:"source"`
	Runner string `json:"runner"`
	Model  string `json:"model"`
	// Provider is the oracle provider block the model is asked of, "" for a
	// host cell.
	Provider string `json:"provider,omitempty"`
	// ProviderPin is an OpenRouter cell's pin and LocalPin a local cell's,
	// read from this machine's configuration, so the plan the person sees
	// names exactly what each copy is held to (decision 6).
	ProviderPin *ProviderPin `json:"provider_pin,omitempty"`
	LocalPin    *LocalPin    `json:"local_pin,omitempty"`
	// Thinking is the thinking level the cell was set to, "" where none was
	// chosen and it runs as its route does by itself.
	Thinking string `json:"thinking,omitempty"`
}

// pin is the cell as the plan holds it, which a run records with what it finds
// of its settings and harness.
func (c PlannedCell) pin() CellPin {
	return CellPin{Cell: c.Cell, Role: c.Role, Source: c.Source, Route: c.Route, Runner: c.Runner, Model: c.Model,
		ProviderPin: c.ProviderPin, LocalPin: c.LocalPin}
}

// Copies is how many copies the run makes: every cell does every task, the
// pilot's repeats first, and the run is sized up to at most Max repeats
// (decision 8). The person consents to the most.
type Copies struct {
	PilotTotal int            `json:"pilot_total"`
	MaxTotal   int            `json:"max_total"`
	MaxByCell  map[string]int `json:"max_by_cell"`
}

// SourceCost is the expected cost of the cells from one source at the most
// copies the run may make. Expected is nil when the source is not metered, or
// when a metered cell declared no cost per copy; Note then says so.
type SourceCost struct {
	Source   Source `json:"source"`
	Metered  bool   `json:"metered"`
	Expected *Money `json:"expected,omitempty"`
	Note     string `json:"note,omitempty"`
}

// Estimate is the run's time: a bound when every cell declares its minutes per
// copy, otherwise known after the pilot (decision 35).
type Estimate struct {
	BoundMinutes *float64 `json:"bound_minutes,omitempty"`
	Note         string   `json:"note"`
}

// JudgeNeed is who judges one task and how many of them it needs (decisions
// 21, 22, 26): a code task is judged by its hidden tests and the reviewer
// models; a writing task by people, each ranking at most eight copies so that
// every pair of models meets; a check by the person and, where one is
// declared, the proposer cell outside the matrix.
type JudgeNeed struct {
	Task  string   `json:"task"`
	Kind  TaskKind `json:"kind"`
	Who   string   `json:"who"`
	Count int      `json:"count"`
	Note  string   `json:"note,omitempty"`
}

// HiddenTestsConsent is one code task's hidden tests as the plan shows them:
// the folder they are read from, the command that runs them, and the sentence
// saying what abcd does with that command.
type HiddenTestsConsent struct {
	Task    string   `json:"task"`
	Folder  string   `json:"folder"`
	Command []string `json:"command"`
	Consent string   `json:"consent"`
}

// Plan is what the person consents to.
type Plan struct {
	Lab            string        `json:"lab"`
	FrozenCommit   string        `json:"frozen_commit"`
	Declaration    ContentRef    `json:"declaration"`
	Cells          []PlannedCell `json:"cells"`
	Copies         Copies        `json:"copies"`
	Cost           []SourceCost  `json:"cost"`
	SpendCap       *Money        `json:"spend_cap"`
	SpendCapOrigin string        `json:"spend_cap_origin"`
	// LoadCap is the cores the local cells may load, nil with no local cell;
	// Cores is this machine's count it is held below (decision 12).
	LoadCap     *int        `json:"load_cap"`
	Cores       int         `json:"cores"`
	Concurrency int         `json:"concurrency"`
	Time        Estimate    `json:"time"`
	Judges      []JudgeNeed `json:"judges"`
	// HiddenTests is each code task's hidden tests the declaration names,
	// with the line the person consents to: abcd runs each copy's code with
	// that command (decision 9). Absent where no task names any.
	HiddenTests []HiddenTestsConsent `json:"hidden_tests,omitempty"`
	// DeclaredCheck is the repository's own check, which scores an
	// experiment's code tasks that name no hidden tests, with the line the
	// person consents to. Absent where it scores none.
	DeclaredCheck *DeclaredCheckConsent `json:"declared_check,omitempty"`
	// Digest is the sha256 of the plan with Digest left blank: consent names
	// it, so a plan that changed after it was shown is never started.
	Digest string `json:"digest"`
}

// PlanInputs is what a plan is built from. CheckRoute is the runner
// configuration's own check of one cell's route (an enabled runner, a model its
// provider lists, no claude for a pinned model), the front door's to supply,
// so building the plan changes no configuration.
type PlanInputs struct {
	Lab          string
	FrozenCommit string
	Declaration  []byte
	API          *oracle.APIConfig
	CheckRoute   func(oracle.FlagRoute) error
	Cap          ResolvedCap
	Cores        int
}

// maxJudgeSubset is the most copies one judge ranks (decision 21).
const maxJudgeSubset = 8

// judgeFloor is the fewest judges whose rankings are pooled; below it each
// judge's ranking is reported on its own (decision 26).
const judgeFloor = 3

// buildPlan builds and checks a matrix run's plan. Everything it refuses is
// refused before anything is written: a declaration that does not parse, a
// cell route the grammar or the runner configuration refuses, a cell on a
// runner that does not name its model, a provider the allowlist denies, a
// metered cell with no cap, a local cell with no load cap or one at or above
// the cores.
func buildPlan(in PlanInputs) (Plan, error) {
	d, err := parseDeclaration(in.Declaration)
	if err != nil {
		return Plan{}, err
	}
	if in.API == nil || in.CheckRoute == nil {
		return Plan{}, fmt.Errorf("the plan needs this machine's provider configuration and route check")
	}
	if in.Cores < 1 {
		return Plan{}, fmt.Errorf("the core count %d is not a machine's", in.Cores)
	}
	p := Plan{
		Lab: in.Lab, FrozenCommit: in.FrozenCommit,
		Declaration: contentOf("declaration.json", in.Declaration),
		Concurrency: d.Concurrency, Cores: in.Cores,
		SpendCap: in.Cap.Cap, SpendCapOrigin: in.Cap.Origin,
	}
	metered, local := false, false
	for _, c := range d.cells() {
		pc, err := resolveCell(c, in.API, in.CheckRoute)
		if err != nil {
			return Plan{}, fmt.Errorf("cell %s: %w", c.ID, err)
		}
		if pc.Thinking, err = cellLevel(d, pc, in.API); err != nil {
			return Plan{}, fmt.Errorf("cell %s: %w", c.ID, err)
		}
		p.Cells = append(p.Cells, pc)
		metered = metered || pc.Source.Metered()
		local = local || pc.Source == SourceLocal
	}
	if metered && p.SpendCap == nil {
		return Plan{}, fmt.Errorf("a cell spends money, and no spending cap is named: give the run one in spend_cap, or set %s in %s; abcd never supplies one", CapKey, layered.Config.MachineOrigin())
	}
	if local {
		if d.LoadCap == nil {
			return Plan{}, fmt.Errorf("a cell runs a local model, and the declaration names no load_cap; name the cores it may load, below this machine's %d", in.Cores)
		}
		if *d.LoadCap >= in.Cores {
			return Plan{}, fmt.Errorf("load_cap %d is not below this machine's %d cores; leave cores for the system", *d.LoadCap, in.Cores)
		}
		lc := *d.LoadCap
		p.LoadCap = &lc
	}
	p.Copies = copiesOf(d)
	p.Cost = costOf(d, p.Cells, p.Copies)
	p.Time = planTime(d, p.Cells, p.Copies)
	p.Judges = judgesOf(d)
	p.HiddenTests = hiddenTestsOf(d)
	p.DeclaredCheck = declaredCheckOf(d)
	if p.Digest, err = p.digest(); err != nil {
		return Plan{}, err
	}
	return p, nil
}

// resolveCell resolves one cell's route to its source (decision 2). host is the
// host leg, the one model run in the host's own harness; a runner route parses
// by the runner rung's grammar for the cell's own role and always names its
// model: a runner's machine model can change between the plan and the run,
// the plan names each cell's source before consent, and every runner, claude's
// bare one on its API key among them, is a route that can spend.
func resolveCell(c roleCell, api *oracle.APIConfig, check func(oracle.FlagRoute) error) (PlannedCell, error) {
	pc := PlannedCell{Cell: c.ID, Role: c.role, Route: c.Route}
	if c.Route == "host" {
		pc.Source, pc.Model = SourceHost, "host"
		return pc, nil
	}
	routes, err := oracle.ParseRunnerRoutes([]string{c.Route}, []string{string(c.role)})
	if err != nil {
		return PlannedCell{}, declaredRoute(c.Route, err)
	}
	fr := routes[0]
	if err := judgeUnpinned(c, fr, api); err != nil {
		return PlannedCell{}, err
	}
	if err := check(fr); err != nil {
		return PlannedCell{}, plainRefusal{declaredRoute(c.Route, err), plainRoute(fr, api, err)}
	}
	pc.Runner, pc.Model = fr.Runner, fr.Model
	if fr.Model == "" {
		return PlannedCell{}, fmt.Errorf("the route names runner %s and no model; a matrix cell names its model (@<provider>/<model>), since the runner's own can change before the run", fr.Runner)
	}
	provider, model, ok := strings.Cut(fr.Model, "/")
	if !ok || provider == "" || model == "" {
		return PlannedCell{}, fmt.Errorf("the model %q is not <provider>/<model>", clip(fr.Model))
	}
	if err := api.Admit(provider, model); err != nil {
		return PlannedCell{}, err
	}
	pc.Provider = provider
	switch {
	case api.IsLocal(provider):
		pc.Source = SourceLocal
		lp, ok := api.LocalPinFor(provider, model)
		if !ok {
			return PlannedCell{}, fmt.Errorf("the local model %s on %s has no pin in %s; a local cell is pinned down to its weights", clip(model), clip(provider), layered.Config.MachineOrigin())
		}
		pin := LocalPin(lp)
		pc.LocalPin = &pin
	case api.IsOpenRouter(provider):
		pc.Source = SourceOpenRouter
		op, ok := api.PinFor(provider, model)
		if !ok {
			return PlannedCell{}, fmt.Errorf("the OpenRouter model %s has no provider pin in %s; without one OpenRouter falls back across providers, which changes the cell", clip(model), layered.Config.MachineOrigin())
		}
		if op.AllowFallbacks {
			return PlannedCell{}, fmt.Errorf("the OpenRouter pin for %s allows fallbacks; a matrix cell keeps them off", clip(model))
		}
		pin := ProviderPin(op)
		pc.ProviderPin = &pin
	default:
		pc.Source = SourceProvider
	}
	return pc, nil
}

// copiesOf counts the copies: every builder and reviewer cell does every
// task. A matcher or a proposer makes no copy.
func copiesOf(d Declaration) Copies {
	per := len(d.Tasks)
	c := Copies{MaxByCell: map[string]int{}}
	for _, rc := range d.cells() {
		if rc.role.judge() {
			continue
		}
		c.PilotTotal += per * d.Repeats.Pilot
		c.MaxTotal += per * d.Repeats.Max
		c.MaxByCell[rc.ID] = per * d.Repeats.Max
	}
	return c
}

// usesOf is how often each cell is asked, at the most copies: a builder once
// for each of its copies, a matcher or a proposer once for each check task, and
// a reviewer once for each copy a code task's review asks about, at the most
// every builder's copies and a seeded copy made from each.
func usesOf(d Declaration, copies Copies) map[string]int {
	uses := map[string]int{}
	checks, codes := 0, 0
	for _, t := range d.Tasks {
		switch t.Kind {
		case KindCheck:
			checks++
		case KindCode:
			codes++
		}
	}
	for _, rc := range d.cells() {
		switch {
		case rc.role.judge():
			uses[rc.ID] = checks
		case rc.role == RoleReviewer:
			uses[rc.ID] = 2 * codes * len(d.Builders) * d.Repeats.Max
		default:
			uses[rc.ID] = copies.MaxByCell[rc.ID]
		}
	}
	return uses
}

// costOf is the expected cost by source at the most copies (decision 36): a
// metered cell's declared cost per copy times its uses (usesOf), summed per
// source; a metered source with any cell that declared none is not estimated.
// A judge's cost per copy is its cost per answer.
func costOf(d Declaration, cells []PlannedCell, copies Copies) []SourceCost {
	byID, uses := map[string]Cell{}, usesOf(d, copies)
	for _, rc := range d.cells() {
		byID[rc.ID] = rc.Cell
	}
	sums := map[Source]*SourceCost{}
	var order []Source
	for _, pc := range cells {
		sc, ok := sums[pc.Source]
		if !ok {
			sc = &SourceCost{Source: pc.Source, Metered: pc.Source.Metered()}
			sums[pc.Source] = sc
			order = append(order, pc.Source)
			if sc.Metered {
				sc.Expected = &Money{Unit: "usd"}
			} else {
				sc.Note = "spends nothing a cap bounds"
			}
		}
		if !sc.Metered || sc.Expected == nil {
			continue
		}
		cpc := byID[pc.Cell].CostPerCopy
		if cpc == nil {
			sc.Expected, sc.Note = nil, "not estimated; bounded by your cap"
			continue
		}
		sc.Expected.Amount += cpc.Amount * float64(uses[pc.Cell])
	}
	out := make([]SourceCost, 0, len(order))
	for _, s := range order {
		sc := *sums[s]
		if sc.Expected != nil {
			sc.Expected.Amount = math.Round(sc.Expected.Amount*100) / 100
		}
		out = append(out, sc)
	}
	return out
}

// planTime is the run's time (decision 35): the longest its lanes (lanes.go) take
// to make the most copies, when every cell that makes or reviews them declares
// its minutes per copy; otherwise known after the pilot. The local copies run one
// after another beside the others. Those take at most their minutes shared over
// the concurrency and, since a lane makes one copy at a time, the longest lane's
// on top, and never more than one after another. Where a metered builder's
// harness reports its cost only at its end, no other metered copy may run beside
// it where what is left of the cap is less than it may hold, so all of them are
// counted as one lane, the longer of the two. The reviewers
// read the copies once they are made, one answer at a time. A matcher's or a
// proposer's answer is given after that, as the person judges, so it is not in it.
func planTime(d Declaration, cells []PlannedCell, copies Copies) Estimate {
	planned, uses, turns := map[string]PlannedCell{}, usesOf(d, copies), false
	for _, pc := range cells {
		planned[pc.Cell] = pc
		turns = turns || pc.Role == RoleBuilder && pc.Source.Metered() && costReportOf(pc.Runner) == runner.CostAtEnd
	}
	local, others, longest, reviews := 0.0, 0.0, 0.0, 0.0
	lanes := map[string]float64{}
	for _, rc := range d.cells() {
		if rc.role.judge() {
			continue
		}
		if rc.MinutesPerCopy == nil {
			return Estimate{Note: "known after the pilot"}
		}
		minutes, pc := *rc.MinutesPerCopy*float64(uses[rc.ID]), planned[rc.ID]
		switch {
		case rc.role == RoleReviewer:
			reviews += minutes
		case pc.Source == SourceLocal:
			local += minutes
		default:
			lane := string(pc.Source) + "/" + pc.Provider
			if turns && pc.Source.Metered() {
				lane = "metered"
			}
			others += minutes
			lanes[lane] += minutes
			longest = max(longest, lanes[lane])
		}
	}
	others = min(others, others/float64(max(1, d.Concurrency))+longest)
	b := math.Ceil(max(local, others) + reviews)
	return Estimate{BoundMinutes: &b, Note: "at most, at the most copies; the pilot sizes the repeats"}
}

// judgesOf is who judges each task and how many.
func judgesOf(d Declaration) []JudgeNeed {
	var out []JudgeNeed
	for _, t := range d.Tasks {
		switch t.Kind {
		case KindCode:
			who := "hidden tests"
			if t.scoredByDeclared(d) {
				who = "the repository's declared check"
			}
			out = append(out, JudgeNeed{Task: t.ID, Kind: t.Kind, Who: who + " and the reviewer models", Count: len(d.Reviewers)})
		case KindWriting:
			// Each judge ranks at most eight copies, and every pair of
			// builder models must meet in some judge's subset: one judge for
			// each block of models the judging draws (modelBlocks), never
			// fewer than the floor below which rankings are not pooled.
			n := max(judgeFloor, len(modelBlocks(len(d.Builders))))
			out = append(out, JudgeNeed{Task: t.ID, Kind: t.Kind, Who: "people who have not read the copies, blind to their authors", Count: n,
				Note: fmt.Sprintf("each ranks at most %d copies; with fewer than %d judges each ranking is reported on its own", maxJudgeSubset, judgeFloor)})
		case KindCheck:
			out = append(out, checkJudges(d, t))
		}
	}
	return out
}

// checkJudges is who judges a check task (spec step 9): the person, then the
// proposer cell where one is declared; and what joins the findings no exact
// key joins, the matcher cell, or nothing, when the person declares none.
func checkJudges(d Declaration, t Task) JudgeNeed {
	j := JudgeNeed{Task: t.ID, Kind: t.Kind, Who: "you, with no verdict proposed", Count: 1}
	if d.Proposer != nil {
		j.Who, j.Count = "you, then the proposer cell "+d.Proposer.ID+" outside the matrix", 2
	}
	if d.Matcher != nil {
		j.Who += "; the matcher cell " + d.Matcher.ID + " joins the findings no exact key joins"
		j.Note = "the matcher's agreement is reported on a sample of its pairs you label"
	} else {
		j.Who += "; the findings no exact key joins stay unmatched, each a row of its own"
		j.Note = "no matcher cell is declared, so the matcher's agreement is not estimable"
	}
	if d.Matcher != nil || d.Proposer != nil {
		j.Note += "; a judge is held apart from the builders by its model's name read with its provider, carrier, variant tag and date set aside, so check that the judges' routes above name other models than the builders'"
	}
	for _, c := range []*Cell{d.Matcher, d.Proposer} {
		if c != nil && c.Route != "host" {
			j.Note += "; " + c.ID + " is a runner cell, and its own runner gives its answer when abcd lab matrix launch asks it, with nothing standing in for it where it fails"
		}
	}
	return j
}

// hiddenTestsOf is each code task's hidden tests with the line the person
// consents to.
func hiddenTestsOf(d Declaration) []HiddenTestsConsent {
	var out []HiddenTestsConsent
	for _, t := range d.Tasks {
		if t.Kind != KindCode || t.HiddenTests == "" {
			continue
		}
		out = append(out, HiddenTestsConsent{Task: t.ID, Folder: t.HiddenTests, Command: slices.Clone(t.TestCommand),
			Consent: fmt.Sprintf("abcd will run each copy's code of %s with `%s`, in an export of the copy with the hidden tests from %s added, never in its clone, "+
				"as this account and not sandboxed; a code copy's result is that run's exit status, never the host's report",
				t.ID, commandLine(t.TestCommand), consentQuote(t.HiddenTests))})
	}
	return out
}

// commandLine is a command's words as one line, each word holding anything
// but printable ASCII other than a space or a quote quoted (consentQuote), so
// the person reads where each word ends and what each letter is: a Unicode
// space inside a word, or a letter from another script that looks like an
// ASCII one, is shown as its escape.
func commandLine(words []string) string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w
		if strings.ContainsFunc(w, func(r rune) bool { return r <= ' ' || r > '~' || strings.ContainsRune("\"'`\\", r) }) {
			out[i] = consentQuote(w)
		}
	}
	return strings.Join(out, " ")
}

// consentQuote is s quoted for the consent line: every rune outside ASCII
// escaped, and a backtick too, since the line fences the command in them.
func consentQuote(s string) string {
	return strings.ReplaceAll(strconv.QuoteToASCII(s), "`", `\x60`)
}

// digest is the sha256 of the plan's canonical JSON with Digest blank. A plan
// that does not encode has no digest: consent is given to a digest, so one
// shared by every plan that fails to encode would bind nothing.
func (p Plan) digest() (string, error) {
	p.Digest = ""
	cells := append([]PlannedCell(nil), p.Cells...)
	sort.SliceStable(cells, func(i, j int) bool { return cells[i].Cell < cells[j].Cell })
	p.Cells = cells
	data, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("the plan cannot be encoded, so it has no digest to consent to: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// declaredRoute names the declaration's route as written before a refusal of
// it. The route parser and the runner configuration name a route by its
// position among an invocation's --route values and a part they do not know by
// its length, the form a typed value takes; a matrix cell's route is the
// declaration file's text, so the refusal says which one it is.
func declaredRoute(route string, err error) error {
	return fmt.Errorf("the declared route %q: %w", layered.BoundKey(route), err)
}

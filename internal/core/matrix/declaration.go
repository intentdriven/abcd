package matrix

// declaration.go is the person's matrix (decision 16: everything about a run is
// configurable): the tasks and how each is judged, the builder and reviewer
// cells, the repeats, the load cap, the concurrency and, for a run with a
// metered cell, the spending cap. It is read at a trust boundary, so it is
// decoded strictly through jsonstrict.Decode: a repeated key, a key no field
// names, at any depth, and anything after the document are refused, never
// read last-wins or ignored.

import (
	"errors"
	"fmt"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DeclarationSchema is the declaration's schema version.
const DeclarationSchema = 1

// MaxDeclarationBytes bounds a declaration, the bound the rules overlay holds
// its file to; a larger one is refused before it is parsed.
const MaxDeclarationBytes = 256 << 10

// The pilot's bounds (decision 8): three to five runs a cell estimate the
// spread the repeat count is then sized from. A run of fewer is a quick look,
// and is declared as one (Repeats.QuickLook).
const (
	MinPilot = 3
	MaxPilot = 5
)

// MaxRepeats bounds the repeats a cell may be sized up to. The SOTA note's
// separations needed about 20–113 runs an arm; the bound sits well past that
// and refuses a typo that would plan a run no machine finishes.
const MaxRepeats = 1000

// maxPaths bounds the paths one task names, and maxNameBytes its prose fields.
//
// MaxConcurrency bounds the copies a run makes at once; the run's plan holds it
// to the machine (spec step 2).
const MaxConcurrency = 64

// maxTasks and maxCells bound what one declaration names, so the run record
// built from it fits the bound its lab reads a record back within.
const (
	maxCells     = 64
	maxTasks     = 64
	maxPaths     = 64
	maxNameBytes = 200
	maxCriteria  = 4 << 10
)

// TaskKind is how a task is done and judged (decision 18).
type TaskKind string

const (
	// KindCode is a code feature: built through the runners, judged by
	// hidden tests and reviewer models.
	KindCode TaskKind = "code"
	// KindWriting is a written doc: judged by people, blind.
	KindWriting TaskKind = "writing"
	// KindCheck is a check such as doc fidelity: its copies' findings
	// compared side by side.
	KindCheck TaskKind = "check"
)

// Role is which side of the matrix a cell sits on.
type Role string

const (
	RoleBuilder  Role = "builder"
	RoleReviewer Role = "reviewer"
	// RoleMatcher joins the findings of a check's copies that no exact key
	// joins, and RoleProposer proposes a verdict on each finding once the
	// person's own are locked (spec step 9). Each is a judge outside the
	// matrix: it makes no copy, and it is never one of the builders' models.
	RoleMatcher  Role = "matcher"
	RoleProposer Role = "proposer"
)

// judge reports whether r is a judge outside the matrix, a matcher or a
// proposer, which makes no copy of any task.
func (r Role) judge() bool { return r == RoleMatcher || r == RoleProposer }

// Declaration is the person's matrix.
type Declaration struct {
	SchemaVersion int    `json:"schema_version"`
	Name          string `json:"name"`
	Tasks         []Task `json:"tasks"`
	Builders      []Cell `json:"builders"`
	Reviewers     []Cell `json:"reviewers,omitempty"`
	// Repeats is the pilot and the most each cell may be sized up to; the
	// person consents to the most (spec step 2).
	Repeats Repeats `json:"repeats"`
	// SpendCap is the run's own spending cap, nil when the declaration names
	// none; a run with a metered cell needs one from here or the person's own
	// configuration (decision 17), never a default abcd supplies.
	SpendCap *Money `json:"spend_cap,omitempty"`
	// LoadCap is the cores the run's local cells may load (decision 12). A
	// declaration may leave it out; the run record asks for it when a cell
	// runs locally.
	LoadCap     *int    `json:"load_cap,omitempty"`
	Concurrency int     `json:"concurrency"`
	Judging     Judging `json:"judging"`
	// Matcher and Proposer are a check's judges outside the matrix, each a
	// cell on the person's own route, each optional (spec step 9): the
	// matcher joins the findings no exact key joins, and the proposer's
	// verdict on each finding is shown once the person's are locked. Nothing
	// is chosen for the person: without a matcher the findings no key joins
	// stay rows of their own, and without a proposer no verdict is proposed.
	Matcher  *Cell `json:"matcher,omitempty"`
	Proposer *Cell `json:"proposer,omitempty"`
	// Experiment is what an experiment asked the person beyond the matrix,
	// nil in a declaration a person wrote (experiment.go).
	Experiment *Experiment `json:"experiment,omitempty"`
}

// Task is one task the matrix does. Which fields apply follows its kind: a code
// task names its intent, and optionally its hidden tests; a writing task its
// source material and the judges' criteria; a check the material it checks
// (scope condition 2).
//
// HiddenTests is the folder outside the checkout that holds a code task's
// hidden tests, and TestCommand the command, word by word and run without a
// shell, that runs them over a copy's code (decision 9). They come together
// or not at all; the plan shows the command for the person to consent to.
type Task struct {
	ID          string   `json:"id"`
	Kind        TaskKind `json:"kind"`
	Intent      string   `json:"intent,omitempty"`
	Source      []string `json:"source,omitempty"`
	Criteria    string   `json:"criteria,omitempty"`
	Material    []string `json:"material,omitempty"`
	HiddenTests string   `json:"hidden_tests,omitempty"`
	TestCommand []string `json:"test_command,omitempty"`
}

// Cell is one model route the matrix compares. Route is the per-invocation
// route override's text for the cell's role (decision 14):
// `<role>=runner:<name>[@<provider>/<model>]`, or `host`. Its grammar is
// parsed where the run starts (spec step 2), against the runner rung
// iss-2610161801358637 adds; here it is bounded text. Settings are the
// vendor's recommended sampling settings, pinned for the cell (decision 5).
//
// CostPerCopy is the person's own expected cost of one copy on a metered cell
// (decision 36): the plan reckons the expected cost from it, and never fetches
// a price before consent (decision 12). MinutesPerCopy is the person's own
// estimate of one copy's time, a reviewer's of one answer (decision 35): with one on every cell the plan
// shows a bound before the pilot; otherwise the time is known after it.
type Cell struct {
	ID             string          `json:"id"`
	Route          string          `json:"route"`
	Settings       oracle.Settings `json:"settings,omitempty"`
	CostPerCopy    *Money          `json:"cost_per_copy,omitempty"`
	MinutesPerCopy *float64        `json:"minutes_per_copy,omitempty"`
}

// Repeats is the pilot each cell runs first and the most it may be sized up to.
type Repeats struct {
	Pilot int `json:"pilot"`
	Max   int `json:"max"`
	// MinDifference is the smallest difference in pass rate that would change
	// a choice; it sizes the repeats by a power estimate, and a comparison
	// resting on fewer repeats than that estimate asks for is not ranked. Nil
	// where none is declared: no comparison is ranked, and each states the
	// smallest difference it could have detected.
	MinDifference *float64 `json:"min_difference,omitempty"`
	// QuickLook marks a run of one or two copies a cell, fewer than a pilot
	// estimates a spread from: it makes those copies and no more, so it is
	// never sized, and a comparison resting on it is never ranked.
	QuickLook bool `json:"quick_look,omitempty"`
}

// Money is an amount in a unit. The only unit is usd: a cap is the person's
// own figure, and a cost reported in another unit (OpenRouter's credits) is
// set against it only once their exchange is established (spec step 2).
type Money struct {
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit"`
}

// Judging is the run's judging-session settings (decision 24): whether guests
// admitted by code may judge, their verdicts reported apart.
type Judging struct {
	GuestsMayJudge bool `json:"guests_may_judge"`
}

// idRe is a task's or a cell's id: it becomes a path segment of a trial's
// record (trials/<task>/<cell>/<repeat>.json) and a Harbor trial name's part.
var idRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const maxIDBytes = 64

// intentRe is an intent id.
var intentRe = regexp.MustCompile(`^itd-[0-9]{1,20}$`)

// validID reports whether s is a task or cell id.
func validID(s string) bool { return len(s) <= maxIDBytes && idRe.MatchString(s) }

// parseDeclaration reads a declaration: bounded, strictly decoded, validated.
func parseDeclaration(data []byte) (Declaration, error) {
	if len(data) > MaxDeclarationBytes {
		return Declaration{}, fmt.Errorf("the declaration is %d bytes, past its bound of %d bytes", len(data), MaxDeclarationBytes)
	}
	var d Declaration
	if err := jsonstrict.Decode(data, &d); err != nil {
		return Declaration{}, fmt.Errorf("the declaration does not parse: %w", err)
	}
	if err := d.validate(); err != nil {
		return Declaration{}, fmt.Errorf("the declaration is refused: %w", err)
	}
	return d, nil
}

func (d Declaration) validate() error {
	if d.SchemaVersion != DeclarationSchema {
		return fmt.Errorf("schema_version is %d; this abcd reads %d", d.SchemaVersion, DeclarationSchema)
	}
	if err := prose("name", d.Name, maxNameBytes); err != nil {
		return err
	}
	if len(d.Tasks) == 0 {
		return errors.New("tasks names no task")
	}
	if len(d.Tasks) > maxTasks {
		return fmt.Errorf("tasks names %d tasks; a run does at most %d", len(d.Tasks), maxTasks)
	}
	seen := map[string]bool{}
	for i, t := range d.Tasks {
		if !validID(t.ID) {
			return fmt.Errorf("tasks[%d]: id %q is not lower-case words joined by '-', at most %d bytes", i, clip(t.ID), maxIDBytes)
		}
		if seen[t.ID] {
			return fmt.Errorf("tasks[%d]: the task id %s is named twice", i, t.ID)
		}
		seen[t.ID] = true
		if err := t.validate(); err != nil {
			return fmt.Errorf("task %s: %w", t.ID, err)
		}
	}
	if len(d.Builders) == 0 {
		return errors.New("builders names no builder cell; a matrix compares at least one")
	}
	if n := len(d.cells()); n > maxCells {
		return fmt.Errorf("the declaration names %d cells; a run compares at most %d", n, maxCells)
	}
	cells := map[string]bool{}
	for _, c := range d.cells() {
		if !validID(c.ID) {
			return fmt.Errorf("%s cell: id %q is not lower-case words joined by '-', at most %d bytes", c.role, clip(c.ID), maxIDBytes)
		}
		if cells[c.ID] {
			return fmt.Errorf("the cell id %s is named twice; a cell is one route, in one role", c.ID)
		}
		cells[c.ID] = true
		if err := c.validate(); err != nil {
			return fmt.Errorf("cell %s: %w", c.ID, err)
		}
	}
	if err := d.validateJudges(); err != nil {
		return err
	}
	if err := d.judgesConfined(); err != nil {
		return err
	}
	if err := d.Repeats.validate(); err != nil {
		return err
	}
	if d.SpendCap != nil {
		if err := d.SpendCap.validate(); err != nil {
			return fmt.Errorf("spend_cap: %w", err)
		}
	}
	if d.LoadCap != nil && *d.LoadCap < 1 {
		return fmt.Errorf("load_cap is %d; a load cap is at least one core, below the machine's count", *d.LoadCap)
	}
	if d.Concurrency < 1 || d.Concurrency > MaxConcurrency {
		return fmt.Errorf("concurrency is %d; from 1 to %d copies run at a time", d.Concurrency, MaxConcurrency)
	}
	if d.Experiment != nil {
		if err := d.Experiment.validate(d.cells()); err != nil {
			return fmt.Errorf("experiment: %w", err)
		}
	}
	return nil
}

// validate holds the repeats to a pilot and the most it may be sized up to,
// or to a quick look: one or two copies a cell, made and never added to, with
// no smallest difference declared, since no estimate of one rests on them.
func (r Repeats) validate() error {
	if r.QuickLook {
		switch {
		case r.Pilot < 1 || r.Pilot >= MinPilot:
			return fmt.Errorf("repeats.pilot is %d; a quick look makes 1 to %d copies a cell, and more than that is a pilot, declared without quick_look", r.Pilot, MinPilot-1)
		case r.Max != r.Pilot:
			return fmt.Errorf("repeats.max is %d; a quick look makes the %d copies a cell it declares and no more", r.Max, r.Pilot)
		case r.MinDifference != nil:
			return errors.New("repeats.min_difference does not apply to a quick look: its copies are too few to size repeats from, and no comparison of them is ranked")
		}
		return nil
	}
	if r.Pilot < MinPilot || r.Pilot > MaxPilot {
		return fmt.Errorf("repeats.pilot is %d; a pilot runs %d to %d copies a cell, and fewer are declared a quick look (repeats.quick_look)", r.Pilot, MinPilot, MaxPilot)
	}
	if r.Max < r.Pilot || r.Max > MaxRepeats {
		return fmt.Errorf("repeats.max is %d; it is at least the pilot (%d) and at most %d", r.Max, r.Pilot, MaxRepeats)
	}
	if m := r.MinDifference; m != nil && (!(*m > 0) || *m > 1) {
		return fmt.Errorf("repeats.min_difference is %v; it is a difference in pass rate, above nought and at most one", *m)
	}
	return nil
}

// issueRe is an issue's record id.
var issueRe = regexp.MustCompile(`^iss-[0-9]{1,20}$`)

// TakesWork is the lab's answer to whether a code task may be the record id
// names: nil for an intent, and the reason for anything else.
func TakesWork(id string) error {
	switch {
	case intentRe.MatchString(id):
		return nil
	case issueRe.MatchString(id):
		return errors.New("the lab takes no issue as a task yet")
	}
	return errors.New("it is no record the lab builds")
}

func (t Task) validate() error {
	switch t.Kind {
	case KindCode:
		if err := TakesWork(t.Intent); err != nil {
			return fmt.Errorf("a code task names its intent (itd-<N>); intent is %q: %w", clip(t.Intent), err)
		}
		if err := t.validateHiddenTests(); err != nil {
			return err
		}
		return only(t, "intent", "hidden_tests", "test_command")
	case KindWriting:
		if len(t.Source) == 0 {
			return errors.New("a writing task names its source material in source")
		}
		if err := paths("source", t.Source); err != nil {
			return err
		}
		if err := prose("criteria", t.Criteria, maxCriteria); err != nil {
			return fmt.Errorf("a writing task names the judges' criteria: %w", err)
		}
		return only(t, "source", "criteria")
	case KindCheck:
		if len(t.Material) == 0 {
			return errors.New("a check names the material it checks in material")
		}
		if err := paths("material", t.Material); err != nil {
			return err
		}
		return only(t, "material")
	}
	return fmt.Errorf("kind %q is not code, writing or check", clip(string(t.Kind)))
}

// only refuses a field the task's kind does not read, so a declaration never
// carries a value that silently does nothing.
func only(t Task, keep ...string) error {
	set := map[string]bool{"intent": t.Intent != "", "source": len(t.Source) > 0,
		"criteria": t.Criteria != "", "material": len(t.Material) > 0,
		"hidden_tests": t.HiddenTests != "", "test_command": len(t.TestCommand) > 0}
	for _, k := range keep {
		delete(set, k)
	}
	for _, k := range []string{"intent", "source", "criteria", "material", "hidden_tests", "test_command"} {
		if set[k] {
			return fmt.Errorf("%s does not apply to a %s task", k, t.Kind)
		}
	}
	return nil
}

func (c roleCell) validate() error {
	if c.Route == "" {
		return errors.New("route names no route; a cell is `host` or a runner route")
	}
	if len(c.Route) > oracle.MaxRouteBytes || strings.IndexFunc(c.Route, notPrintable) >= 0 || termsafe.Sanitize(c.Route) != c.Route {
		return fmt.Errorf("route is longer than %d bytes or carries a space or a control, bidirectional or zero-width character", oracle.MaxRouteBytes)
	}
	// The oracle's own check, the one a routing row and a --route pass: at
	// most oracle.MaxSettings, each a parameter-shaped name and a bounded,
	// plain JSON scalar.
	if _, err := oracle.CheckSettings(c.Settings); err != nil {
		return fmt.Errorf("settings: %w", err)
	}
	if c.CostPerCopy != nil {
		if err := c.CostPerCopy.validate(); err != nil {
			return fmt.Errorf("cost_per_copy: %w", err)
		}
	}
	if m := c.MinutesPerCopy; m != nil && (!(*m > 0) || *m > maxMinutesPerCopy || math.IsInf(*m, 0)) {
		return fmt.Errorf("minutes_per_copy is %v; it is a positive figure of at most %d", *m, maxMinutesPerCopy)
	}
	return nil
}

// maxMinutesPerCopy bounds one copy's declared time: a week.
const maxMinutesPerCopy = 7 * 24 * 60

// maxAmount bounds one figure of money a run names, so a plan's sums stay
// finite and the plan always has a digest.
const maxAmount = 1_000_000

func (m Money) validate() error {
	if m.Unit != "usd" {
		return fmt.Errorf("unit is %q; money here is in usd", clip(m.Unit))
	}
	if !(m.Amount > 0) || m.Amount > maxAmount {
		return fmt.Errorf("amount is %v; it is a positive figure of at most %d", m.Amount, maxAmount)
	}
	return nil
}

// roleCell is a cell with the role it was declared in.
type roleCell struct {
	Cell
	role Role
}

// cells is every cell, builders first, in declaration order, then the
// matcher and the proposer where declared.
func (d Declaration) cells() []roleCell {
	out := make([]roleCell, 0, len(d.Builders)+len(d.Reviewers)+2)
	for _, c := range d.Builders {
		out = append(out, roleCell{c, RoleBuilder})
	}
	for _, c := range d.Reviewers {
		out = append(out, roleCell{c, RoleReviewer})
	}
	if d.Matcher != nil {
		out = append(out, roleCell{*d.Matcher, RoleMatcher})
	}
	if d.Proposer != nil {
		out = append(out, roleCell{*d.Proposer, RoleProposer})
	}
	return out
}

// validateJudges holds the matcher and the proposer to what they are: judges
// of a check, outside the matrix. Either is refused where the run has no
// check task, since it would judge nothing, and where its route, or the model
// its route names, is a builder cell's, since a model would then judge the
// findings of its own copies. The model is compared by modelKey, so the same
// model named through another provider or in another case is still the
// builder's; a host builder names its model only once it has run, and
// judgeApart holds the judges to that model before the check is drawn.
func (d Declaration) validateJudges() error {
	judges := []roleCell{}
	for _, c := range d.cells() {
		if c.role.judge() {
			judges = append(judges, c)
		}
	}
	if len(judges) == 0 {
		return nil
	}
	check := slices.ContainsFunc(d.Tasks, func(t Task) bool { return t.Kind == KindCheck })
	for _, j := range judges {
		if !check {
			return fmt.Errorf("the %s cell %s judges a check's findings, and the run declares no check task", j.role, j.ID)
		}
		for _, b := range d.Builders {
			model := modelKey(routeModel(j.Route))
			if j.Route == b.Route || (model != "" && model == modelKey(routeModel(b.Route))) {
				return judgeOnBuilder(j.role, j.ID, b.ID)
			}
		}
	}
	return nil
}

// confinedRunners are the runners whose tool grants abcd can rely on, the
// only ones a judge cell runs on: a judge is handed its request and nothing
// else, and on a runner that leaves permissions to its own configuration
// nothing would hold it to its folder (dcn-2611290023443126).
var confinedRunners = map[string]bool{runner.Claude: true}

// judgesConfined refuses a judge cell (a reviewer, a matcher or a proposer)
// declared on a runner abcd cannot confine to the judge's folder. A builder
// cell is not a judge, and runs on any runner.
func (d Declaration) judgesConfined() error {
	for _, c := range d.cells() {
		if c.role == RoleBuilder || c.Route == "host" {
			continue
		}
		routes, err := oracle.ParseRunnerRoutes([]string{c.Route}, []string{string(c.role)})
		if err != nil {
			return fmt.Errorf("cell %s: %w", c.ID, declaredRoute(c.Route, err))
		}
		if r := routes[0].Runner; !confinedRunners[r] {
			return plainRefusal{fmt.Errorf("the %s cell %s runs on the runner %s, which cannot be confined to the judge's folder: a judge cell runs only on a runner whose tool grants abcd can rely on (claude)",
				c.role, c.ID, clip(r)),
				fmt.Sprintf("cell %s: a %s runs in the claude runner alone, and not in %s, which cannot be confined to what it is handed", c.ID, c.role, clip(r))}
		}
	}
	return nil
}

// judgeUnpinned refuses a judge cell on a confined runner whose model is on
// OpenRouter or a local provider, or one the machine pins: the claude runner
// holds neither a provider pin nor a local pin, while a matrix cell on
// OpenRouter or a local model must hold one, so such a judge could be neither
// planned nor run (dcn-2611290148091216). It is refused here, as the
// declaration's routes are read, before the runner's own route check, whose
// advice for a pinned route names a runner and a route the matrix refuses.
func judgeUnpinned(c roleCell, fr oracle.FlagRoute, api *oracle.APIConfig) error {
	if c.role == RoleBuilder || !confinedRunners[fr.Runner] || api == nil {
		return nil
	}
	takes := fmt.Sprintf("a judge cell on the %s runner takes a model with no provider or local pin, named in its route, since the runner "+
		"holds neither and a matrix cell on OpenRouter or a local model must hold one; name, unpinned under another provider your "+
		"configuration lists, a model the %s CLI serves, that provider's base_url being https://api.anthropic.com/v1 and its key stored with "+
		"`abcd ahoy credential <name>`", fr.Runner, fr.Runner)
	// A route naming no model would take the runner's own from the
	// machine's layer, which can be pinned and can change before the run.
	if fr.Model == "" {
		return fmt.Errorf("the %s cell %s names the %s runner and no model: %s", c.role, c.ID, fr.Runner, takes)
	}
	provider, model, ok := strings.Cut(fr.Model, "/")
	if !ok {
		return nil
	}
	_, pinned := api.PinFor(provider, model)
	_, local := api.LocalPinFor(provider, model)
	if !api.IsOpenRouter(provider) && !api.IsLocal(provider) && !pinned && !local {
		return nil
	}
	return plainRefusal{fmt.Errorf("the %s cell %s names %s, a model on OpenRouter, on a local provider or pinned: %s", c.role, c.ID, clip(fr.Model), takes),
		fmt.Sprintf("a %s runs in the %s runner, which takes no model that is local, on OpenRouter or pinned; "+
			"choose one from a provider block whose base_url is https://api.anthropic.com/v1", c.role, fr.Runner)}
}

// plainRefusal is a refusal with the words an experiment shows in its place:
// the whole text names the route, the cell's role in the lab and what a
// declaration may write, which a person who picked a model from a list never
// wrote.
type plainRefusal struct {
	error
	plain string
}

// plainly is err as an experiment shows it: a plainRefusal's own words, with
// what was written before the refusal kept, and any other error as it stands.
func plainly(err error) error {
	var p plainRefusal
	if !errors.As(err, &p) {
		return err
	}
	return errors.New(strings.Replace(err.Error(), p.Error(), p.plain, 1))
}

// plainRoute is the runner configuration's refusal of fr's route, err, in an
// experiment's words.
func plainRoute(fr oracle.FlagRoute, api *oracle.APIConfig, err error) string {
	provider, _, _ := strings.Cut(fr.Model, "/")
	if p, ok := api.Provider(provider); ok && p.Kind() != oracle.KindOpenAI {
		return fmt.Sprintf("the provider %s uses the %s API, which no runner can call; choose a model from a provider block that does not set api", provider, p.Kind())
	}
	if _, says, ok := strings.Cut(err.Error(), "--route "+oracle.RoutePosition(0)+" "); ok {
		return "the route " + says
	}
	return err.Error()
}

// judgeOnBuilder is the refusal of a judge named as a builder cell.
func judgeOnBuilder(role Role, judge, builder string) error {
	return fmt.Errorf("the %s cell %s is named as the builder cell %s: a %s judges from outside the matrix, never on a builder's own route or model", role, judge, builder, role)
}

// modelKey is the model a route's <provider>/<model>, or a served name,
// names, read so that one model under the spellings carriers give it is one
// key: the spaces about it trimmed and its case folded; a trailing bracketed
// context suffix (`[1m]`) cut, as samemodel reads it; every provider prefix
// cut, a slash one (openrouter/vendor/) and a dotted carrier one, a vendor
// from carrierVendors with or without a region from carrierRegions before it
// (us.vendor., vendor.), while any other dotted name is the model's own and
// kept whole (aya.expanse and yi.expanse stay two); a carrier's revision tail
// (-v1:0, or -1:0 as some vendors' ids end) cut only where that dotted
// carrier prefix is cut too, so a bare name ending in digits and a colon
// keeps them; a routing variant after a colon cut, from the closed list
// routingVariants (`:free`, `:latest`), while any other colon tag, a size or
// a quantisation (`:7b`, `:q4_K_M`), is kept; a snapshot stamp cut, after an
// at sign or as a date at the end (-YYYYMMDD, -YYYY-MM-DD, -YYYY-MM), and a
// trailing -latest; and a dot or a dash between two version digits read as
// one (4.5 and 4-5). A cut that would leave nothing is not made, so a name
// that is all prefix or tail keys as itself and never as the empty key. So
// vendor/model-4-5, openrouter/vendor/Model-4.5:free,
// us.anthropic.model-4-5-20261001-v1:0, model-4.5[1m] and model-4.5@20261001
// are one model, while model-4 and model-4-5, or qwen2.5-coder:7b and
// qwen2.5-coder:32b, stay two. Two models that differ only so are taken as
// one, so a judge is refused rather than let judge what may be its own
// copies.
func modelKey(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	model = cutKept(contextSuffixRe, model)
	if i := strings.LastIndexByte(model, '/'); i >= 0 && i < len(model)-1 {
		model = model[i+1:]
	}
	if dottedCarrierRe.MatchString(model) {
		model = cutKept(carrierRevisionRe, model)
	}
	model = cutKept(routingVariantRe, model)
	model = cutKept(atStampRe, model)
	for {
		cut := cutKept(latestRe, cutKept(datedSnapshotRe, model))
		if cut == model {
			break
		}
		model = cut
	}
	model = cutKept(dottedCarrierRe, model)
	for {
		folded := versionSepRe.ReplaceAllString(model, "$1.$2")
		if folded == model {
			return strings.TrimSpace(model)
		}
		model = folded
	}
}

// cutKept is model with re's match cut, or model as it is where the cut
// would leave nothing.
func cutKept(re *regexp.Regexp, model string) string {
	if cut := re.ReplaceAllString(model, ""); strings.TrimSpace(cut) != "" {
		return cut
	}
	return model
}

// routingVariants are the variant tags a carrier routes one model's weights
// by, written after a colon: none of them names other weights. `latest` is a
// local server's default tag, the alias of whichever weights the name was
// pulled as, as -latest is after a dash.
var routingVariants = []string{"free", "beta", "extended", "nitro", "floor", "online", "thinking", "latest"}

// carrierRegions and carrierVendors are the dotted prefixes a cloud carrier
// writes before a model's own name. The package names no carrier of its own,
// so they are Amazon Bedrock's, the cloud carrier whose model ids carry such
// a prefix: a cross-region profile's region (us., eu., apac.) and the
// vendor whose model it is (anthropic., meta.). A region is cut only before
// a listed vendor, and a vendor not listed is no carrier prefix, so its name
// is kept whole.
var (
	carrierRegions = []string{"us", "us-gov", "eu", "apac", "jp", "au", "global"}
	carrierVendors = []string{
		"ai21", "amazon", "anthropic", "cohere", "deepseek", "google", "luma", "meta", "minimax",
		"mistral", "moonshot", "moonshotai", "nvidia", "openai", "qwen", "stability", "twelvelabs", "writer",
	}
)

var (
	routingVariantRe  = regexp.MustCompile(`:(` + strings.Join(routingVariants, "|") + `)$`)
	contextSuffixRe   = regexp.MustCompile(`\s*\[[^\[\]]*\]$`)
	carrierRevisionRe = regexp.MustCompile(`-v?[0-9]+:[0-9]+$`)
	atStampRe         = regexp.MustCompile(`@([0-9]{8}|[0-9]{4}-[0-9]{2}(-[0-9]{2})?)$`)
	datedSnapshotRe   = regexp.MustCompile(`-([0-9]{8}|[0-9]{4}-[0-9]{2}(-[0-9]{2})?)$`)
	latestRe          = regexp.MustCompile(`-latest$`)
	dottedCarrierRe   = regexp.MustCompile(`^((` + quoteAll(carrierRegions) + `)\.)?(` + quoteAll(carrierVendors) + `)\.`)
	versionSepRe      = regexp.MustCompile(`([0-9])[.-]([0-9])`)
)

// quoteAll is words as one regular-expression alternation, each quoted.
func quoteAll(words []string) string {
	q := make([]string, len(words))
	for i, w := range words {
		q[i] = regexp.QuoteMeta(w)
	}
	return strings.Join(q, "|")
}

// The bounds of a code task's hidden tests: the folder's path, and the test
// command's words and each word's length.
const (
	maxHiddenPathBytes = 4 << 10
	maxCommandWords    = 64
	maxCommandWord     = 1 << 10
)

// validateHiddenTests holds a code task's hidden tests to a folder named by
// an absolute, clean path and a command of bounded plain words, the two
// given together. The folder is checked to sit outside the checkout where the
// run places the tests, which knows the checkout (spec step 10).
func (t Task) validateHiddenTests() error {
	if (t.HiddenTests == "") != (len(t.TestCommand) == 0) {
		return errors.New("hidden_tests and test_command come together: the folder of the hidden tests, and the command that runs them")
	}
	if t.HiddenTests == "" {
		return nil
	}
	p := t.HiddenTests
	if len(p) > maxHiddenPathBytes || !path.IsAbs(p) || path.Clean(p) != p || p == "/" || !utf8.ValidString(p) ||
		strings.IndexFunc(p, unicode.IsControl) >= 0 || termsafe.Sanitize(p) != p {
		return fmt.Errorf("hidden_tests %q is not an absolute, clean path to a folder, at most %d bytes of plain text", clip(p), maxHiddenPathBytes)
	}
	return commandWords("test_command", t.TestCommand)
}

// commandWords holds a command, called field in its refusal, to bounded plain
// words.
func commandWords(field string, words []string) error {
	if len(words) > maxCommandWords {
		return fmt.Errorf("%s has %d words; at most %d", field, len(words), maxCommandWords)
	}
	for i, w := range words {
		if !PlainWord(w) {
			return fmt.Errorf("%s word %d is empty, longer than %d bytes or carries a control, bidirectional or zero-width character", field, i+1, maxCommandWord)
		}
	}
	return nil
}

// paths holds each path a task names to a repository-relative, slash-separated
// path that stays inside the repository.
func paths(field string, ps []string) error {
	if len(ps) > maxPaths {
		return fmt.Errorf("%s names %d paths; at most %d", field, len(ps), maxPaths)
	}
	for _, p := range ps {
		if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, `\`) || path.Clean(p) != p ||
			p == ".." || strings.HasPrefix(p, "../") || strings.IndexFunc(p, unicode.IsControl) >= 0 {
			return fmt.Errorf("%s: %q is not a repository-relative path inside the repository", field, clip(p))
		}
	}
	return nil
}

// prose holds a prose field to one non-empty, bounded value of valid UTF-8,
// its lines plain text: no control character but the line break, and no
// bidirectional or zero-width one.
func prose(field, s string, limit int) error {
	if strings.TrimSpace(s) == "" || len(s) > limit || !utf8.ValidString(s) ||
		strings.ContainsRune(s, '\r') || termsafe.SanitizeBlock(s) != s {
		return fmt.Errorf("%s is empty, longer than %d bytes or carries a control, bidirectional or zero-width character", field, limit)
	}
	return nil
}

func notPrintable(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }

// clip bounds an untrusted value quoted back in a refusal.
func clip(s string) string {
	const n = 80
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

// clipTo bounds s to n bytes, cut on a character boundary with "…" after it.
func clipTo(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n - len("…")
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

package matrix

// experiment.go is what an experiment (itd-2612141509467149) asks the person
// beyond the matrix itself: how long each copy may run, what to record while
// the local models run, and how much each model thinks. It sits in the
// declaration, so the plan's digest covers it and the person's yes is to it as
// to the rest. Only the experiment's own entries here take a declaration with
// the block, in the lab it minted for itself, and every entry a person starts a
// run through refuses both the block (planAt) and that lab
// (lab.OpenProcedureAs). The launch keeps the limit (launch.go) and records the
// metrics (load.go); nothing in this package acts on the levels yet, and a
// person must not write, or launch, what nothing keeps.

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Metric is one reading of the machine an experiment may record.
type Metric = machineload.Metric

// The metrics an experiment may record, in the order a person is shown them.
const (
	MetricGPUUse          = machineload.GPUUse
	MetricGPUMemory       = machineload.GPUMemory
	MetricServerMemory    = machineload.ServerMemory
	MetricFreeMemory      = machineload.FreeMemory
	MetricSwap            = machineload.Swap
	MetricCPULoad         = machineload.CPULoad
	MetricTokensPerSecond = machineload.TokensPerSecond
	MetricPowerDraw       = machineload.PowerDraw
)

var metrics = []Metric{MetricGPUUse, MetricGPUMemory, MetricServerMemory, MetricFreeMemory,
	MetricSwap, MetricCPULoad, MetricTokensPerSecond, MetricPowerDraw}

// thinkingLevels are the levels a cell may be set to: the efforts a runner
// may be asked for, and on and off for a model with only a switch. Which of
// them a cell's route accepts is the runner's to say.
var thinkingLevels = append([]string{"off", "on"}, runner.EffortLevels...)

// Experiment is the declaration's experiment block.
type Experiment struct {
	// LimitMinutes is how long one copy may run before it is stopped.
	LimitMinutes int `json:"limit_minutes"`
	// Metrics are the readings to record while the local models run; empty
	// where the person ticked none or no builder is local.
	Metrics []Metric `json:"metrics"`
	// Levels is each cell's thinking level, by the cell's id. A cell it does
	// not name had none chosen, and runs as its route does by itself.
	Levels map[string]string `json:"levels,omitempty"`
}

// validate holds the block to the cells declared beside it.
func (e Experiment) validate(cells []roleCell) error {
	if most := int(runner.MaxTimeout / time.Minute); e.LimitMinutes < 1 || e.LimitMinutes > most {
		return fmt.Errorf("limit_minutes is %d; a copy runs for 1 to %d minutes", e.LimitMinutes, most)
	}
	for i, m := range e.Metrics {
		if !slices.Contains(metrics, m) {
			return fmt.Errorf("metrics names %q, which is not one abcd records", clip(string(m)))
		}
		if slices.Contains(e.Metrics[:i], m) {
			return fmt.Errorf("metrics names %s twice", m)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(e.Levels)) {
		if !slices.ContainsFunc(cells, func(c roleCell) bool { return c.ID == id }) {
			return fmt.Errorf("levels names the cell %q, which the declaration does not", clip(id))
		}
		if l := e.Levels[id]; !slices.Contains(thinkingLevels, l) {
			return fmt.Errorf("levels sets the cell %s to %q; a level is one of %s", id, clip(l), strings.Join(thinkingLevels, ", "))
		}
	}
	return nil
}

// errExperimentBlock refuses a declaration's experiment block in a lab no
// experiment minted.
var errExperimentBlock = errors.New("the declaration's experiment block holds what an experiment asked the person (a limit for each copy, " +
	"metrics, thinking levels), and only a lab an experiment minted for itself takes it; leave the block out")

// experimentSpends refuses an experiment a cell of which spends money abcd could
// not hold to the cap: one with no price, which is what its copies are counted
// at where its harness reports none, or on a runner that neither reports a cost
// nor takes a limit. That it names a cap is every plan's rule (buildPlan).
func experimentSpends(d Declaration, p Plan) error {
	for i, c := range d.cells() {
		pin := p.Cells[i].pin()
		if !pin.Source.Metered() {
			continue
		}
		if c.CostPerCopy == nil {
			return fmt.Errorf("cell %s spends money and names no cost_per_copy; an experiment counts its spending at the price you give each copy where the model's "+
				"harness reports none, so give it one", c.ID)
		}
		if runner.CostReportOf(pin.Runner) == "" {
			return fmt.Errorf("cell %s spends money on the runner %q, which reports no cost and takes no limit, so an experiment could not hold it to the spending cap", c.ID, clip(pin.Runner))
		}
	}
	return nil
}

// PlanExperiment is the plan of an experiment's declaration at commit before
// any lab is minted for it: what PlanForLab then gives in the experiment's own
// lab, with no lab named. It reads the declaration and this machine's
// configuration and writes nothing, so whatever the plan refuses is refused
// before a lab is made.
func PlanExperiment(repoRoot, commit string, declaration []byte, cores int) (Plan, []string, error) {
	return planAt(repoRoot, planLab{pin: commit, experiment: true}, declaration, cores)
}

// PlanExperimentIn is PlanForLab in the lab labID an experiment minted for
// itself, and in no other: the one plan that takes an experiment block.
func PlanExperimentIn(repoRoot, labID string, declaration []byte, cores int) (Plan, []string, error) {
	return planIn(repoRoot, labID, lab.DriverExperiment, declaration, cores)
}

// ExperimentReady asks of every runner cell of p, the plan of an experiment's
// declaration, what its launch asks before it claims a copy, so an experiment
// that could not be launched is refused before its run is recorded.
func ExperimentReady(ctx context.Context, repoRoot string, declaration []byte, p Plan) error {
	d, err := parseDeclaration(declaration)
	if err != nil {
		return err
	}
	cell := personsCells(repoRoot, d)
	for _, c := range p.Cells {
		if c.Source == SourceHost {
			continue
		}
		if err := cellReady(ctx, repoRoot, cell, c.pin()); err != nil {
			return err
		}
	}
	return nil
}

// StartExperiment is StartRun in the lab an experiment minted for itself.
func StartExperiment(repoRoot, labID string, declaration []byte, approve string, cores int, executable, version string, s Starter) (RunRecord, Plan, error) {
	return startRun(repoRoot, labID, lab.DriverExperiment, declaration, approve, cores, executable, version, s)
}

// LaunchExperiment is LaunchCopies, every copy of it, for a run in the lab an
// experiment minted for itself.
func LaunchExperiment(ctx context.Context, repoRoot, home, labID, run string) (LaunchResult, error) {
	return launchCopies(ctx, repoRoot, home, labID, lab.DriverExperiment, run, nil)
}

// RunnerRoute is the route of a cell that runs model, its <provider>/<model>,
// through the runner named, in role. It refuses a pair no route carries: one
// the cell check or the route's grammar refuses, and one the plan would read
// back as another runner or another model, so what chose the two and the plan
// never see two providers in one answer.
func RunnerRoute(role Role, runnerName, model string) (string, error) {
	route := string(role) + "=runner:" + runnerName + "@" + model
	err := roleCell{Cell{Route: route}, role}.validate()
	var read []oracle.FlagRoute
	if err == nil {
		read, err = oracle.ParseRunnerRoutes([]string{route}, []string{string(role)})
	}
	if err == nil && (read[0].Runner != runnerName || read[0].Model != model) {
		err = fmt.Errorf("it reads back as the runner %q with the model %q", clip(read[0].Runner), clip(read[0].Model))
	}
	if err != nil {
		return "", fmt.Errorf("the runner %q and the model %q make no route: %w", clip(runnerName), clip(model), err)
	}
	return route, nil
}

// PlainWord reports whether w is one value a record, a command or a terminal
// takes as it stands: not empty, bounded, valid UTF-8, and with no control,
// bidirectional or zero-width character.
func PlainWord(w string) bool {
	return w != "" && len(w) <= maxCommandWord && utf8.ValidString(w) &&
		strings.IndexFunc(w, unicode.IsControl) < 0 && termsafe.Sanitize(w) == w
}

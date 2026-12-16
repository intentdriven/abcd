package matrix

// experiment.go is what an experiment (itd-2612141509467149) asks the person
// beyond the matrix itself: how long each copy may run, what to record while
// the local models run, and how much each model thinks. It sits in the
// declaration, so the plan's digest covers it and the person's yes is to it as
// to the rest. Only a lab an experiment minted for itself takes a declaration
// with the block (planAt): nothing in this package acts on it yet, and a person
// who drives a lab by hand must not write a limit that nothing keeps.

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Metric is one reading of the machine an experiment may record.
type Metric string

// The metrics an experiment may record, in the order a person is shown them.
const (
	MetricGPUUse          Metric = "gpu_use"
	MetricGPUMemory       Metric = "gpu_memory"
	MetricServerMemory    Metric = "server_memory"
	MetricFreeMemory      Metric = "free_memory"
	MetricSwap            Metric = "swap"
	MetricCPULoad         Metric = "cpu_load"
	MetricTokensPerSecond Metric = "tokens_per_second"
	MetricPowerDraw       Metric = "power_draw"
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

// PlanExperiment is the plan of an experiment's declaration at commit before
// any lab is minted for it: what PlanForLab then gives in the experiment's own
// lab, with no lab named. It reads the declaration and this machine's
// configuration and writes nothing, so whatever the plan refuses is refused
// before a lab is made.
func PlanExperiment(repoRoot, commit string, declaration []byte, cores int) (Plan, []string, error) {
	return planAt(repoRoot, planLab{pin: commit, experiment: true}, declaration, cores)
}

// CheckDeclaration refuses a declaration a run would refuse on its bytes
// alone, whatever the machine is configured with.
func CheckDeclaration(declaration []byte) error {
	_, err := parseDeclaration(declaration)
	return err
}

// PlainWord reports whether w is one value a record, a command or a terminal
// takes as it stands: not empty, bounded, valid UTF-8, and with no control,
// bidirectional or zero-width character.
func PlainWord(w string) bool {
	return w != "" && len(w) <= maxCommandWord && utf8.ValidString(w) &&
		strings.IndexFunc(w, unicode.IsControl) < 0 && termsafe.Sanitize(w) == w
}

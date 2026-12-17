package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

const (
	asksLocal   = "How should the local models run?"
	asksMetrics = "What should it record while the local models run?"
)

// twoLocalConfig is experimentConfig with its second local model pinned too, so
// both can build.
func twoLocalConfig(t *testing.T) string {
	t.Helper()
	_, pin, ok := strings.Cut(experimentConfig, `"pins":{"Ornith-1.0-35B":`)
	if pin, _, ok = strings.Cut(pin, "}}}}"); !ok {
		t.Fatal("experimentConfig has no pin to copy")
	}
	return strings.Replace(experimentConfig, pin+"}}}}", pin+`},"Inkling-2-Mini":`+pin+"}}}}", 1)
}

// With two local builders the path asks how they run and what to record; with
// one, what to record alone; with none, neither. What the person unticked stays
// unticked when the builders change, and a metric this machine does not give is
// grey with its reason.
func TestTheLocalStepsAreAskedOfLocalBuildersAlone(t *testing.T) {
	w := newExperimentWorld(t)
	w.configure(t, twoLocalConfig(t))
	s := w.start(t, 80, 50)
	s.toBuilders()
	s.presses(typeDown, typeDown, " ", typeDown, " ", typeEnter)
	s.asks(asksLocal)
	s.pictured("local-80")
	s.presses(typeDown, typeEnter) // the second row cannot be chosen
	s.asks(asksMetrics)
	s.pictured("metrics-80")
	s.presses(typeDown, " ", typeEnter) // the GPU memory, unticked
	s.fromTries()
	s.pictured("start-local-80")
	s.presses(typeEsc)
	s.asks(asksTime)
	s.presses(typeEsc)
	s.asks(asksTries)
	s.presses(typeEsc)
	s.asks(asksThinking)
	s.presses(typeEsc)
	s.asks(asksMetrics)
	s.presses(typeEsc)
	s.asks(asksLocal)
	s.presses(typeEsc)
	s.asks(asksBuilders)
	// One local builder and a priced one.
	s.presses(" ", typeDown, " ", typeEnter)
	s.asks(asksMetrics)
	got := s.sees()
	if strings.Contains(got, "Local ") || !strings.Contains(got, "○ «yellow»GPU memory") {
		t.Errorf("with one local builder the Metrics step is\n%s\nwant no Local step, and the metric unticked still so", got)
	}
	s.presses(typeEsc)
	s.asks(asksBuilders)
	// Both priced ones, and no local builder.
	s.presses(typeDown, " ", typeUp, typeUp, typeUp, " ", typeEnter)
	s.asks(asksThinking)
	s.presses(typeEnter)
	s.asks(asksTries)
	if got := s.sees(); strings.Contains(got, "Metrics") || strings.Contains(got, "Local ") {
		t.Errorf("with no local builder the tree is\n%s\nwant neither step", got)
	}
	s.presses(typeCtrlC)
	s.exitsWith(130)
}

// The steps on the path, and the Records row, follow the local builders chosen
// and the metrics ticked.
func TestTheRecordsRowSaysWhatIsTicked(t *testing.T) {
	models := []matrix.ModelOffer{{Model: "local/a", Local: true}, {Model: "local/b", Local: true}, {Model: "far/c"}, {Model: "far/d"}}
	offers := make([]matrix.MetricOffer, 8)
	const every = "(every 15 s)"
	for _, c := range []struct {
		name           string
		builders       []string
		ticked         int
		local, metrics bool
		row            ask.PlanRow
		shown          string
	}{
		{"all", []string{"local/a", "local/b"}, 8, true, true, ask.PlanRow{Label: "Records", Value: "all metrics", Note: every}, "all 8"},
		{"some", []string{"local/a", "far/c"}, 5, false, true, ask.PlanRow{Label: "Records", Value: "5 metrics", Note: every}, "5 of 8"},
		{"one", []string{"local/a", "far/c"}, 1, false, true, ask.PlanRow{Label: "Records", Value: "1 metric", Note: every}, "1 of 8"},
		{"none", []string{"local/a", "far/c"}, 0, false, true, ask.PlanRow{Label: "Records", Value: "nothing"}, "none"},
		{"no local builder", []string{"far/c", "far/d"}, 8, false, false, ask.PlanRow{Label: "Records", Value: "load", Note: every}, "all 8"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := &experimentScreens{models: models, metrics: offers, answer: map[string]stepAnswer{
				expBuilders: {chosen: c.builders, given: true}, expMetrics: {chosen: make([]string, c.ticked), given: true}}}
			if l, m := slices.Contains(x.steps(), expLocal), slices.Contains(x.steps(), expMetrics); l != c.local || m != c.metrics {
				t.Errorf("Local is asked: %v, Metrics: %v; want %v and %v", l, m, c.local, c.metrics)
			}
			if got := x.recordsRow(); got != c.row {
				t.Errorf("the row is %+v, want %+v", got, c.row)
			}
			if got := x.shown(expMetrics); got != c.shown {
				t.Errorf("the tree shows %q, want %q", got, c.shown)
			}
		})
	}
}

// A local builder's row ends with the peaks of what was recorded: its model's
// memory and the least left, or what else there is. One that ran elsewhere has
// none, whatever the machine carried meanwhile.
func TestTheEndScreenShowsALocalBuildersPeaks(t *testing.T) {
	all := machineload.Peaks{matrix.MetricGPUUse: {Value: 99}, matrix.MetricGPUMemory: {Value: 61 << 30}, matrix.MetricFreeMemory: {Value: 45.2}, matrix.MetricCPULoad: {Value: 12.94}}
	for _, c := range []struct {
		name  string
		local bool
		peaks machineload.Peaks
		want  string
	}{
		{"the two that matter", true, all, "(median 52 min · no defect found in 1 · peak GPU memory 61 GB, lowest free memory 45%)"},
		{"neither recorded", true, machineload.Peaks{matrix.MetricSwap: {Value: 3 << 30}, matrix.MetricCPULoad: {Value: 12.94}, matrix.MetricPowerDraw: {Value: 88.4}},
			"(median 52 min · no defect found in 1 · peak swap 3 GB, peak CPU load 12.9)"},
		{"nothing recorded", true, nil, "(median 52 min · no defect found in 1)"},
		{"a remote builder", false, all, "(median 52 min · no defect found in 1)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := strings.Join(findingsLines(summary.Frame{Mode: term.Mono}, 200, matrix.Findings{Reviewed: true, Read: 1, Ranked: true, Builders: []matrix.BuilderFindings{
				{Model: "a/one", Local: c.local, Passed: 1, Tried: 1, MedianMinutes: afterMin(52), Read: 1, NoDefect: 1, Peaks: c.peaks}}}), "\n")
			if want := "  one   1/1   " + c.want; got != want {
				t.Errorf("the row is\n%s\nwant\n%s", got, want)
			}
		})
	}
}

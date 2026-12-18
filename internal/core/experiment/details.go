package experiment

// details.go is an earlier run read for the details screen (spc-2612160118357936
// step 21): what it was, what each builder came to and what the machine did
// while it ran. It only reads. The figures are the lab's own (matrix.ReadFindings);
// every text in it is a record's or a model's and is for the front door to mask.

import (
	"context"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// DetailWork is one item of an earlier run's work: its id, and its short title
// where the records at the run's commit still say one.
type DetailWork struct{ ID, Title string }

// DetailResult is one builder's results: tries passed of tried, the median time
// of the tries tried, and the tries that never ran, which are in neither.
type DetailResult struct {
	Model         string
	Passed, Tried int
	MedianMinutes *float64
	NotRun        int
}

// DetailMetric is the peak of one metric of the run, the lowest for the free
// memory; not recorded where no reading of it was kept.
type DetailMetric struct {
	Metric   matrix.Metric
	Value    float64
	Recorded bool
}

// Details is an earlier run as the details screen shows it.
type Details struct {
	Run      string
	Started  time.Time
	Work     []DetailWork
	Builders []string
	// Reviewer is "" for a run made without reviews.
	Reviewer     string
	Tries        int
	LimitMinutes int
	// Results and Metrics are empty, and Unread says why, where the run's own
	// records could not be read.
	Results []DetailResult
	Metrics []DetailMetric
	Unread  string
}

// metricOrder is the order the metrics are listed in.
var metricOrder = []matrix.Metric{matrix.MetricGPUUse, matrix.MetricGPUMemory, matrix.MetricServerMemory, matrix.MetricFreeMemory,
	matrix.MetricSwap, matrix.MetricCPULoad, matrix.MetricTokensPerSecond, matrix.MetricPowerDraw}

// Details reads e's details. A record that cannot be read is said in Unread and
// leaves its figures out, never an error; only an ended ctx is one.
func (h Host) Details(ctx context.Context, e EarlierRun) (Details, error) {
	d := Details{Run: e.Run, Started: e.Started, Tries: e.Tries, LimitMinutes: e.LimitMinutes}
	if e.Reviewer != nil {
		d.Reviewer = e.Reviewer.Model
	}
	for _, b := range e.Builders {
		d.Builders = append(d.Builders, b.Model)
	}
	titles := map[string]string{}
	if rows, _, err := h.Work(ctx, e.Commit); err == nil {
		for _, r := range rows {
			titles[r.ID] = r.Title
		}
	}
	if err := ctx.Err(); err != nil {
		return d, err
	}
	for _, w := range e.Work {
		d.Work = append(d.Work, DetailWork{ID: w.ID, Title: titles[w.ID]})
	}
	found, err := matrix.ReadFindings(h.RepoRoot, e.Lab, e.Run, matrix.LaunchResult{})
	if err != nil {
		if cerr := ctx.Err(); cerr != nil {
			return d, cerr
		}
		d.Unread = err.Error()
		return d, nil
	}
	peaks := machineload.Peaks{}
	for _, b := range found.Builders {
		d.Results = append(d.Results, DetailResult{Model: b.Model, Passed: b.Passed, Tried: b.Tried, MedianMinutes: b.MedianMinutes, NotRun: len(b.NotRun)})
		for m, p := range b.Peaks {
			if had, ok := peaks[m]; !ok || m == matrix.MetricFreeMemory && p.Value < had.Value || m != matrix.MetricFreeMemory && p.Value > had.Value {
				peaks[m] = p
			}
		}
	}
	for _, m := range metricOrder {
		p, ok := peaks[m]
		d.Metrics = append(d.Metrics, DetailMetric{Metric: m, Value: p.Value, Recorded: ok})
	}
	if !slices.ContainsFunc(d.Metrics, func(m DetailMetric) bool { return m.Recorded }) && found.LoadLost != "" {
		d.Unread = "some readings of the machine are missing: " + found.LoadLost
	}
	return d, nil
}

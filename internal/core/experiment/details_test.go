package experiment

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// readings writes one reading of the machine into the records of the run in
// dir, naming the builder's cell as the try under way, with the values given.
func readings(t *testing.T, dir string, cell string, values ...map[machineload.Metric]float64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "load"), 0o700); err != nil {
		t.Fatal(err)
	}
	for i, vals := range values {
		at := time.Date(2026, 12, 17, 12, 0, i*15, 0, time.UTC)
		r := map[string]any{"schema_version": 1, "run": filepath.Base(dir), "at": at,
			"tries": []machineload.Try{{Task: "itd-2610161733316518", Cell: cell, Repeat: 1, StartedAt: at.Add(-time.Second)}}}
		metrics := map[machineload.Metric]machineload.Entry{}
		for m, v := range vals {
			v := v
			metrics[m] = machineload.Entry{Value: &v}
		}
		r["metrics"] = metrics
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("%s.000000Z.json", at.Format("20060102T150405"))
		if err := os.WriteFile(filepath.Join(dir, "load", name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// cellOf is the cell of the run's first builder.
func cellOf(t *testing.T, h Host, run string) string {
	t.Helper()
	runs, _ := earlierOf(t, h)
	f, err := matrix.ReadFindings(h.RepoRoot, runs[0].Lab, runs[0].Run, matrix.LaunchResult{})
	if err != nil || len(f.Builders) == 0 {
		t.Fatalf("no builder to read: %v", err)
	}
	return f.Builders[0].Cell
}

func detailsOf(t *testing.T, h Host) Details {
	t.Helper()
	runs, _ := earlierOf(t, h)
	d, err := h.Details(context.Background(), runs[0])
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func peaksRead(d Details) map[matrix.Metric]float64 {
	out := map[matrix.Metric]float64{}
	for _, m := range d.Metrics {
		if m.Recorded {
			out[m.Metric] = m.Value
		}
	}
	return out
}

// The details of a run with every reading give each metric's peak, the free
// memory's lowest; of one with some, those only; of one with none, nothing,
// which the screen reads as not recorded.
func TestTheDetailsOfARunWithAllSomeAndNoReadings(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	dir := ran(t, h, first())
	if err := os.RemoveAll(filepath.Join(dir, "load")); err != nil {
		t.Fatal(err)
	}
	d := detailsOf(t, h)
	if len(d.Metrics) != 8 || len(peaksRead(d)) != 0 || d.Unread != "" {
		t.Errorf("a run with no reading has %+v (%q); want all eight not recorded", d.Metrics, d.Unread)
	}
	if len(d.Results) != 2 || d.Results[0].Tried != 2 || d.Results[0].Passed != d.Results[0].Tried || d.Results[0].MedianMinutes == nil {
		t.Errorf("the results are %+v; want two builders, every try passed", d.Results)
	}

	cell := cellOf(t, h, dir)
	readings(t, dir, cell,
		map[machineload.Metric]float64{machineload.GPUUse: 80, machineload.FreeMemory: 60},
		map[machineload.Metric]float64{machineload.GPUUse: 99, machineload.FreeMemory: 45})
	got := peaksRead(detailsOf(t, h))
	if len(got) != 2 || got[machineload.GPUUse] != 99 || got[machineload.FreeMemory] != 45 {
		t.Errorf("a run with two metrics read has %v; want the peak use 99 and the lowest free memory 45", got)
	}

	all := map[machineload.Metric]float64{}
	for i, m := range metricOrder {
		all[m] = float64(10 * (i + 1))
	}
	readings(t, dir, cell, all)
	got = peaksRead(detailsOf(t, h))
	if len(got) != 8 || got[machineload.FreeMemory] != 40 || got[machineload.PowerDraw] != 80 || got[machineload.GPUUse] != 99 {
		t.Errorf("a run with every metric read has %v", got)
	}
}

// What a run was: its id and when, the work with the titles the records at its
// commit give, the builders, the reviewer, the tries and the limit.
func TestTheDetailsSayWhatTheRunWas(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	ran(t, h, first())
	d := detailsOf(t, h)
	if d.Run == "" || d.Started.IsZero() || len(d.Work) != 2 || d.Work[0].ID != chosen().Work[0].ID || len(d.Builders) != 2 ||
		d.Reviewer != "paid/claude-opus-5-5" || d.Tries != 1 || d.LimitMinutes != 60 {
		t.Errorf("the details are %+v", d)
	}
}

// A run made without reviews has no reviewer in its details; a run whose records
// cannot be read gives what the earlier read has, and says why the rest is gone.
func TestTheDetailsOfARunWithoutReviewsOrWithUnreadableResults(t *testing.T) {
	_, h := pricedMachine(t)
	standInRunner(t)
	h.configure(t, `{"oracle":{"api":{"openrouter":{"base_url":"https://openrouter.ai/api/v1","key":"openrouter","models":["vendor/model","vendor/other"],"pins":{`+
		`"vendor/model":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/model-20240723"},`+
		`"vendor/other":{"order":["deepinfra"],"quantizations":["fp8"],"canonical_slug":"vendor/other-20240723"}}}}},`+
		`"runner":{"opencode":{"model":"openrouter/vendor/model"}},"matrix":{"spend_cap":{"amount":25,"unit":"usd"},`+
		`"cost_per_copy":{"openrouter/vendor/model":{"amount":0.05,"unit":"usd"},"openrouter/vendor/other":{"amount":0.10,"unit":"usd"}}}}`)
	a := first()
	a.Reviewer, a.NoReviews = ModelAnswer{}, true
	dir := ran(t, h, a)
	if d := detailsOf(t, h); d.Reviewer != "" || len(d.Results) != 2 {
		t.Errorf("the details of a run without reviews are %+v", d)
	}
	if err := os.Remove(filepath.Join(dir, "declaration.json")); err != nil {
		t.Fatal(err)
	}
	// A run whose declaration is gone is not listed at all.
	if runs, notes := earlierOf(t, h); len(runs) != 0 || len(notes) != 1 {
		t.Errorf("the runs are %v with the notes %v", runs, notes)
	}
}

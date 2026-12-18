package matrix

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The readings an experiment's run keeps of the machine (spc-2612160118357936
// step 16).

// readingsOf is every reading on run's records, in their order.
func readingsOf(t *testing.T, r *gittest.Repo, m lab.Minted, run string) []loadReading {
	t.Helper()
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	names, err := proc.ListState(run + "/load")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []loadReading
	for _, n := range names {
		if strings.HasPrefix(n, ".") {
			continue
		}
		raw, err := proc.ReadState(run + "/load/" + n)
		if err != nil {
			t.Fatal(err)
		}
		var got loadReading
		if err := jsonstrict.Decode(raw, &got); err != nil {
			t.Fatal(err)
		}
		out = append(out, got)
	}
	return out
}

// fakeGauges is a machine whose metrics all read as one but the swap, which
// fails; asked counts its readings.
func fakeGauges(asked *atomic.Int64) gaugesOf {
	return func(machineload.Tool, func() machineload.Server) map[Metric]machineload.Gauge {
		out := map[Metric]machineload.Gauge{}
		for _, m := range []Metric{MetricGPUUse, MetricCPULoad, MetricFreeMemory} {
			out[m] = func(context.Context) (machineload.Value, error) {
				asked.Add(1)
				return machineload.Value{Amount: 1}, nil
			}
		}
		out[MetricSwap] = func(context.Context) (machineload.Value, error) {
			return machineload.Value{}, errors.New("no \x1b[31mswap")
		}
		return out
	}
}

// held is a cell whose copies each take d.
func held(d time.Duration) cellDispatch {
	return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return runner.Outcome{}, ctx.Err()
		}
		return made().dispatch(ctx, req, check)
	}
}

func withMetrics(metrics string) func(string) string {
	return func(d string) string {
		return strings.Replace(d, `"concurrency": 2`, `"concurrency": 2, "experiment": {"limit_minutes": 60, "metrics": [`+metrics+`]}`, 1)
	}
}

// TestARunRecordsTheTickedMetricsBesideItsTries: a launch with a local builder
// keeps the metrics the person ticked and no other, each reading naming the
// tries running at it; one that cannot be read is kept as missing and the run
// goes on; the launch answers the peaks of the run and of each builder; and
// nothing is read once it has ended.
func TestARunRecordsTheTickedMetricsBesideItsTries(t *testing.T) {
	r, home, m, rec := laneLab(t, 2, 1, withMetrics(`"gpu_use", "swap"`))
	var asked atomic.Int64
	l := testLauncher(r, home, m, held(150*time.Millisecond))
	l.gauges, l.loadEvery = fakeGauges(&asked), 10*time.Millisecond
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	after := asked.Load()
	all := readingsOf(t, r, m, rec.RunID)
	named := map[string]bool{}
	for _, got := range all {
		if keys := slices.Sorted(maps.Keys(got.Metrics)); !slices.Equal(keys, []Metric{MetricGPUUse, MetricSwap}) {
			t.Fatalf("a reading holds %v; the person ticked the GPU's use and the swap", keys)
		}
		if e := got.Metrics[MetricGPUUse]; e.Value == nil || *e.Value != 1 {
			t.Errorf("the GPU's use is kept as %+v", e)
		}
		if e := got.Metrics[MetricSwap]; e.Value != nil || !strings.Contains(e.Reason, "swap") || strings.Contains(e.Reason, "\x1b") {
			t.Errorf("a swap that does not read is kept as %+v", e)
		}
		local := 0
		for _, try := range got.Tries {
			named[try.Cell] = true
			if strings.HasPrefix(try.Cell, "local-") {
				local++
			}
			if try.Task != "feature-a" || try.Repeat != 1 || try.StartedAt.IsZero() || try.StartedAt.After(got.At) {
				t.Errorf("the reading at %s names %+v", got.At, try)
			}
		}
		if local > 1 {
			t.Errorf("a reading names %d local tries at once: %+v", local, got.Tries)
		}
	}
	if len(named) != 5 {
		t.Errorf("%d readings name the tries of %v, want all five builders", len(all), named)
	}
	if res.LoadLost != "" || res.Load == nil || len(res.Load.Builders) != 5 {
		t.Fatalf("the launch's peaks are %+v, lost %q", res.Load, res.LoadLost)
	}
	for _, p := range append(slices.Collect(maps.Values(res.Load.Builders)), res.Load.Run) {
		if len(p) != 1 || p[MetricGPUUse].Value != 1 {
			t.Errorf("a peak is %+v; want the GPU's use alone", p)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if asked.Load() != after || len(readingsOf(t, r, m, rec.RunID)) != len(all) {
		t.Error("the machine is read after the launch has ended")
	}
}

// TestAStoppedRunStopsItsRecorder: a launch that is stopped in the middle of a
// try keeps the readings it took and takes no more.
func TestAStoppedRunStopsItsRecorder(t *testing.T) {
	r, home, m, rec := laneLab(t, 1, 1, func(d string) string {
		return strings.Replace(d, `"concurrency": 1`, `"concurrency": 1, "experiment": {"limit_minutes": 60, "metrics": ["gpu_use"]}`, 1)
	})
	var asked atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l := testLauncher(r, home, m, held(time.Minute))
	l.loadEvery = 10 * time.Millisecond
	l.gauges = func(run machineload.Tool, server func() machineload.Server) map[Metric]machineload.Gauge {
		out := fakeGauges(&asked)(run, server)
		read := out[MetricGPUUse]
		out[MetricGPUUse] = func(ctx context.Context) (machineload.Value, error) {
			if asked.Load() == 10 {
				cancel()
			}
			return read(ctx)
		}
		return out
	}
	res, err := l.launch(ctx, rec.RunID, nil, nil)
	if err == nil {
		t.Fatal("a stopped launch ended as a whole one")
	}
	after := asked.Load()
	kept := len(readingsOf(t, r, m, rec.RunID))
	if kept == 0 || res.Load == nil {
		t.Errorf("%d readings are kept and the peaks are %+v", kept, res.Load)
	}
	time.Sleep(50 * time.Millisecond)
	if asked.Load() != after || len(readingsOf(t, r, m, rec.RunID)) != kept {
		t.Error("the machine is read after the launch was stopped")
	}
}

// TestARunWithNoLocalBuilderRecordsTheThree: nobody was asked what to record, so
// the processor, the free memory and the swap are; a local builder with nothing
// ticked records nothing, and so does a run that is no experiment's.
func TestARunWithNoLocalBuilderRecordsTheThree(t *testing.T) {
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"schema_version": 1,`,
			`"schema_version": 1, "experiment": {"limit_minutes": 60, "metrics": []},`, 1))
	})
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	var asked atomic.Int64
	l := testLauncher(r, home, m, held(50*time.Millisecond))
	l.gauges, l.loadEvery = fakeGauges(&asked), 10*time.Millisecond
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
		t.Fatal(err)
	}
	all := readingsOf(t, r, m, rec.RunID)
	if len(all) == 0 {
		t.Fatal("an experiment with no local builder records nothing")
	}
	for _, got := range all {
		if keys := slices.Sorted(maps.Keys(got.Metrics)); !slices.Equal(keys, []Metric{MetricCPULoad, MetricFreeMemory, MetricSwap}) {
			t.Fatalf("a reading holds %v", keys)
		}
	}

	for name, edit := range map[string]func(string) string{"nothing ticked": withMetrics(""), "no experiment": func(d string) string { return d }} {
		r, home, m, rec := laneLab(t, 2, 1, edit)
		l := testLauncher(r, home, m, made().dispatch)
		l.gauges, l.loadEvery = fakeGauges(&asked), time.Millisecond
		res, err := l.launch(context.Background(), rec.RunID, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := readingsOf(t, r, m, rec.RunID); len(got) != 0 || res.Load != nil || res.LoadLost != "" {
			t.Errorf("%s: %d readings, peaks %+v, lost %q", name, len(got), res.Load, res.LoadLost)
		}
	}
}

// TestAReadingThatDoesNotReadBackIsNamed: one damaged reading costs its own
// figures, never the others', and the launch says which it was.
func TestAReadingThatDoesNotReadBackIsNamed(t *testing.T) {
	r, home, m, rec := laneLab(t, 2, 1, withMetrics(`"gpu_use"`))
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := proc.WriteState(rec.RunID+"/load/20261216T000000.000000Z.json", []byte("{")); err != nil {
		t.Fatal(err)
	}
	proc.Close()
	// What a launch killed in the middle of a write leaves is no reading.
	if err := os.WriteFile(filepath.Join(runDir(home, m, rec.RunID), "load", ".abcd-tmp-0"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int64
	l := testLauncher(r, home, m, held(30*time.Millisecond))
	l.gauges, l.loadEvery = fakeGauges(&asked), 10*time.Millisecond
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Load == nil || len(res.Load.Run) != 1 || !strings.Contains(res.LoadLost, "20261216T000000") || strings.Contains(res.LoadLost, "tmp") {
		t.Errorf("the peaks are %+v and the launch says %q", res.Load, res.LoadLost)
	}
}

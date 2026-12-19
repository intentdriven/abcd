package machineload

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// The recorder's tests run in a synctest bubble, whose clock is a fake one that
// moves only when every goroutine in it waits.

// kept collects a recorder's readings.
type kept struct {
	mu  sync.Mutex
	all []Reading
	err error
}

func (k *kept) keep(r Reading) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.err != nil {
		return k.err
	}
	k.all = append(k.all, r)
	return nil
}

func reads(v float64) Gauge {
	return func(context.Context) (Value, error) { return Value{Amount: v}, nil }
}

func noTries() []Try { return nil }

// TestReadingsKeepTheirTimesAndNameTheRunningTry: a reading is taken as the
// recorder starts and every 15 seconds after, stamped with its own moment, and
// names the tries under way at it and no others.
func TestReadingsKeepTheirTimesAndNameTheRunningTry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		k := &kept{}
		// The first try runs from 10 s to 40 s, the second from 40 s on.
		one, two := Try{Task: "a", Cell: "x", Repeat: 1, StartedAt: began.Add(10 * time.Second)}, Try{Task: "a", Cell: "y", Repeat: 1, StartedAt: began.Add(40 * time.Second)}
		tries := func() []Try {
			switch at := time.Since(began); {
			case at < 10*time.Second:
				return nil
			case at < 40*time.Second:
				return []Try{one}
			}
			return []Try{two}
		}
		stop := Recorder{Gauges: map[Metric]Gauge{CPULoad: reads(3)}, Tries: tries, Keep: k.keep}.Start(t.Context())
		time.Sleep(61 * time.Second)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		var at []time.Duration
		var who []string
		for _, r := range k.all {
			at = append(at, r.At.Sub(began))
			names := ""
			for _, t := range r.Tries {
				names += t.Cell
			}
			who = append(who, names)
			if e := r.Metrics[CPULoad]; e.Value == nil || *e.Value != 3 || e.Reason != "" {
				t.Errorf("the reading at %s holds %+v", r.At, e)
			}
		}
		if want := []time.Duration{0, 15 * time.Second, 30 * time.Second, 45 * time.Second, 60 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("readings at %v, want %v", at, want)
		}
		if want := []string{"", "x", "x", "y", "y"}; !slices.Equal(who, want) {
			t.Errorf("the readings name the tries of %q, want %q", who, want)
		}
	})
}

// TestAGaugeThatFailsIsMissingAndStopsNothing: a gauge that answers an error, or
// no amount, is stored as missing with its reason, never as zero; the others are
// stored beside it and the readings go on.
func TestAGaugeThatFailsIsMissingAndStopsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k := &kept{}
		stop := Recorder{Tries: noTries, Keep: k.keep, Gauges: map[Metric]Gauge{
			Swap:       reads(0),
			GPUUse:     func(context.Context) (Value, error) { return Value{}, errors.New("no chip") },
			FreeMemory: reads(math.NaN()),
			PowerDraw:  reads(-1),
		}}.Start(t.Context())
		time.Sleep(31 * time.Second)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		if len(k.all) != 3 {
			t.Fatalf("%d readings in 31 seconds, want 3", len(k.all))
		}
		for _, r := range k.all {
			if e := r.Metrics[Swap]; e.Value == nil || *e.Value != 0 {
				t.Errorf("a swap read as zero is %+v", e)
			}
			if e := r.Metrics[GPUUse]; e.Value != nil || e.Reason != "no chip" {
				t.Errorf("a failed gauge is %+v", e)
			}
			for _, m := range []Metric{FreeMemory, PowerDraw} {
				if e := r.Metrics[m]; e.Value != nil || !strings.Contains(e.Reason, "no amount") {
					t.Errorf("%s, read as no amount, is %+v", m, e)
				}
			}
		}
	})
}

// TestAGaugeThatHangsHoldsUpNothing: a gauge that never answers, deaf to its
// context, is missing from every reading, is never asked again beside itself,
// delays no reading and does not keep the recorder from stopping.
func TestAGaugeThatHangsHoldsUpNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k := &kept{}
		began := time.Now()
		// Counted by a call that never ends, so nothing else orders the count.
		var asked atomic.Int32
		release := make(chan struct{})
		defer close(release)
		stop := Recorder{Tries: noTries, Keep: k.keep, Gauges: map[Metric]Gauge{
			CPULoad: reads(1),
			GPUUse: func(context.Context) (Value, error) {
				asked.Add(1)
				<-release
				return Value{}, nil
			},
		}}.Start(t.Context())
		time.Sleep(41 * time.Second)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		if took := time.Since(began); took != 41*time.Second {
			t.Errorf("stopping took %s", took-41*time.Second)
		}
		if n := asked.Load(); len(k.all) != 3 || n != 1 {
			t.Fatalf("%d readings and %d calls of the gauge that hangs, want 3 and 1", len(k.all), n)
		}
		for i, r := range k.all {
			if r.At.Sub(began) != time.Duration(i)*15*time.Second {
				t.Errorf("reading %d was taken at %s", i, r.At.Sub(began))
			}
			if e := r.Metrics[CPULoad]; e.Value == nil {
				t.Errorf("the gauge beside it is %+v", e)
			}
			if e := r.Metrics[GPUUse]; e.Value != nil || e.Reason == "" {
				t.Errorf("the gauge that hangs is %+v", e)
			}
		}
	})
}

// TestNothingIsReadOnceTheRecorderStopped: stop returns with the recorder ended,
// the reading it cut short dropped, and so does the end of its context.
func TestNothingIsReadOnceTheRecorderStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k := &kept{}
		waits := func(ctx context.Context) (Value, error) {
			select {
			case <-time.After(5 * time.Second):
				return Value{Amount: 1}, nil
			case <-ctx.Done():
				return Value{}, ctx.Err()
			}
		}
		for _, end := range []string{"stop", "context"} {
			ctx, cancel := context.WithCancel(t.Context())
			stop := Recorder{Tries: noTries, Keep: k.keep, Gauges: map[Metric]Gauge{CPULoad: waits}}.Start(ctx)
			time.Sleep(17 * time.Second)
			if end == "context" {
				cancel()
				synctest.Wait()
			}
			if err := stop(); err != nil {
				t.Fatal(err)
			}
			cancel()
			had := len(k.all)
			time.Sleep(time.Minute)
			if had != 1 || len(k.all) != 1 {
				t.Errorf("ended by its %s, the recorder kept %d readings and then %d, want 1", end, had, len(k.all))
			}
			k.all = nil
		}
	})
}

// TestAReadingThatCannotBeKeptIsCounted: the recorder goes on past a reading
// that could not be kept, and says so as it stops.
func TestAReadingThatCannotBeKeptIsCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k := &kept{err: errors.New("no room")}
		stop := Recorder{Tries: noTries, Keep: k.keep, Gauges: map[Metric]Gauge{CPULoad: reads(1)}}.Start(t.Context())
		time.Sleep(16 * time.Second)
		if err := stop(); err == nil || !strings.Contains(err.Error(), "2 of the readings") || !strings.Contains(err.Error(), "no room") {
			t.Errorf("two readings that could not be kept end as %v", err)
		}
	})
}

// TestThePeaksAreTheRunsAndEachCellsOwn: the peak of a metric is its highest
// value, of free memory its lowest; a cell's is over its own tries alone, and a
// value the machine measured before a try began is not that try's.
func TestThePeaksAreTheRunsAndEachCellsOwn(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	after := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	val := func(v float64) Entry { return Entry{Value: &v} }
	old := after(20)
	measured := 90.0
	x, y := Try{Task: "a", Cell: "x", Repeat: 1, StartedAt: after(0)}, Try{Task: "a", Cell: "y", Repeat: 1, StartedAt: after(25)}
	run, cells := PeaksOf([]Reading{
		{At: after(0), Metrics: map[Metric]Entry{GPUMemory: val(99), FreeMemory: val(5)}},
		{At: after(15), Tries: []Try{x}, Metrics: map[Metric]Entry{GPUMemory: val(40), FreeMemory: val(60), Swap: {Reason: "no"}}},
		{At: after(30), Tries: []Try{y}, Metrics: map[Metric]Entry{GPUMemory: val(70), FreeMemory: val(30),
			PowerDraw: {Value: &measured, MeasuredAt: &old}}},
		{At: after(45), Tries: []Try{y}, Metrics: map[Metric]Entry{GPUMemory: val(50), FreeMemory: val(45), Swap: val(0)}},
	})
	check := func(who string, p Peaks, want Peaks) {
		t.Helper()
		if len(p) != len(want) {
			t.Errorf("%s peaks at %+v, want %+v", who, p, want)
		}
		for m, w := range want {
			if p[m] != w {
				t.Errorf("%s's %s peaks at %+v, want %+v", who, m, p[m], w)
			}
		}
	}
	check("the run", run, Peaks{GPUMemory: {99, after(0)}, FreeMemory: {5, after(0)}, Swap: {0, after(45)}, PowerDraw: {90, old}})
	check("x", cells["x"], Peaks{GPUMemory: {40, after(15)}, FreeMemory: {60, after(15)}})
	check("y", cells["y"], Peaks{GPUMemory: {70, after(30)}, FreeMemory: {30, after(30)}, Swap: {0, after(45)}})
	if len(cells) != 2 {
		t.Errorf("cells = %v", cells)
	}
}

// TestAReadingNeverNamesATryThatHadNotStarted: a try that becomes visible to the
// recorder after the reading was stamped carries a start later than the reading,
// and the reading leaves it out; the next reading names it.
func TestAReadingNeverNamesATryThatHadNotStarted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		k := &kept{}
		early := Try{Task: "a", Cell: "x", Repeat: 1, StartedAt: began.Add(-time.Second)}
		// The set of tries is read after the stamp, so a try that started in
		// between is in it: here one that starts a microsecond after the first
		// reading's instant.
		late := Try{Task: "a", Cell: "y", Repeat: 1, StartedAt: began.Add(time.Microsecond)}
		tries := func() []Try { return []Try{early, late} }
		stop := Recorder{Gauges: map[Metric]Gauge{CPULoad: reads(3)}, Tries: tries, Keep: k.keep}.Start(t.Context())
		time.Sleep(16 * time.Second)
		if err := stop(); err != nil {
			t.Fatal(err)
		}
		if len(k.all) != 2 {
			t.Fatalf("%d readings, want 2", len(k.all))
		}
		for i, want := range []string{"x", "xy"} {
			got := ""
			for _, tr := range k.all[i].Tries {
				got += tr.Cell
				if tr.StartedAt.After(k.all[i].At) {
					t.Errorf("the reading at %s names %+v, which had not started", k.all[i].At, tr)
				}
			}
			if got != want {
				t.Errorf("reading %d names %q, want %q", i, got, want)
			}
		}
	})
}

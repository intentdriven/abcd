package machineload

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// record.go is the load recorder of a model comparison (spc-2612160118357936
// steps 16 and 17): it reads the machine every RecordEvery while a run's tries
// are made and hands each reading on, with the tries that ran then. It writes
// nothing itself. A gauge that fails, or does not answer, leaves a missing value
// with its reason, never a zero, and holds up neither the run nor the other
// gauges.

// Metric is one thing about the machine a recorder reads.
type Metric string

// The metrics, each with the unit its value is in.
const (
	// GPUUse is how busy the graphics chip is, in percent.
	GPUUse Metric = "gpu_use"
	// GPUMemory is the memory the graphics chip has in use, in bytes.
	GPUMemory Metric = "gpu_memory"
	// ServerMemory is what the model server and the processes it started take,
	// in bytes.
	ServerMemory Metric = "server_memory"
	// FreeMemory is the share of the memory still to be had, in percent.
	FreeMemory Metric = "free_memory"
	// Swap is the memory pushed out to disk, in bytes.
	Swap Metric = "swap"
	// CPULoad is the load average over the last minute: the processes running or
	// waiting to, so the core count is a processor fully busy.
	CPULoad Metric = "cpu_load"
	// TokensPerSecond is how fast the model wrote the answers it finished since
	// the reading before.
	TokensPerSecond Metric = "tokens_per_second"
	// PowerDraw is what the machine draws, in watts.
	PowerDraw Metric = "power_draw"
)

// Value is one metric as a gauge read it.
type Value struct {
	Amount float64
	// Measured is when the machine measured it, where that was before it was
	// asked; zero where the two are one moment.
	Measured time.Time
}

// Gauge reads one metric. It ends when ctx does.
type Gauge func(ctx context.Context) (Value, error)

// Try is one try of a run under way at a reading.
type Try struct {
	Task      string    `json:"task"`
	Cell      string    `json:"cell"`
	Repeat    int       `json:"repeat"`
	StartedAt time.Time `json:"started_at"`
}

// Entry is one metric of a reading: its value, or none and why.
type Entry struct {
	Value *float64 `json:"value"`
	// MeasuredAt is Value.Measured, where the machine measured the value before
	// the reading.
	MeasuredAt *time.Time `json:"measured_at,omitempty"`
	Reason     string     `json:"reason,omitempty"`
}

// Reading is one reading of the machine.
type Reading struct {
	At      time.Time        `json:"at"`
	Tries   []Try            `json:"tries"`
	Metrics map[Metric]Entry `json:"metrics"`
}

// RecordEvery is the time between two readings.
const RecordEvery = 15 * time.Second

// readWithin bounds one reading: a gauge that has not answered by then is
// missing from it. It is short of RecordEvery, so no reading holds up the next.
const readWithin = 10 * time.Second

// maxReason bounds the reason a missing value carries.
const maxReason = 300

// Recorder reads its gauges at a steady pace.
type Recorder struct {
	Gauges map[Metric]Gauge
	// Every is the time between two readings; 0 is RecordEvery.
	Every time.Duration
	// Tries is the tries under way now.
	Tries func() []Try
	// Keep keeps one reading.
	Keep func(Reading) error
}

// Start takes the first reading at once and one every Every after it, until the
// returned stop is called or ctx ends. stop waits for the recorder to have
// ended, dropping a reading it cuts short, and answers how many readings could
// not be kept, if any.
func (r Recorder) Start(ctx context.Context) (stop func() error) {
	ctx, cancel := context.WithCancel(ctx)
	ended := make(chan struct{})
	var err error
	go func() {
		defer close(ended)
		err = r.record(ctx)
	}()
	return func() error {
		cancel()
		<-ended
		return err
	}
}

func (r Recorder) record(ctx context.Context) error {
	every := r.Every
	if every <= 0 {
		every = RecordEvery
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	busy := map[Metric]chan struct{}{}
	lost := 0
	var first error
	for {
		reading := r.read(ctx, busy)
		if ctx.Err() != nil {
			break
		}
		if err := r.Keep(reading); err != nil {
			lost++
			if first == nil {
				first = err
			}
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
		}
	}
	if first != nil {
		return fmt.Errorf("%d of the readings of the machine could not be kept, the first because: %w", lost, first)
	}
	return nil
}

// read takes one reading, every gauge at once. busy holds each gauge's last call
// until it ends: one that outlasts its reading is not asked again beside itself.
func (r Recorder) read(ctx context.Context, busy map[Metric]chan struct{}) Reading {
	at := time.Now().UTC()
	// The tries are read after the stamp, so one that began in between is in the
	// set with a start later than the reading: a reading names only tries that
	// had started by its instant, and the next one names the rest.
	var tries []Try
	for _, t := range r.Tries() {
		if !t.StartedAt.After(at) {
			tries = append(tries, t)
		}
	}
	reading := Reading{At: at, Tries: tries, Metrics: map[Metric]Entry{}}
	ctx, cancel := context.WithTimeout(ctx, readWithin)
	defer cancel()
	type answer struct {
		metric Metric
		entry  Entry
	}
	answers := make(chan answer, len(r.Gauges))
	asked := 0
	for metric, gauge := range r.Gauges {
		if last := busy[metric]; last != nil {
			select {
			case <-last:
			default:
				reading.Metrics[metric] = missing(errors.New("the reading before it has not ended"))
				continue
			}
		}
		done := make(chan struct{})
		busy[metric] = done
		asked++
		reading.Metrics[metric] = missing(fmt.Errorf("it gave no answer within %s", readWithin))
		go func() {
			e := entryOf(gauge(ctx))
			close(done)
			answers <- answer{metric, e}
		}()
	}
	for ; asked > 0; asked-- {
		select {
		case a := <-answers:
			reading.Metrics[a.metric] = a.entry
		case <-ctx.Done():
			return reading
		}
	}
	return reading
}

func missing(why error) Entry {
	reason := why.Error()
	if len(reason) > maxReason {
		reason = strings.ToValidUTF8(reason[:maxReason], "") + "..."
	}
	return Entry{Reason: reason}
}

// entryOf is what a gauge answered as a reading carries it. A value that is no
// amount is missing.
func entryOf(v Value, err error) Entry {
	if err != nil {
		return missing(err)
	}
	if math.IsNaN(v.Amount) || math.IsInf(v.Amount, 0) || v.Amount < 0 {
		return missing(fmt.Errorf("it read as %v, which is no amount", v.Amount))
	}
	e := Entry{Value: &v.Amount}
	if !v.Measured.IsZero() {
		at := v.Measured.UTC()
		e.MeasuredAt = &at
	}
	return e
}

// Peak is the highest value of a metric, or of FreeMemory the lowest, and when
// it was measured.
type Peak struct {
	Value float64   `json:"value"`
	At    time.Time `json:"at"`
}

// Peaks is the peak of each metric that was read at least once.
type Peaks map[Metric]Peak

func (p Peaks) add(m Metric, v float64, at time.Time) {
	if had, ok := p[m]; ok && (m == FreeMemory && v >= had.Value || m != FreeMemory && v <= had.Value) {
		return
	}
	p[m] = Peak{Value: v, At: at}
}

// PeaksOf is the peaks of readings: of the whole run, and of each cell while a
// try of its own ran. A value the machine had measured before a try began is
// not that try's. A cell whose tries met no reading has no peak and stands in
// cells only where a reading names it.
func PeaksOf(readings []Reading) (run Peaks, cells map[string]Peaks) {
	run, cells = Peaks{}, map[string]Peaks{}
	for _, r := range readings {
		for _, t := range r.Tries {
			if cells[t.Cell] == nil {
				cells[t.Cell] = Peaks{}
			}
		}
		for m, e := range r.Metrics {
			if e.Value == nil {
				continue
			}
			at := r.At
			if e.MeasuredAt != nil {
				at = *e.MeasuredAt
			}
			run.add(m, *e.Value, at)
			for _, t := range r.Tries {
				if !at.Before(t.StartedAt) {
					cells[t.Cell].add(m, *e.Value, at)
				}
			}
		}
	}
	return run, cells
}

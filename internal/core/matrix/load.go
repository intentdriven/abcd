package matrix

// load.go has an experiment's run record what the machine was doing while its
// tries were made (spc-2612160118357936 steps 16 and 17). The recorder and its
// gauges are machineload's: the launch starts it as its first copy is about to
// be made, tells it which tries run, keeps each reading beside the run's other
// records and stops it once every lane has ended. A reading that cannot be taken
// or kept is never the run's error.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// loadSchema is a reading's shape version.
const loadSchema = 1

// loadReading is one reading of the machine on a run's records.
type loadReading struct {
	SchemaVersion int    `json:"schema_version"`
	Run           string `json:"run"`
	machineload.Reading
}

// LoadPeaks is the peaks of a run's readings: of the whole run, and of each
// builder while a try of its own ran, by its cell. Free memory's is its lowest.
type LoadPeaks struct {
	Run      machineload.Peaks            `json:"run"`
	Builders map[string]machineload.Peaks `json:"builders"`
}

// loadStamp is a reading's name on the run's records, its moment in UTC, so the
// names sort as the readings were taken.
const loadStamp = "20060102T150405.000000Z"

func loadDir(run string) string { return run + "/load" }

// loadMetrics is what a launch of rec records: the metrics the person ticked
// where a builder is local, and the processor, the free memory and the swap
// where none is and so nobody was asked. A run that is no experiment's records
// nothing.
func loadMetrics(rec RunRecord, d Declaration) []Metric {
	switch {
	case d.Experiment == nil:
		return nil
	case slices.ContainsFunc(rec.Cells, func(c CellPin) bool { return c.Role == RoleBuilder && c.Source == SourceLocal }):
		return d.Experiment.Metrics
	}
	return []Metric{MetricCPULoad, MetricFreeMemory, MetricSwap}
}

// recordLoad starts the recorder of rec's run beside lanes. The stop it returns
// ends the recorder and answers the peaks of everything the run has on record,
// nil where that is nothing, and why a reading is not there, "" where all are.
func (l *copyLauncher) recordLoad(ctx context.Context, rec RunRecord, d Declaration, lanes *laneRun) (stop func() (*LoadPeaks, string)) {
	metrics := loadMetrics(rec, d)
	if l.gauges == nil || len(metrics) == 0 {
		return func() (*LoadPeaks, string) { return nil, "" }
	}
	box := &toolbox{ctx: l.recordGroups(ctx, rec.RunID, "load"),
		backstop: serverBackstop(len(lanes.picks), time.Duration(d.Experiment.LimitMinutes)*time.Minute)}
	have, ask := l.gauges(box.run, l.serverNow(rec, lanes)), map[Metric]machineload.Gauge{}
	for _, m := range metrics {
		if ask[m] = have[m]; ask[m] == nil {
			ask[m] = func(context.Context) (machineload.Value, error) { return machineload.Value{}, errNoGauge }
		}
	}
	end := machineload.Recorder{Gauges: ask, Every: l.loadEvery, Tries: lanes.tries,
		Keep: func(r machineload.Reading) error { return l.keepReading(rec.RunID, r) }}.Start(ctx)
	return func() (*LoadPeaks, string) {
		lost := end()
		box.close()
		peaks, err := l.loadPeaks(rec.RunID)
		if err = errors.Join(lost, err); err != nil {
			return peaks, clipTo(termsafe.SanitizeLine(err.Error()), maxReasonBytes)
		}
		return peaks, ""
	}
}

// serverNow answers the model server the try now running on a local model uses.
// The local lane makes one copy at a time, so there is at most one. An address
// that does not read is no server: a launch cannot begin a copy on one either.
func (l *copyLauncher) serverNow(rec RunRecord, lanes *laneRun) func() machineload.Server {
	base, keys := map[string]string{}, map[string]machineload.Secret{}
	roots, _ := layered.RootsFor(l.repoRoot)
	if api, err := oracle.LoadAPI(roots); err == nil {
		for _, c := range rec.Cells {
			if c.Source == SourceLocal {
				base[c.Cell] = localBase(api, c.Model)
				keys[c.Cell] = localKey(api, c.Model)
			}
		}
	}
	return func() machineload.Server {
		for _, t := range lanes.tries() {
			if base[t.Cell] != "" {
				return machineload.Server{URL: base[t.Cell], Cell: t.Cell, Key: keys[t.Cell]}
			}
		}
		return machineload.Server{}
	}
}

// keepReading writes r to run's records, each reason made one inert line.
func (l *copyLauncher) keepReading(run string, r machineload.Reading) error {
	if r.Tries == nil {
		r.Tries = []machineload.Try{}
	}
	for m, e := range r.Metrics {
		e.Reason = termsafe.SanitizeLine(e.Reason)
		r.Metrics[m] = e
	}
	data, err := encodeCheck(loadReading{SchemaVersion: loadSchema, Run: run, Reading: r})
	if err != nil {
		return err
	}
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return err
	}
	defer proc.Close()
	return proc.WriteState(loadDir(run)+"/"+r.At.Format(loadStamp)+".json", data)
}

// loadPeaks is peaksOf run, read from its lab.
func (l *copyLauncher) loadPeaks(run string) (*LoadPeaks, error) {
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	return peaksOf(proc, run)
}

// peaksOf is the peaks of every reading on run's records, nil where there is
// none. One that does not read is left out and named in the error.
func peaksOf(proc stateReader, run string) (*LoadPeaks, error) {
	names, err := proc.ListState(loadDir(run))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var readings []machineload.Reading
	var bad error
	for _, n := range names {
		// A launch killed as it wrote a reading leaves the hidden file it was
		// writing, which is no reading.
		if strings.HasPrefix(n, ".") {
			continue
		}
		var r loadReading
		raw, err := proc.ReadState(loadDir(run) + "/" + n)
		if err == nil {
			err = jsonstrict.Decode(raw, &r)
		}
		if err == nil && (r.SchemaVersion != loadSchema || r.Run != run) {
			err = fmt.Errorf("it is not a reading of the run at schema_version %d", loadSchema)
		}
		if err != nil {
			if bad == nil {
				bad = fmt.Errorf("the reading %s of the machine does not read: %w", strings.TrimSuffix(n, ".json"), err)
			}
			continue
		}
		readings = append(readings, r.Reading)
	}
	p := &LoadPeaks{}
	p.Run, p.Builders = machineload.PeaksOf(readings)
	return p, bad
}

// began says copy key's try runs from now until the returned function is called.
func (r *laneRun) began(key TrialKey) (ended func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.atWork == nil {
		r.atWork = map[TrialKey]time.Time{}
	}
	r.atWork[key] = time.Now().UTC()
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.atWork, key)
	}
}

// tries is the tries running now, in their keys' order.
func (r *laneRun) tries() []machineload.Try {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]machineload.Try, 0, len(r.atWork))
	for k, at := range r.atWork {
		out = append(out, machineload.Try{Task: k.Task, Cell: k.Cell, Repeat: k.Repeat, StartedAt: at})
	}
	slices.SortFunc(out, func(a, b machineload.Try) int {
		return strings.Compare(a.Task+"/"+a.Cell, b.Task+"/"+b.Cell)
	})
	return out
}

package cilimits

import (
	"fmt"
	"math"
	"time"
)

// Params are the warning rule's numbers (dcn-2612070904215756): the window the
// trend is drawn over, the horizon it is looked ahead by, the fraction of the
// limit the slowest run may stand at, and the fewest runs a trend is drawn
// from. The envelope file may restate the first three.
type Params struct {
	Window   time.Duration
	Horizon  time.Duration
	Fraction float64
	MinRuns  int
}

// maxProjected bounds the line's value at the horizon's end that a raise is
// sized from: a week, past any job a forge runs, so the conversions after it
// stay far inside what a duration holds.
const maxProjected = 7 * 24 * time.Hour

// maxPredictDays bounds how far ahead, or back, a predicted date is drawn:
// ten years.
const maxPredictDays = 3650

// Defaults are the rule's defaults: 28 days, 14 days, nine tenths, five runs.
var Defaults = Params{Window: 28 * 24 * time.Hour, Horizon: 14 * 24 * time.Hour, Fraction: 0.9, MinRuns: 5}

// Figure is one limit's reading: its current setting, the runs it is drawn
// from, the slowest of them and the margin left above it, the trend, whether
// the warning holds and why, and the date the trend reaches the setting. The
// CLI's warning and the dashboard read these same figures (the person's ruling
// of 8 December).
type Figure struct {
	// Job is the forge's name for the job, Limit the first limit's name
	// ("watchdog" or "job cap").
	Job   string `json:"job"`
	Limit string `json:"limit"`
	// SettingSeconds is the first limit's current setting.
	SettingSeconds int64 `json:"setting_seconds"`
	// CapMinutes is the job's cap, which a raise moves.
	CapMinutes int `json:"cap_minutes"`
	// Runs is how many passed runs in the window measured the job.
	Runs int `json:"runs"`
	// SlowestSeconds is the slowest of them, and MarginSeconds the setting
	// less it (negative past the setting).
	SlowestSeconds int64 `json:"slowest_seconds"`
	MarginSeconds  int64 `json:"margin_seconds"`
	// SlowestRun is the slowest run's page.
	SlowestRun string `json:"slowest_run,omitempty"`
	// Trend says a line was drawn (at least MinRuns runs); SecondsPerWeek is
	// its slope.
	Trend          bool    `json:"trend"`
	SecondsPerWeek float64 `json:"seconds_per_week"`
	// Warning holds when the line reaches the setting within the horizon, or
	// the slowest run stands above the fraction of it; Why says which.
	Warning bool   `json:"warning"`
	Why     string `json:"why,omitempty"`
	// Predicted is the date the line reaches the setting, nil when no line
	// was drawn or it does not rise. It may lie in the past, when the line
	// already stands above the setting.
	Predicted *time.Time `json:"predicted,omitempty"`
	// projected is the line's value at the horizon's end, or the slowest run
	// where no line was drawn: what a raise is sized against.
	projected time.Duration
}

// evaluate applies the warning rule to limit l over the samples of its job
// within the window ending at now.
func evaluate(l Limit, samples []Sample, now time.Time, p Params) Figure {
	setting := l.First()
	f := Figure{Job: l.Job, Limit: l.FirstName(), SettingSeconds: int64(setting / time.Second), CapMinutes: l.CapMinutes}
	since := now.Add(-p.Window)
	// One run is one point however many matrix legs it ran: its slowest leg,
	// so a three-leg job does not count each run three times towards MinRuns.
	var runs []Sample
	byRun := map[string]int{}
	for i, s := range samples {
		if !l.Matches(s.Job) || s.At.Before(since) || s.At.After(now) {
			continue
		}
		key := s.RunURL
		if key == "" {
			key = fmt.Sprintf("\x00%d", i)
		}
		if k, ok := byRun[key]; ok {
			if s.Duration > runs[k].Duration {
				runs[k] = s
			}
			continue
		}
		byRun[key] = len(runs)
		runs = append(runs, s)
	}
	var xs, ys []float64
	var slowest time.Duration
	for _, s := range runs {
		f.Runs++
		if s.Duration > slowest {
			slowest, f.SlowestRun = s.Duration, s.RunURL
		}
		xs = append(xs, s.At.Sub(now).Hours()/24)
		ys = append(ys, s.Duration.Seconds())
	}
	f.SlowestSeconds = int64(slowest / time.Second)
	f.MarginSeconds = f.SettingSeconds - f.SlowestSeconds
	f.projected = slowest
	if f.Runs == 0 {
		return f
	}
	if f.Runs >= p.MinRuns {
		if slope, at0, ok := fit(xs, ys); ok {
			f.Trend = true
			f.SecondsPerWeek = math.Round(slope*7*10) / 10
			horizonDays := p.Horizon.Hours() / 24
			if proj := at0 + slope*horizonDays; proj > slowest.Seconds() {
				f.projected = time.Duration(min(proj, maxProjected.Seconds()) * float64(time.Second))
			}
			// A date is predicted only within maxPredictDays either way: a
			// near-flat line reaches the limit past what a duration holds,
			// and converting that overflows into a made-up date.
			if days := (setting.Seconds() - at0) / slope; slope > 0 && !math.IsNaN(days) && !math.IsInf(days, 0) && math.Abs(days) <= maxPredictDays {
				d := now.Add(time.Duration(days * 24 * float64(time.Hour))).UTC().Truncate(24 * time.Hour)
				f.Predicted = &d
				if days <= horizonDays {
					f.Warning = true
					f.Why = fmt.Sprintf("the trend of %d passed runs reaches the %s within %d days", f.Runs, f.Limit, int(horizonDays))
				}
			}
		}
	}
	if !f.Warning && slowest.Seconds() > p.Fraction*setting.Seconds() {
		f.Warning = true
		f.Why = fmt.Sprintf("the slowest passed run stands above %s of the %s", fractionWords(p.Fraction), f.Limit)
	}
	return f
}

// fit is the least-squares line through (xs, ys): its slope and its value at
// x = 0. It fails when every x is the same.
func fit(xs, ys []float64) (slope, at0 float64, ok bool) {
	n := float64(len(xs))
	var sx, sy, sxx, sxy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
		sxx += xs[i] * xs[i]
		sxy += xs[i] * ys[i]
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0, 0, false
	}
	slope = (n*sxy - sx*sy) / den
	return slope, (sy - slope*sx) / n, true
}

// fractionWords words the fraction: "nine tenths" for the default.
func fractionWords(f float64) string {
	if f == 0.9 {
		return "nine tenths"
	}
	return fmt.Sprintf("%.0f%%", f*100)
}

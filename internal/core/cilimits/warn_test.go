package cilimits

import (
	"fmt"
	"math"
	"testing"
	"time"
)

// loopRace is the loop package's race job as it stood on 6 December: a cap of
// 85 minutes under the watchdog's 5-minute margin, so its first limit, the
// watchdog, stood at 80.
var loopRace = Limit{Key: "ubuntu-loop-race", Job: "ubuntu-loop-race", CapMinutes: 85, WatchdogMarginMinutes: 5}

// growth is one sample a day from day from to day to (relative to day0's
// 35th day), growing as the loop package's race run grew from 2244 to 3592
// seconds over the five weeks to 6 December: 38.5 seconds a day.
func growth(from, to int) []Sample {
	var out []Sample
	for d := from; d <= to; d++ {
		secs := 3592 + 38.5*float64(d)
		out = append(out, Sample{Job: "ubuntu-loop-race", RunURL: fmt.Sprintf("run-%d", d), At: dec6.AddDate(0, 0, d),
			Duration: time.Duration(secs * float64(time.Second))})
	}
	return out
}

var dec6 = time.Date(2026, 12, 6, 6, 0, 0, 0, time.UTC)

// TestTheWarningRuleOnTheSixDecemberFigures: drawn from 6 December's figures,
// the line through the last 28 days rises about 270 seconds a week and reaches
// the 80-minute watchdog about a month out, so no warning holds yet; eighteen
// days later, still under nine tenths of the limit, the line reaches it inside
// the 14-day horizon and the warning holds, about two weeks ahead.
func TestTheWarningRuleOnTheSixDecemberFigures(t *testing.T) {
	f := evaluate(loopRace, growth(-35, 0), dec6, Defaults)
	if f.Warning || !f.Trend {
		t.Fatalf("on 6 December: warning %v, trend %v; want a trend and no warning yet (%+v)", f.Warning, f.Trend, f)
	}
	if f.SettingSeconds != 4800 || f.Limit != "watchdog" || f.CapMinutes != 85 {
		t.Errorf("setting %ds (%s), cap %d; want the watchdog at 4800s under the 85-minute cap", f.SettingSeconds, f.Limit, f.CapMinutes)
	}
	if math.Abs(f.SecondsPerWeek-269.5) > 1 {
		t.Errorf("slope %.1f s/week; want about 270", f.SecondsPerWeek)
	}
	if f.Runs != 29 {
		t.Errorf("runs %d; want the 29 inside the 28-day window", f.Runs)
	}
	if f.SlowestSeconds != 3592 || f.MarginSeconds != 4800-3592 || f.SlowestRun != "run-0" {
		t.Errorf("slowest %ds (%s), margin %ds; want 3592s from run-0 and a margin of %ds", f.SlowestSeconds, f.SlowestRun, f.MarginSeconds, 4800-3592)
	}
	if f.Predicted == nil || f.Predicted.Sub(dec6) < 30*24*time.Hour || f.Predicted.Sub(dec6) > 33*24*time.Hour {
		t.Errorf("predicted %v; want about 31 days after 6 December", f.Predicted)
	}

	later := dec6.AddDate(0, 0, 18)
	g := evaluate(loopRace, growth(-35, 18), later, Defaults)
	if !g.Warning || g.SlowestSeconds > 4320 {
		t.Fatalf("18 days on: warning %v, slowest %ds; want the trend's warning while under nine tenths (%+v)", g.Warning, g.SlowestSeconds, g)
	}
	if g.Predicted == nil || g.Predicted.After(later.Add(Defaults.Horizon)) || g.Predicted.Before(later) {
		t.Errorf("predicted %v; want inside the 14 days after %v", g.Predicted, later)
	}
	if g.Why == "" {
		t.Errorf("a warning carries no reason")
	}
}

// TestFewerThanFiveRunsDrawNoTrendAndOnlyNineTenthsWarns: under five passed
// runs no line is drawn, however steep, and the warning holds only when the
// slowest stands above nine tenths of the limit.
func TestFewerThanFiveRunsDrawNoTrendAndOnlyNineTenthsWarns(t *testing.T) {
	steep := []Sample{
		{Job: "ubuntu-loop-race", At: dec6.AddDate(0, 0, -3), Duration: 1000 * time.Second},
		{Job: "ubuntu-loop-race", At: dec6.AddDate(0, 0, -2), Duration: 2000 * time.Second},
		{Job: "ubuntu-loop-race", At: dec6.AddDate(0, 0, -1), Duration: 3000 * time.Second},
		{Job: "ubuntu-loop-race", At: dec6, Duration: 4000 * time.Second},
	}
	f := evaluate(loopRace, steep, dec6, Defaults)
	if f.Trend || f.Warning || f.Predicted != nil {
		t.Fatalf("four runs under nine tenths: trend %v, warning %v, predicted %v; want neither", f.Trend, f.Warning, f.Predicted)
	}
	steep[3].Duration = 4400 * time.Second
	if g := evaluate(loopRace, steep, dec6, Defaults); !g.Warning || g.Trend {
		t.Fatalf("four runs, the slowest above nine tenths: trend %v, warning %v; want the nine-tenths warning alone", g.Trend, g.Warning)
	}
}

// TestTheFigureMeasuresOnlyItsOwnJobInsideTheWindow: another job's runs, a
// run before the window and a matrix leg are told apart by the job's name.
func TestTheFigureMeasuresOnlyItsOwnJobInsideTheWindow(t *testing.T) {
	s := []Sample{
		{Job: "ubuntu-loop-race", At: dec6, Duration: time.Hour},
		{Job: "ubuntu-loop-race (2)", At: dec6, Duration: 70 * time.Minute},
		{Job: "ubuntu-suite", At: dec6, Duration: 2 * time.Hour},
		{Job: "ubuntu-loop-race", At: dec6.AddDate(0, 0, -29), Duration: 3 * time.Hour},
	}
	f := evaluate(loopRace, s, dec6, Defaults)
	if f.Runs != 2 || f.SlowestSeconds != 4200 {
		t.Fatalf("runs %d, slowest %ds; want the job and its matrix leg inside the window (2, 4200s)", f.Runs, f.SlowestSeconds)
	}
}

// TestReadLimitsFindsTheTestJobsAndTheirWatchdog: the jobs with a cap above
// the short gates are the test jobs; a job that runs under the watchdog has its
// first limit at its cap less the workflow's margin, and one that does not is
// measured against its cap.
func TestReadLimitsFindsTheTestJobsAndTheirWatchdog(t *testing.T) {
	wf := []byte(`
name: CI
env:
  ABCD_CI_WATCHDOG_MARGIN_MINUTES: 5
jobs:
  lint:
    timeout-minutes: 5
  gate:
    timeout-minutes: 10
  suite:
    name: Unit suite
    timeout-minutes: 115
    env:
      ABCD_CI_JOB_CAP_MINUTES: 115
  e2e:
    timeout-minutes: "40"
  caller:
    uses: ./.github/workflows/other.yml
  dynamic:
    timeout-minutes: ${{ inputs.cap }}
`)
	got, err := readLimits(wf)
	if err != nil {
		t.Fatal(err)
	}
	want := []Limit{
		{Key: "e2e", Job: "e2e", CapMinutes: 40},
		{Key: "suite", Job: "Unit suite", CapMinutes: 115, WatchdogMarginMinutes: 5},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("readLimits = %+v; want %+v", got, want)
	}
	if got[1].First() != 110*time.Minute || got[0].First() != 40*time.Minute {
		t.Errorf("first limits %v, %v; want 110m under the watchdog and 40m at the cap", got[1].First(), got[0].First())
	}
	if _, err := readLimits([]byte("jobs: [")); err == nil {
		t.Errorf("a workflow that does not parse gave limits")
	}
}

// TestANearFlatTrendGivesNoPredictedDate: a line that rises by a hair would
// reach the limit thousands of years out, past what a duration holds, so no
// date is predicted and no warning drawn from it, rather than a date the
// overflow made up.
func TestANearFlatTrendGivesNoPredictedDate(t *testing.T) {
	var s []Sample
	for d := -9; d <= 0; d++ {
		s = append(s, Sample{Job: "ubuntu-loop-race", RunURL: fmt.Sprintf("run-%d", d), At: dec6.AddDate(0, 0, d),
			Duration: 3000*time.Second + time.Duration(d+10)*time.Nanosecond})
	}
	f := evaluate(loopRace, s, dec6, Defaults)
	if !f.Trend || f.Predicted != nil || f.Warning {
		t.Fatalf("a near-flat line: trend %v, predicted %v, warning %v; want a trend, no date and no warning", f.Trend, f.Predicted, f.Warning)
	}
}

// TestMatrixLegsCountAsOneRunAndTheSlowestLegIsTheSample: a job's matrix legs
// in one run are one run, measured by its slowest leg, so two runs of a
// three-leg job are two runs, too few for a trend.
func TestMatrixLegsCountAsOneRunAndTheSlowestLegIsTheSample(t *testing.T) {
	var s []Sample
	for r := range 2 {
		for leg := 1; leg <= 3; leg++ {
			s = append(s, Sample{Job: fmt.Sprintf("ubuntu-loop-race (%d)", leg), RunURL: fmt.Sprintf("run-%d", r),
				At: dec6.AddDate(0, 0, r-2), Duration: time.Duration(40+leg+r*10) * time.Minute})
		}
	}
	f := evaluate(loopRace, s, dec6, Defaults)
	if f.Runs != 2 || f.Trend || f.SlowestSeconds != 53*60 || f.SlowestRun != "run-1" {
		t.Fatalf("two runs of three legs: runs %d, trend %v, slowest %ds (%s); want 2 runs, no trend, the slowest leg 53m of run-1", f.Runs, f.Trend, f.SlowestSeconds, f.SlowestRun)
	}
}

// TestAStepTrendsProjectionIsClamped: a line that climbs steeply projects no
// further than maxProjected, so the raise sized from it stays in bounds.
func TestAStepTrendsProjectionIsClamped(t *testing.T) {
	var s []Sample
	for d := -5; d <= 0; d++ {
		s = append(s, Sample{Job: "ubuntu-loop-race", RunURL: fmt.Sprintf("run-%d", d), At: dec6.AddDate(0, 0, d),
			Duration: time.Duration(d+6) * 24 * time.Hour})
	}
	f := evaluate(loopRace, s, dec6, Defaults)
	if f.projected > maxProjected || f.projected <= 0 {
		t.Fatalf("projected %v; want at most %v", f.projected, maxProjected)
	}
}

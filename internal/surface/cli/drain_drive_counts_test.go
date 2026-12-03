package cli

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// The counts a drive keeps across its drains, carried across its re-execution
// (spc-2611251810508418 step 5; dcn-2611291045341738).

// TestAReexecutionCarriesTheDrivesCounts: the re-execution passes the counts of
// the drains the drive went on past, as the loop last handed them, in place of
// any a resumed process was given, and the start it becomes hands them to the
// loop, so the drive's end and its state count every drain it worked.
func TestAReexecutionCarriesTheDrivesCounts(t *testing.T) {
	w := newUpdateWorld(t)
	driveArgs = func() []string {
		return []string{"abcd", "drain", "--drive", "--yes", "--max", "9", "--opened", "1", "--drain-number=1", "--drive-counts=lanes_opened=1"}
	}
	u := w.step(t)
	u.counted(4, 2)
	u.folded(loop.DrainCounts{LanesOpened: 3, PullRequests: 2, Judgements: 1, Spend: loop.DrainSpend{AgentRuns: 7}})
	u.atBoundary(context.Background())
	if len(w.reexecs) != 1 {
		t.Fatalf("re-executed %d times", len(w.reexecs))
	}
	const carried = "lanes_opened=3,pull_requests=2,judgements=1,agent_runs=7"
	args := w.reexecs[0].args
	if i := slices.Index(args, driveCountsFlag); i < 0 || i+1 >= len(args) || args[i+1] != carried ||
		slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, driveCountsFlag+"=") }) {
		t.Fatalf("args %q, want %s %s in place of the one given", args, driveCountsFlag, carried)
	}

	resumed := newUpdateWorld(t)
	resumed.useRelease(updTo)
	resumed.recordTerminal(t)
	standInHarness(t, true, wallInit+wallResult)
	resumed.liveDrain(t, 0)
	var out, errb strings.Builder
	if code := Run(resumeArgs("--max", "9", driveCountsFlag, carried), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if c := resumed.terminal.Carried; c.LanesOpened != 3 || c.PullRequests != 2 || c.Judgements != 1 || c.Spend.AgentRuns != 7 {
		t.Fatalf("the loop is handed the carried counts %+v", c)
	}
}

// TestADriveWithNothingCountedCarriesNoCounts: a drive that went on past no
// drain that counted anything writes no --drive-counts.
func TestADriveWithNothingCountedCarriesNoCounts(t *testing.T) {
	w := newUpdateWorld(t)
	driveArgs = func() []string { return []string{"abcd", "drain", "--drive", "--yes"} }
	w.step(t).atBoundary(context.Background())
	if len(w.reexecs) != 1 || slices.Contains(w.reexecs[0].args, driveCountsFlag) {
		t.Fatalf("got %v, want one re-execution with no %s", w.reexecs, driveCountsFlag)
	}
}

// TestDriveCountsAreADrivesOwn: a start a person typed that names the counts,
// and a bare drain that does, are refused before anything starts.
func TestDriveCountsAreADrivesOwn(t *testing.T) {
	for name, args := range map[string][]string{
		"on a typed drive": {"drain", "--drive", "--yes", driveCountsFlag, "lanes_opened=3"},
		"on a bare drain":  {"drain", driveCountsFlag, "lanes_opened=3"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newUpdateWorld(t)
			w.passWalls(t)
			var out, errb strings.Builder
			code := Run(args, &out, &errb)
			if code != 2 || w.terminalCalls != 0 {
				t.Fatalf("exit %d, %d loop runs; want a refusal with nothing started:\n%s%s", code, w.terminalCalls, out.String(), errb.String())
			}
			if text := errb.String(); !strings.Contains(text, driveCountsFlag) || !strings.Contains(text, "a drive's own") {
				t.Fatalf("the refusal does not name the flag as a drive's own:\n%s", text)
			}
		})
	}
}

// TestDriveCountsThatAreNotADrivesAreRefused: a resuming start whose counts are
// not ones a drive writes is refused whole, naming the flag and repeating no
// value, before the loop runs.
func TestDriveCountsThatAreNotADrivesAreRefused(t *testing.T) {
	for _, value := range []string{"", "lanes_opened", "lanes_opened=", "lanes_opened=-1", "lanes_opened=+1", "lanes_opened=1,lanes_opened=2",
		"in_progress=1", "rule_flags=1", "no_such_count=1", "lanes_opened=1000001", "lanes_opened=99999999999999999999",
		"lanes_opened=1,", "lanes_opened=1;homes=2", strings.Repeat("homes=1,", 70) + "homes=1"} {
		t.Run(value, func(t *testing.T) {
			w := newUpdateWorld(t)
			w.useRelease(updTo)
			w.recordTerminal(t)
			standInHarness(t, true, wallInit+wallResult)
			w.liveDrain(t, 0)
			var out, errb strings.Builder
			code := Run(resumeArgs("--max", "9", driveCountsFlag, value), &out, &errb)
			if code != 2 || w.terminalCalls != 0 {
				t.Fatalf("exit %d, %d loop runs; want a refusal with nothing started:\n%s%s", code, w.terminalCalls, out.String(), errb.String())
			}
			if text := errb.String(); !strings.Contains(text, driveCountsFlag) || (value != "" && strings.Contains(text, value)) {
				t.Fatalf("the refusal does not name the flag, or repeats the value:\n%s", text)
			}
		})
	}
}

// TestDriveCountsRoundTrip: what a drive writes it reads back, each count up to
// the bound, and a count past the bound is written at the bound.
func TestDriveCountsRoundTrip(t *testing.T) {
	c := loop.DrainCounts{LanesOpened: 12, PullRequests: 9, LanesHandedBack: 3, Promotions: 1, DecisionRecords: 2, Homes: 4,
		Judgements: 5, Spend: loop.DrainSpend{AgentRuns: maxDriveCount, Implementers: 7, Validators: 6}, HandBacksNoPR: 8}
	got, err := parseDriveCounts(formatDriveCounts(c))
	if err != nil || got.LanesOpened != 12 || got.PullRequests != 9 || got.LanesHandedBack != 3 || got.Promotions != 1 ||
		got.DecisionRecords != 2 || got.Homes != 4 || got.Judgements != 5 || got.Spend.AgentRuns != maxDriveCount ||
		got.Spend.Implementers != 7 || got.Spend.Validators != 6 || got.HandBacksNoPR != 8 {
		t.Fatalf("read back %+v, %v from %q", got, err, formatDriveCounts(c))
	}
	if v := formatDriveCounts(loop.DrainCounts{LanesOpened: maxDriveCount + 5}); v != "lanes_opened=1000000" {
		t.Fatalf("a count past the bound is written %q", v)
	}
}

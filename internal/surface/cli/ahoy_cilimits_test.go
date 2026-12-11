package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/cilimits"
)

// warningReport is a reading in which the loop job's watchdog warning holds,
// with a prepared raise, and the suite job has room.
func warningReport() cilimits.Report {
	predicted := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	return cilimits.Report{
		Workflow: "ci.yml", Branch: "main", ReadAt: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC), QueueMinutes: 90, Envelope: true,
		Figures: []cilimits.Figure{
			{Job: "ubuntu-loop-race", Limit: "watchdog", SettingSeconds: 4800, CapMinutes: 85, Runs: 29, SlowestSeconds: 4285, MarginSeconds: 515,
				Trend: true, SecondsPerWeek: 269.5, Warning: true, Why: "the trend of 29 passed runs reaches the watchdog within 14 days", Predicted: &predicted},
			{Job: "ubuntu-suite", Limit: "watchdog", SettingSeconds: 6600, CapMinutes: 115, Runs: 29, SlowestSeconds: 3000, MarginSeconds: 3600},
		},
		Raises: []cilimits.Raise{{Job: "ubuntu-loop-race", JobCapFrom: 85, JobCapTo: 100, QueueFrom: 90, QueueTo: 105}},
		Next:   map[string]string{"ubuntu-loop-race": "speed work first: a shard; then the prepared raise, which only the person applies: x"},
	}
}

// TestTheRemoteAuditPrintsEachLimitAndTheNextMove: the remote audit prints
// what it read, each test job's limit with its setting, runs, slowest, margin,
// trend and date, and under a warning the next move, speed work first.
func TestTheRemoteAuditPrintsEachLimitAndTheNextMove(t *testing.T) {
	rep := warningReport()
	var b bytes.Buffer
	renderCILimits(&b, &rep)
	out := b.String()
	for _, want := range []string{
		"ci limits: ci.yml on main, read 2026-12-08; merge queue timeout 90m; envelope set",
		"ci limit:  ubuntu-loop-race watchdog at 80m: 29 passed runs, slowest 71m 25s, margin 8m 35s, trend +270s a week, reaches it 2026-12-22 [warning]",
		"next: speed work first",
		"ci limit:  ubuntu-suite watchdog at 110m: 29 passed runs, slowest 50m, margin 60m",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the remote audit printed:\n%s\nwant it to carry %q", out, want)
		}
	}
	if strings.Count(out, "next:") != 1 {
		t.Errorf("the remote audit printed:\n%s\nwant a next move under the warning alone", out)
	}

	b.Reset()
	renderCILimits(&b, &cilimits.Report{Unread: "no passed run of ci.yml on main in the window, so nothing is measured"})
	if got := b.String(); got != "  ci limits: no passed run of ci.yml on main in the window, so nothing is measured\n" {
		t.Errorf("an unread reading printed %q; want its one line", got)
	}
}

// TestTheRemoteAuditsJSONKeepsItsFieldsAndAddsTheReading: --json carries the
// audit's own fields where they were and the reading under ci_limits.
func TestTheRemoteAuditsJSONKeepsItsFieldsAndAddsTheReading(t *testing.T) {
	rep := warningReport()
	data, err := json.Marshal(remoteReadOutput{RemoteResult: ahoy.RemoteResult{Repo: "example-org/example-app", Status: "clean"}, CILimits: &rep})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["repo"] != "example-org/example-app" || doc["status"] != "clean" {
		t.Errorf("the audit's own fields moved: %s", data)
	}
	lim, ok := doc["ci_limits"].(map[string]any)
	if !ok || len(lim["figures"].([]any)) != 2 || len(lim["raises"].([]any)) != 1 {
		t.Errorf("ci_limits = %v; want the figures and the prepared raise", doc["ci_limits"])
	}
}

// TestTheBoardShowsOneLineWhileAWarningHolds: the board reads the kept
// reading and shows one line, naming the first warning's setting, margin and
// date and how many more hold; with no warning or no reading kept it shows
// none.
func TestTheBoardShowsOneLineWhileAWarningHolds(t *testing.T) {
	dir := t.TempDir()
	gitInitAt(t, dir)
	var stderr bytes.Buffer
	if got := boardCILimits(dir, &stderr); got != nil {
		t.Fatalf("no reading kept: %+v; want no line", got)
	}
	rep := warningReport()
	rep.Figures = append(rep.Figures, rep.Figures[0])
	rep.Figures[2].Job = "macos-suite"
	if err := cilimits.WriteCache(dir, rep); err != nil {
		t.Fatal(err)
	}
	got := boardCILimits(dir, &stderr)
	row := ciLimitsRow(got)
	if row == nil {
		t.Fatalf("a warning kept: no line (stderr %q)", stderr.String())
	}
	want := "ubuntu-loop-race's watchdog at 80m has 8m 35s of margin, the trend reaches it 2026-12-22, and 1 more (read 2026-12-08) — `abcd ahoy --remote`"
	if row.Label != "ci limits" || row.Text != want {
		t.Errorf("row = %q: %q; want ci limits: %q", row.Label, row.Text, want)
	}
	calm := warningReport()
	calm.Figures = calm.Figures[1:]
	if err := cilimits.WriteCache(dir, calm); err != nil {
		t.Fatal(err)
	}
	if got := boardCILimits(dir, &stderr); got != nil || ciLimitsRow(got) != nil {
		t.Errorf("no warning holds: %+v; want no line", got)
	}
}

// TestTheRemoteAuditPrintsTheRuleInForceAndATruncatedRecord: the window,
// horizon, fraction and queue ceiling in force are printed with where they
// came from, so an envelope that restates them is seen, and a record the
// page cap cut is said.
func TestTheRemoteAuditPrintsTheRuleInForceAndATruncatedRecord(t *testing.T) {
	rep := warningReport()
	rep.Rule = cilimits.Rule{WindowDays: 28, HorizonDays: 7, Fraction: 0.95, Source: "envelope"}
	rep.QueueCeilingMinutes = 120
	rep.Truncated = true
	var b bytes.Buffer
	renderCILimits(&b, &rep)
	out := b.String()
	for _, want := range []string{
		"ci rule:   window 28 days, horizon 7 days, fraction 0.95, queue ceiling 120m, from the envelope",
		"the forge held more passed runs than one reading reads, so the oldest of the window went unread",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the remote audit printed:\n%s\nwant it to carry %q", out, want)
		}
	}
}

// TestARefusedRemoteReadAsksTheForgeNothing: where the read is refused, an
// unmanaged folder, the CI limits are not read at all.
func TestARefusedRemoteReadAsksTheForgeNothing(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	asked := false
	old := ciLimitsRead
	ciLimitsRead = func(context.Context, string) *cilimits.Report { asked = true; return nil }
	t.Cleanup(func() { ciLimitsRead = old })
	out := string(runCLI(t, "ahoy", "--remote"))
	if !strings.Contains(out, "refused") {
		t.Fatalf("an unmanaged folder was not refused:\n%s", out)
	}
	if asked {
		t.Fatalf("a refused read took the CI limits reading")
	}
}

// TestTheRuleLinePrintsTheFractionAsSet: a fraction of 0.995 prints as set,
// never rounded up to 1.00.
func TestTheRuleLinePrintsTheFractionAsSet(t *testing.T) {
	rep := warningReport()
	rep.Rule = cilimits.Rule{WindowDays: 28, HorizonDays: 14, Fraction: 0.995, Source: "envelope"}
	var b bytes.Buffer
	renderCILimits(&b, &rep)
	if !strings.Contains(b.String(), "fraction 0.995,") {
		t.Fatalf("the rule line:\n%s\nwant the fraction 0.995 as set", b.String())
	}
}

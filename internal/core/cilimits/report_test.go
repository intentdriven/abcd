package cilimits

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeForge answers the runs and jobs it holds, counting the questions.
type fakeForge struct {
	runs      []Run
	jobs      map[int64][]Job
	runsErr   error
	truncated bool
	asked     int
}

func (f *fakeForge) Runs(context.Context, string, string, time.Time) ([]Run, bool, error) {
	return f.runs, f.truncated, f.runsErr
}

func (f *fakeForge) Jobs(_ context.Context, id int64) ([]Job, error) {
	f.asked++
	return f.jobs[id], nil
}

// checkout lays out a managed checkout naming ci.yml as its scheduled
// workflow, with the loop job under the watchdog and a mirror holding the
// queue's 90 minutes.
func checkout(t *testing.T, envelope string) string {
	t.Helper()
	root := writeEnvelope(t, envelope)
	files := map[string]string{
		".abcd/config.json": `{"status":{"scheduled_workflow":"ci.yml"}}`,
		".github/workflows/ci.yml": "env:\n  ABCD_CI_WATCHDOG_MARGIN_MINUTES: 5\njobs:\n  ubuntu-loop-race:\n    timeout-minutes: 85\n" +
			"    env:\n      ABCD_CI_JOB_CAP_MINUTES: 85\n  lint:\n    timeout-minutes: 5\n",
		".abcd/work/rulesets/main-protection.json": `{"rules":[{"type":"merge_queue","parameters":{"check_response_timeout_minutes":90}}]}`,
	}
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// forgeOf is a forge holding one passed scheduled run a day from samples, plus
// a failed run that would warn on its own if it were counted.
func forgeOf(samples []Sample) *fakeForge {
	f := &fakeForge{jobs: map[int64][]Job{}}
	for i, s := range samples {
		id := int64(i + 1)
		f.runs = append(f.runs, Run{ID: id, Event: "schedule", HeadBranch: "main", Conclusion: "success", CreatedAt: s.At, URL: s.RunURL})
		f.jobs[id] = []Job{{Name: s.Job, Conclusion: "success", Started: s.At, Completed: s.At.Add(s.Duration)}}
	}
	f.runs = append(f.runs, Run{ID: 999, Event: "merge_group", HeadBranch: "gh-readonly-queue/main/pr-1-a", Conclusion: "failure", CreatedAt: samples[len(samples)-1].At})
	f.jobs[999] = []Job{{Name: "ubuntu-loop-race", Conclusion: "success", Started: dec6, Completed: dec6.Add(3 * time.Hour)}}
	return f
}

// TestTheReadingWarnsWithNoEnvelopeAndProposesNoRaise: with no envelope the
// warning still shows, with its setting, margin and predicted date, and its
// next move is speed work with no raise; the failed run's jobs are never asked
// for.
func TestTheReadingWarnsWithNoEnvelopeAndProposesNoRaise(t *testing.T) {
	later := dec6.AddDate(0, 0, 18)
	forge := forgeOf(growth(-35, 18))
	rep := Read(context.Background(), checkout(t, ""), "main", forge, later)
	if rep.Unread != "" {
		t.Fatalf("Unread = %q", rep.Unread)
	}
	if rep.Envelope || len(rep.Raises) != 0 || rep.QueueMinutes != 90 {
		t.Fatalf("envelope %v, raises %+v, queue %d; want no envelope, no raise, the mirror's 90", rep.Envelope, rep.Raises, rep.QueueMinutes)
	}
	w := rep.Warnings()
	if len(w) != 1 || w[0].Job != "ubuntu-loop-race" || w[0].SettingSeconds != 4800 || w[0].Predicted == nil {
		t.Fatalf("warnings = %+v; want the loop job's, against its 80-minute watchdog, with a date", w)
	}
	if next := rep.Next["ubuntu-loop-race"]; !strings.HasPrefix(next, "speed work first") || !strings.Contains(next, "no raise is proposed") {
		t.Errorf("next move %q; want speed work first and no raise", next)
	}
	if forge.asked != 29 {
		t.Errorf("jobs asked for %d runs; want the 29 counted ones only", forge.asked)
	}
}

// TestTheReadingPreparesTheRaiseInsideTheEnvelope: with an envelope the same
// reading prepares the raise, and only names it; the report's next move
// names it as the person's to apply.
func TestTheReadingPreparesTheRaiseInsideTheEnvelope(t *testing.T) {
	later := dec6.AddDate(0, 0, 18)
	rep := Read(context.Background(), checkout(t, goodEnvelope), "main", forgeOf(growth(-35, 18)), later)
	if !rep.Envelope || len(rep.Raises) != 1 || rep.Raises[0].JobCapTo != 100 || rep.Raises[0].QueueTo != 105 {
		t.Fatalf("envelope %v, raises %+v; want one raise to 100 with the queue to 105", rep.Envelope, rep.Raises)
	}
	if next := rep.Next["ubuntu-loop-race"]; !strings.Contains(next, "only the person applies") {
		t.Errorf("next move %q; want the raise named as the person's to apply", next)
	}
}

// TestTheReadingSaysWhyItReportsNothing: no scheduled workflow, a forge that
// does not answer and no passed run each give one line and no figure.
func TestTheReadingSaysWhyItReportsNothing(t *testing.T) {
	bare := t.TempDir()
	if rep := Read(context.Background(), bare, "main", &fakeForge{}, dec6); rep.Unread == "" || len(rep.Figures) != 0 {
		t.Errorf("no configuration: %+v; want an unread line", rep)
	}
	if rep := Read(context.Background(), checkout(t, ""), "main", &fakeForge{runsErr: errors.New("gh is not signed in")}, dec6); !strings.Contains(rep.Unread, "gh is not signed in") {
		t.Errorf("forge error: Unread %q; want the forge's reason", rep.Unread)
	}
	if rep := Read(context.Background(), checkout(t, ""), "main", &fakeForge{}, dec6); !strings.Contains(rep.Unread, "no passed run") {
		t.Errorf("no runs: Unread %q; want no passed run named", rep.Unread)
	}
	broken := strings.Replace(goodEnvelope, `"ceiling_minutes":120`, `"ceiling_minutes":150`, 1)
	rep := Read(context.Background(), checkout(t, broken), "main", forgeOf(growth(-35, 18)), dec6.AddDate(0, 0, 18))
	if rep.EnvelopeError == "" || len(rep.Raises) != 0 || len(rep.Warnings()) != 1 {
		t.Errorf("a broken envelope: error %q, raises %+v; want the error named, no raise, the warning kept", rep.EnvelopeError, rep.Raises)
	}
}

// TestTheCacheKeepsTheReadingForTheBoard: the reading written to the local
// tier reads back with the same figures; no cache is no reading.
func TestTheCacheKeepsTheReadingForTheBoard(t *testing.T) {
	root := t.TempDir()
	if rep, err := ReadCache(root); rep != nil || err != nil {
		t.Fatalf("ReadCache with none kept = %+v, %v", rep, err)
	}
	want := Read(context.Background(), checkout(t, ""), "main", forgeOf(growth(-35, 18)), dec6.AddDate(0, 0, 18))
	if err := WriteCache(root, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCache(root)
	if err != nil || got == nil {
		t.Fatalf("ReadCache = %v, %v", got, err)
	}
	if fmt.Sprint(got.Warnings()[0].Predicted) != fmt.Sprint(want.Warnings()[0].Predicted) || got.Warnings()[0].MarginSeconds != want.Warnings()[0].MarginSeconds {
		t.Fatalf("the kept reading's warning differs: %+v vs %+v", got.Warnings(), want.Warnings())
	}
}

// TestACrowdedWindowIsReadFromItsStartToItsEnd: past the runs one reading
// asks jobs for, the runs kept are spread over the window, its oldest and its
// newest among them.
func TestACrowdedWindowIsReadFromItsStartToItsEnd(t *testing.T) {
	var runs []Run
	for i := range 200 {
		runs = append(runs, Run{ID: int64(i), CreatedAt: day0.Add(time.Duration(i) * time.Hour)})
	}
	got := spread(runs, maxRunsRead)
	if len(got) != maxRunsRead || got[0].ID != 0 || got[len(got)-1].ID != 199 {
		t.Fatalf("spread kept %d runs from %d to %d; want %d from the oldest (0) to the newest (199)", len(got), got[0].ID, got[len(got)-1].ID, maxRunsRead)
	}
}

// TestABrokenEnvelopeIsNamedInTheNextMove: an envelope that cannot be read
// is not called absent: the next move says it could not be read.
func TestABrokenEnvelopeIsNamedInTheNextMove(t *testing.T) {
	broken := strings.Replace(goodEnvelope, `"ceiling_minutes":120`, `"ceiling_minutes":150`, 1)
	rep := Read(context.Background(), checkout(t, broken), "main", forgeOf(growth(-35, 18)), dec6.AddDate(0, 0, 18))
	next := rep.Next["ubuntu-loop-race"]
	if !strings.Contains(next, "could not be read") || strings.Contains(next, "no envelope is set") {
		t.Fatalf("next move %q; want the envelope named as unreadable, not absent", next)
	}
}

// TestATruncatedRecordIsSaid: when the forge held more runs than the reading
// asks for, the report says so.
func TestATruncatedRecordIsSaid(t *testing.T) {
	forge := forgeOf(growth(-35, 18))
	forge.truncated = true
	if rep := Read(context.Background(), checkout(t, ""), "main", forge, dec6.AddDate(0, 0, 18)); !rep.Truncated {
		t.Fatalf("a truncated record: Truncated false; want it said")
	}
}

// TestTheRuleInForceIsReported: the window, horizon and fraction in force and
// the queue's ceiling are carried, so an envelope that restates them is seen.
func TestTheRuleInForceIsReported(t *testing.T) {
	env := strings.Replace(goodEnvelope, `"margin"`, `"horizon_days":7,"fraction":0.95,"margin"`, 1)
	rep := Read(context.Background(), checkout(t, env), "main", forgeOf(growth(-35, 18)), dec6.AddDate(0, 0, 18))
	if rep.Rule.HorizonDays != 7 || rep.Rule.WindowDays != 28 || rep.Rule.Fraction != 0.95 || rep.Rule.Source != "envelope" || rep.QueueCeilingMinutes != 120 {
		t.Fatalf("rule %+v, queue ceiling %d; want horizon 7, window 28, fraction 0.95 from the envelope, ceiling 120", rep.Rule, rep.QueueCeilingMinutes)
	}
	plain := Read(context.Background(), checkout(t, ""), "main", forgeOf(growth(-35, 18)), dec6.AddDate(0, 0, 18))
	if plain.Rule.HorizonDays != 14 || plain.Rule.Source != "defaults" || plain.QueueCeilingMinutes != 0 {
		t.Fatalf("rule %+v, queue ceiling %d; want the defaults and no ceiling", plain.Rule, plain.QueueCeilingMinutes)
	}
}

// TestTheUnreadLineNamesNoHome: a reason that carries the home folder's path
// is redacted before it is printed, kept or put in --json.
func TestTheUnreadLineNamesNoHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	rep := Read(context.Background(), checkout(t, ""), "main", &fakeForge{runsErr: errors.New("cannot read " + filepath.Join(home, ".config", "gh", "hosts.yml"))}, dec6)
	if strings.Contains(rep.Unread, home) || !strings.Contains(rep.Unread, "hosts.yml") {
		t.Fatalf("Unread %q; want the home folder redacted", rep.Unread)
	}
}

// TestTheCacheIsPrivateToItsOwner: the kept reading is written 0600.
func TestTheCacheIsPrivateToItsOwner(t *testing.T) {
	root := t.TempDir()
	if err := WriteCache(root, Report{}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(CacheRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("the kept reading's mode is %v; want 0600", info.Mode().Perm())
	}
}

// TestAPlantedCacheIsRefused: a kept reading whose job carries an escape
// byte, whose limit is not one of its two names, or whose job runs past its
// bound is refused, never handed to the board.
func TestAPlantedCacheIsRefused(t *testing.T) {
	for name, fig := range map[string]string{
		"escape byte":   `{"job":"loop\u001b[31m","limit":"watchdog","warning":true}`,
		"unknown limit": `{"job":"loop","limit":"anything","warning":true}`,
		"long job":      `{"job":"` + strings.Repeat("j", 300) + `","limit":"job cap","warning":true}`,
	} {
		root := t.TempDir()
		p := filepath.Join(root, filepath.FromSlash(CacheRelPath))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(`{"read_at":"2026-12-08T00:00:00Z","envelope":false,"rule":{"window_days":28,"horizon_days":14,"fraction":0.9,"source":"defaults"},"figures":[`+fig+`]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if rep, err := ReadCache(root); err == nil {
			t.Errorf("%s: ReadCache = %+v, nil; want a refusal", name, rep)
		}
	}
}

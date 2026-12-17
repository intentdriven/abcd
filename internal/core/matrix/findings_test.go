package matrix

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/gittest"
)

// What a run found, builder by builder (spc-2612160118357936 step 15).

// findingsLab is a run of goodDeclaration, each edit made to its inputs, with
// the trials given.
func findingsLab(t *testing.T, trials func(rec RunRecord) []TrialRecord, edits ...func(*runInputs)) (*gittest.Repo, lab.Minted, RunRecord) {
	t.Helper()
	r, _, m, rec, _ := checkLab(t, edits...)
	for _, tr := range trials(rec) {
		if err := writeTrial(r.Root(), m.ID, tr); err != nil {
			t.Fatalf("writeTrial(%s): %v", tr.Key, err)
		}
	}
	return r, m, rec
}

func took(tr TrialRecord, minutes int64) TrialRecord {
	tr.ModelTimeMS, tr.GateWaitMS = minutes*60_000, 0
	tr.FinishedAt = tr.StartedAt.Add(time.Duration(minutes) * time.Minute)
	return tr
}

// TestTheFindingsCountEachBuildersTries: an odd and an even number of tries,
// one not run, one set aside and one unread, the median of those that count.
func TestTheFindingsCountEachBuildersTries(t *testing.T) {
	r, m, rec := findingsLab(t, func(rec RunRecord) []TrialRecord {
		return []TrialRecord{
			took(codeTrial(t, rec, "host-big", 1, StatusPassed), 9), took(codeTrial(t, rec, "host-big", 2, StatusPassed), 2),
			took(codeTrial(t, rec, "host-big", 3, StatusFailed), 4),
			took(codeTrial(t, rec, "or-cheap", 1, StatusPassed), 1), took(codeTrial(t, rec, "or-cheap", 2, StatusFailed), 10),
			took(codeTrial(t, rec, "or-cheap", 3, StatusPassed), 5), took(codeTrial(t, rec, "or-cheap", 4, StatusPassed), 6),
			codeTrial(t, rec, "or-cheap", 5, StatusNotStarted), codeTrial(t, rec, "or-cheap", 6, StatusUnexamined)}
	})
	copies := []ReviewedCopy{
		{Label: "copy-00000001", Key: TrialKey{"feature-a", "or-cheap", 1}, Truth: TruthPassing},
		{Label: "copy-00000002", Key: TrialKey{"feature-a", "or-cheap", 2}, Truth: TruthFailing},
		{Label: "copy-00000003", Key: TrialKey{"feature-a", "or-cheap", 3}, Truth: TruthPassing},
		{Label: "copy-00000004", Key: TrialKey{"feature-a", "or-cheap", 1}, Truth: TruthSeeded}}
	if err := recordReviews(r.Root(), m.ID, rec.RunID, "feature-a", copies, []ReviewVerdict{
		{Reviewer: "local-rev", Label: "copy-00000001"}, {Reviewer: "local-rev", Label: "copy-00000002", Defective: true},
		{Reviewer: "local-rev", Label: "copy-00000003"}, {Reviewer: "local-rev", Label: "copy-00000004", Defective: true}}); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{Copies: []LaunchedCopy{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Builders) != 2 || f.Builders[0].Cell != "host-big" || f.Builders[1].Cell != "or-cheap" {
		t.Fatalf("the builders are %+v; want both, as declared", f.Builders)
	}
	if f.AllRan || f.Ranked || f.CapReached || f.Read != 3 {
		t.Errorf("all ran %v, ranked %v, cap reached %v, read %d; want one not run, none ranked, no cap, three read", f.AllRan, f.Ranked, f.CapReached, f.Read)
	}
	big, cheap := f.Builders[0], f.Builders[1]
	if big.Passed != 2 || big.Tried != 3 || big.MedianMinutes == nil || *big.MedianMinutes != 4 || len(big.Unread) != 3 || big.Peaks != nil {
		t.Errorf("host-big = %+v; want 2/3, median 4, nothing read and no peaks", big)
	}
	if cheap.Passed != 3 || cheap.Tried != 4 || cheap.MedianMinutes == nil || *cheap.MedianMinutes != 5.5 {
		t.Errorf("or-cheap = %+v; want 3/4 and a median of 5.5", cheap)
	}
	if cheap.Read != 3 || cheap.NoDefect != 2 || len(cheap.Unread) != 1 || cheap.Unread[0].Key.Repeat != 4 || cheap.Unread[0].Reason == "" {
		t.Errorf("or-cheap's reviews = %+v; want three read, two with no defect found, the fourth unread", cheap)
	}
	if len(cheap.NotRun) != 1 || cheap.NotRun[0].Key.Repeat != 5 || len(cheap.SetAside) != 1 || cheap.SetAside[0].Key.Repeat != 6 || cheap.SetAside[0].Reason == "" {
		t.Errorf("or-cheap sets %+v apart and did not run %+v; want the sixth and the fifth, with reasons", cheap.SetAside, cheap.NotRun)
	}
}

// TestABuilderWithNoTryRunHasNoMedian: it has 0/0, and each try keeps the
// launch's own reason, an escape sequence in it left for the caller to mask.
func TestABuilderWithNoTryRunHasNoMedian(t *testing.T) {
	const reason = "the route\x1b[2J was down"
	r, _, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	var left []LaunchedCopy
	for _, task := range []string{"feature-a", "feature-b"} {
		left = append(left, LaunchedCopy{Key: TrialKey{Task: task, Cell: "local-a", Repeat: 1}, State: HandOffAwaitingRunner, Reason: reason})
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{Run: rec.RunID, Copies: left, CapReached: true})
	if err != nil {
		t.Fatal(err)
	}
	if f.AllRan || !f.CapReached {
		t.Errorf("all ran %v, cap reached %v; want no try run and the cap reached", f.AllRan, f.CapReached)
	}
	for i, b := range f.Builders {
		if b.Passed != 0 || b.Tried != 0 || b.MedianMinutes != nil || len(b.NotRun) != 2 {
			t.Errorf("%s = %+v; want 0/0, no median and both tries not run", b.Cell, b)
		}
		for _, n := range b.NotRun {
			if i == 0 && n.Reason != reason || n.Reason == "" {
				t.Errorf("%s did not run for %q; want the launch's reason as it stands", n.Key, n.Reason)
			}
		}
	}
}

// TestANoteSaysWhetherTheRunsCapIsWhy: the run's own cap, in each reason it
// gives, and neither a provider's cap nor a spend that could not be reckoned.
func TestANoteSaysWhetherTheRunsCapIsWhy(t *testing.T) {
	for reason, want := range map[string]bool{
		capReached: true, capHanded: true, capHeld: true, "not asked: " + capTooLittle + "0.00 usd, with 1.00 spent": true,
		"its route refused it at a spending cap": false, "the spend of x is neither recorded nor declared, so the spending cap's remainder cannot be reckoned": false, "": false,
	} {
		if got := because(TrialKey{}, reason); got.Capped != want || got.Reason != reason {
			t.Errorf("%q is the run's cap: %v, want %v", reason, got.Capped, want)
		}
	}
}

// TestTheFindingsSayWhetherThereAreEnoughTriesToRank: as the report ranks.
func TestTheFindingsSayWhetherThereAreEnoughTriesToRank(t *testing.T) {
	for _, tries := range []int{1, 3, 5} {
		for _, ranks := range []bool{false, true} {
			r, m, rec := findingsLab(t, func(rec RunRecord) []TrialRecord {
				var out []TrialRecord
				for i := 1; i <= tries; i++ {
					out = append(out, codeTrial(t, rec, "host-big", i, StatusPassed), codeTrial(t, rec, "or-cheap", i, StatusFailed))
				}
				return out
			}, func(in *runInputs) {
				if ranks {
					in.Declaration = []byte(strings.Replace(string(in.Declaration), `"max": 20}`, `"max": 20, "min_difference": 0.95}`, 1))
				}
			})
			rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
			if err != nil {
				t.Fatal(err)
			}
			f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{})
			if err != nil {
				t.Fatal(err)
			}
			want := rep.Code[0].Comparisons[0].Ranked
			if f.Ranked != want || !ranks && want || ranks && tries == 5 && !want {
				t.Errorf("%d tries, a difference declared %v: the findings rank %v and the report %v", tries, ranks, f.Ranked, want)
			}
		}
	}
}

// TestTheFindingsNameTheTriesThatEditedATest: with the files, the try still
// counted.
func TestTheFindingsNameTheTriesThatEditedATest(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, (&reviewerCell{}).dispatch, func(_ context.Context, key TrialKey, clone string) {
		write(t, clone, "made.md", "made\n")
		if key.Cell == "local-b" && key.Task == "feature-a" {
			write(t, clone, "widget/widget_test.go", "package widget // emptied\n")
		}
	})
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil {
		t.Fatal(err)
	}
	a, b := f.Builders[0], f.Builders[1]
	if len(a.Edited) != 0 || len(b.Edited) != 1 || b.Edited[0].Key.Task != "feature-a" || strings.Join(b.Edited[0].Files, " ") != "widget/widget_test.go" || !b.Edited[0].EditedTest || b.Tried != 2 {
		t.Errorf("the tries that edited a test are %+v and %+v; want local-b's of feature-a, still counted", a.Edited, b.Edited)
	}
	if !f.AllRan || f.CapReached || a.Peaks != nil {
		t.Errorf("all ran %v, cap reached %v, peaks %v; want every try run, no cap and no peaks", f.AllRan, f.CapReached, a.Peaks)
	}
}

// TestTheFindingsHoldThePeaksOfARunWithReadings: each builder's own, free
// memory at its lowest, and none for a builder no reading was taken beside; a
// reading that does not read is named.
func TestTheFindingsHoldThePeaksOfARunWithReadings(t *testing.T) {
	r, m, rec := findingsLab(t, func(rec RunRecord) []TrialRecord {
		return []TrialRecord{codeTrial(t, rec, "or-cheap", 1, StatusPassed), codeTrial(t, rec, "host-big", 1, StatusPassed)}
	})
	l := &copyLauncher{repoRoot: r.Root(), labID: m.ID}
	for i, free := range []float64{40, 20, 30} {
		if err := l.keepReading(rec.RunID, machineload.Reading{At: t0.Add(time.Duration(i) * time.Second),
			Tries:   []machineload.Try{{Task: "feature-a", Cell: "or-cheap", Repeat: 1, StartedAt: t0}},
			Metrics: map[Metric]machineload.Entry{MetricFreeMemory: {Value: &free}}}); err != nil {
			t.Fatal(err)
		}
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if err := proc.WriteState(loadDir(rec.RunID)+"/20261216T000000.000000Z.json", []byte("{")); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Builders[1].Peaks[MetricFreeMemory].Value; got != 20 || len(f.Builders[1].Peaks) != 1 {
		t.Errorf("or-cheap's peaks = %+v; want a lowest free memory of 20", f.Builders[1].Peaks)
	}
	if f.Builders[0].Peaks != nil {
		t.Errorf("host-big's peaks = %+v; want none, no reading taken while it ran", f.Builders[0].Peaks)
	}
	if !strings.Contains(f.LoadLost, "20261216T000000") {
		t.Errorf("the reading that does not read is not named: %q", f.LoadLost)
	}
}

// TestTheFindingsSayWhenTheReviewerReadItsOwnTries: a reviewer that is also a
// builder's model, as SameModel reads two names, and read that builder's tries,
// is said to have read its own; another model's, or one that read none of
// them, is not.
func TestTheFindingsSayWhenTheReviewerReadItsOwnTries(t *testing.T) {
	opus := BuilderFindings{Model: "anthropic/claude-opus-5-5", Read: 2}
	for name, c := range map[string]struct {
		builders []BuilderFindings
		reviewer string
		want     bool
	}{
		"one model by two routes": {[]BuilderFindings{{Model: "openrouter/vendor/model", Read: 1}, opus}, "claude-opus-5-5", true},
		"another model":           {[]BuilderFindings{{Model: "claude-sonnet-5-5", Read: 1}}, "claude-opus-5-5", false},
		"a builder it read none":  {[]BuilderFindings{{Model: "claude-sonnet-5-5", Read: 1}, {Model: "claude-opus-5-5"}}, "claude-opus-5-5", false},
		"unknown names":           {[]BuilderFindings{{Model: "openrouter/vendor/model", Read: 1}}, "local/qwen", false},
		"no reviewer":             {[]BuilderFindings{opus}, "", false},
	} {
		if got := readItsOwn(c.builders, c.reviewer); got != c.want {
			t.Errorf("%s: readItsOwn = %v; want %v", name, got, c.want)
		}
	}
	r, m, rec := findingsLab(t, func(rec RunRecord) []TrialRecord {
		return []TrialRecord{took(codeTrial(t, rec, "or-cheap", 1, StatusPassed), 1)}
	})
	if err := recordReviews(r.Root(), m.ID, rec.RunID, "feature-a",
		[]ReviewedCopy{{Label: "copy-00000001", Key: TrialKey{"feature-a", "or-cheap", 1}, Truth: TruthPassing}},
		[]ReviewVerdict{{Reviewer: "local-rev", Label: "copy-00000001"}}); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{})
	if err != nil {
		t.Fatal(err)
	}
	if f.Reviewer != "local/qwen" || f.Read != 1 || f.SelfReviewed {
		t.Errorf("the findings say reviewer %q, read %d, self-reviewed %v; want local/qwen, one, no", f.Reviewer, f.Read, f.SelfReviewed)
	}
}

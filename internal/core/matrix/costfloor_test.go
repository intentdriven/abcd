package matrix

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The tests in this file are iss-2612230850581213: a copy that failed or was
// ended carries what its harness reported of its spending, and a cost that is
// not whole is shown as a lower bound.

// spentStep is one finished step of opencode's run mode that reports its cost.
const spentStep = `{"type":"step_finish","sessionID":"ses_1","part":{"type":"step-finish","reason":"stop","cost":0.25,"tokens":{"input":900,"output":50}}}`

// stepBegun is the event that opens a step of opencode's run mode.
const stepBegun = `{"type":"step_start","sessionID":"ses_1","part":{"type":"step-start"}}`

func asJSONText(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestAFailedOrKilledCopyCarriesTheCostItReported: a copy that ends on its own
// with no valid receipt, one whose harness exits non-zero and one ended at its
// time limit each keep the cost and tokens their harness reported; one ended at
// its limit, one that ends inside a step, one whose output does not read and one
// whose output passes its bound say their cost is a floor.
func TestAFailedOrKilledCopyCarriesTheCostItReported(t *testing.T) {
	for _, tc := range []struct {
		name   string
		script func(logs string) string
		limit  time.Duration
		floor  bool
	}{
		{"no receipt", func(logs string) string { return fakeOpenCode(logs, "", spentStep, 0) }, 0, false},
		{"exits non-zero", func(logs string) string { return fakeOpenCode(logs, string(madeReceipt), spentStep, 1) }, 0, false},
		{"ended at its limit", func(string) string { return "#!/bin/sh\necho '" + spentStep + "'\nexec /bin/sleep 300\n" }, 3 * time.Second, true},
		{"ends inside a step", func(logs string) string { return fakeOpenCode(logs, "", spentStep+"\n"+stepBegun, 1) }, 0, true},
		{"output that does not read", func(logs string) string { return fakeOpenCode(logs, "", spentStep+"\nnot an event", 0) }, 0, true},
		{"output past its bound", func(string) string {
			return "#!/bin/sh\necho '" + spentStep + "'\n/usr/bin/head -c 34000000 /dev/zero | /usr/bin/tr '\\0' ' '\n"
		}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, home, m, rec, _ := checkLab(t)
			key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
			awaitRunner(t, r, home, m, rec, key, KindCode)
			l := testLauncher(r, home, m, launchCell(t, home, tc.script(t.TempDir())))
			l.limit = tc.limit
			if _, err := launchOne(t, l, rec, key); err != nil {
				t.Fatal(err)
			}
			got, ok := trialOf(t, r, m, rec, key)
			if !ok || got.Status != StatusFailed {
				t.Fatalf("the copy = %+v; want it failed", got)
			}
			if got.Cost == nil || got.Cost.Amount != 0.25 || got.Usage.PromptTokens != 900 || got.Usage.CompletionTokens != 50 {
				t.Fatalf("the failed copy keeps the cost %+v and the tokens %+v; want the 0.25 and the 900 and 50 its harness reported",
					got.Cost, got.Usage)
			}
			if floor := strings.Contains(asJSONText(t, got), `"cost_floor":true`); floor != tc.floor {
				t.Fatalf("the trial says its cost is a floor: %v, want %v", floor, tc.floor)
			}
		})
	}
}

// TestAReportShowsACostThatIsNotWholeAsALowerBound: a metered cell with a copy
// that reported no cost, or one launched with no trial, has its cost marked a
// lower bound and says so among the limitations; a cell whose copies all
// reported theirs, and a host cell, are not marked.
func TestAReportShowsACostThatIsNotWholeAsALowerBound(t *testing.T) {
	marked := func(t *testing.T, c CodeCell, rep Report) (flag, said bool) {
		t.Helper()
		said = strings.Contains(strings.Join(rep.Limitations, "\n"), "the cost of feature-a on "+c.Cell+" is a lower bound")
		return strings.Contains(asJSONText(t, c.Costs), `"lower_bound":true`), said
	}
	for _, tc := range []struct {
		name string
		add  func(t *testing.T, root, home, labID string, rec RunRecord)
		want bool
	}{
		{"every cost reported", func(*testing.T, string, string, string, RunRecord) {}, false},
		{"a failed copy with no cost", func(t *testing.T, root, _, labID string, rec RunRecord) {
			tr := codeTrial(t, rec, "or-cheap", 6, StatusFailed)
			tr.Cost = nil
			addTrial(t, root, labID, tr)
		}, true},
		{"a copy that did not run, its model begun, with no cost", func(t *testing.T, root, _, labID string, rec RunRecord) {
			tr := codeTrial(t, rec, "or-cheap", 6, StatusNotStarted)
			tr.ModelTimeMS = 1
			addTrial(t, root, labID, tr)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, home, m, rec := reportLab(t)
			tc.add(t, r.Root(), home, m.ID, rec)
			rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
			if err != nil {
				t.Fatal(err)
			}
			cheap := codeCell(t, rep, "or-cheap")
			if flag, said := marked(t, cheap, rep); flag != tc.want || said != tc.want {
				t.Fatalf("or-cheap's cost %s is marked a lower bound %v and said %v; want %v", asJSONText(t, cheap.Costs), flag, said, tc.want)
			}
			if len(cheap.Costs) != 1 || cheap.Costs[0].Unit != oracle.CostUSD || cheap.Costs[0].Total != 2 {
				t.Fatalf("or-cheap's cost = %+v; want the 2.00 usd its copies reported", cheap.Costs)
			}
			if flag, said := marked(t, codeCell(t, rep, "host-big"), rep); flag || said {
				t.Fatal("a host cell, which spends nothing metered, is marked a lower bound")
			}
		})
	}
	t.Run("a copy launched with no trial", func(t *testing.T) {
		r, home, m, rec := reportLab(t)
		key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 6}
		awaitRunner(t, r, home, m, rec, key, KindCode)
		writeBegun(t, r, m, rec, key, nil)
		if err := os.MkdirAll(filepath.Dir(launchLockAt(home, rec)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := fsutil.WithFileLock(launchLockAt(home, rec), time.Second, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
		if err != nil {
			t.Fatal(err)
		}
		cheap := codeCell(t, rep, "or-cheap")
		if flag, said := marked(t, cheap, rep); cheap.Launched != 1 || !flag || !said {
			t.Fatalf("or-cheap has %d launched with no trial and its cost %s is marked %v, said %v; want it marked",
				cheap.Launched, asJSONText(t, cheap.Costs), flag, said)
		}
		// Its launch was stopped, so it passes nothing and the cost per pass
		// stands, a lower bound like the total.
		if len(cheap.Costs) != 1 || cheap.Costs[0].PerPass == nil {
			t.Fatalf("or-cheap's cost %s gives no cost per pass, though its stopped copy cannot pass", asJSONText(t, cheap.Costs))
		}
	})
	t.Run("a copy awaiting its score", func(t *testing.T) {
		r, _, m, rec := reportLab(t)
		handOffIn(t, r, m, rec, TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 6}, KindCode, HandOffLaunched,
			"awaits its hidden tests' result")
		rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
		if err != nil {
			t.Fatal(err)
		}
		cheap := codeCell(t, rep, "or-cheap")
		if flag, said := marked(t, cheap, rep); !flag || !said {
			t.Fatalf("or-cheap's cost %s is marked a lower bound %v and said %v; want it marked", asJSONText(t, cheap.Costs), flag, said)
		}
		// The copy may still pass, which would lower the cost per pass.
		if len(cheap.Costs) != 1 || cheap.Costs[0].PerPass != nil {
			t.Fatalf("or-cheap's cost %s gives a cost per pass while a copy may still pass", asJSONText(t, cheap.Costs))
		}
	})
}

// TestACopyThatEndsInsideAStepCountsAtItsDeclaredCostAtLeast: a capped copy
// whose harness exits inside a step spent more than it said, so the cap counts
// it at its declared cost, as it counts one that was killed.
func TestACopyThatEndsInsideAStepCountsAtItsDeclaredCostAtLeast(t *testing.T) {
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"settings": {"temperature": 0.6}`,
			`"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 2, "unit": "usd"}`, 1))
	})
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	l := testLauncher(r, home, m, launchCell(t, home, fakeOpenCode(t.TempDir(), "", spentStep+"\n"+stepBegun, 1)))
	if _, err := l.launch(context.Background(), rec.RunID, &key, nil); err != nil {
		t.Fatal(err)
	}
	kept, err := l.spendings(rec.RunID)
	if err != nil || len(kept) != 1 || kept[0].Spent == nil || !sameSum(*kept[0].Spent, 2) {
		t.Fatalf("the run's spending records read %+v, %v; want the copy counted at its declared 2", kept, err)
	}
}

// TestACopyThatMetAnOutageCountsAtWhatItSaid: a try lost to a provider that is
// down, a step opened and then the provider's error, cost nothing that went
// unsaid, so the copy made on the next try counts at what it reported.
func TestACopyThatMetAnOutageCountsAtWhatItSaid(t *testing.T) {
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"settings": {"temperature": 0.6}`,
			`"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 2, "unit": "usd"}`, 1))
	})
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	ran := filepath.Join(t.TempDir(), "ran")
	made := strings.TrimPrefix(fakeOpenCode(t.TempDir(), string(madeReceipt), stepBegun+"\n"+spentStep, 0), "#!/bin/sh\n")
	down := "if [ ! -e '" + ran + "' ]; then : > '" + ran + "'; printf '%s\\n' '" + openCodeDown + "'; exit 1; fi\n"
	l := testLauncher(r, home, m, launchCell(t, home, "#!/bin/sh\n"+down+made))
	if _, err := l.launch(context.Background(), rec.RunID, &key, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ran); err != nil {
		t.Fatalf("no try met the outage: %v", err)
	}
	kept, err := l.spendings(rec.RunID)
	if err != nil || len(kept) != 1 || kept[0].Spent == nil || !sameSum(*kept[0].Spent, 0.25) {
		t.Fatalf("the run's spending records read %+v, %v; want the copy counted at the 0.25 it reported", kept, err)
	}
}

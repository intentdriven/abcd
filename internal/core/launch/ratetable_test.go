package launch

import (
	"strings"
	"testing"
	"time"
)

func runRateTableGate(t *testing.T, pre *RateTablePreflight) (GateSummary, []string) {
	t.Helper()
	repo := t.TempDir()
	writeFile(t, repo, ArtefactRelPath, `{"kind": "plugin"}`)
	writeFile(t, repo, ".abcd/config/launch-payload.json", `{"includes": ["commands"]}`)
	writeFile(t, repo, "commands/x.md", "# doc\n")
	report, err := DryRun(DryRunRequest{RepoRoot: repo, Version: "v0.1.0", RateTable: pre})
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	var refusals []string
	for _, r := range report.WouldRefuseOn {
		if strings.HasPrefix(r, "rate-table: ") {
			refusals = append(refusals, r)
		}
	}
	for _, g := range report.Gates {
		if g.Name == "rate-table" {
			return g, refusals
		}
	}
	t.Fatalf("no rate-table gate in %+v", report.Gates)
	return GateSummary{}, nil
}

var cutDay = time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)

// readDaysBefore is an entry of each kind read n days before the cut.
func readDaysBefore(preview bool, n int) RateTableEntry {
	e := RateTableEntry{Model: "gemini-9-fixed", Days: 90, Read: cutDay.AddDate(0, 0, -n)}
	if preview {
		e.Model, e.Preview, e.Days = "gemini-9-pro-preview", true, 30
	}
	return e
}

// A tree with no table, a managed repository's among them, says so and is
// refused nothing.
func TestTheRateTableRowIsNotArmedWithoutATable(t *testing.T) {
	gate, refusals := runRateTableGate(t, nil)
	if gate.Status != "not_armed" || len(refusals) != 0 {
		t.Fatalf("status = %q, refusals = %q; want not_armed and none", gate.Status, refusals)
	}
}

func TestThePreviewNamesEveryEntryNearItsLastDayAsARefusal(t *testing.T) {
	for _, tc := range []struct {
		name    string
		entry   RateTableEntry
		refused bool
	}{
		{"a preview read 16 days before", readDaysBefore(true, 16), false},
		{"a preview read 17 days before", readDaysBefore(true, 17), true},
		{"a fixed version read 76 days before", readDaysBefore(false, 76), false},
		{"a fixed version read 77 days before", readDaysBefore(false, 77), true},
		{"one read on the day", readDaysBefore(true, 0), false},
		{"one read after the day", readDaysBefore(false, -1), true},
	} {
		fresh := readDaysBefore(!tc.entry.Preview, 0)
		gate, refusals := runRateTableGate(t, &RateTablePreflight{Day: cutDay, Entries: []RateTableEntry{fresh, tc.entry}})
		if gate.Status != "ran" || !strings.Contains(gate.Detail, "2 entries") {
			t.Errorf("%s: row = %+v", tc.name, gate)
		}
		if !tc.refused {
			if len(refusals) != 0 {
				t.Errorf("%s: refused: %q", tc.name, refusals)
			}
			continue
		}
		if len(refusals) != 1 || !strings.Contains(refusals[0], tc.entry.Model) || !strings.Contains(refusals[0], tc.entry.Read.Format(time.DateOnly)) {
			t.Errorf("%s: refusals = %q, want one naming the entry and its day", tc.name, refusals)
			continue
		}
		if !strings.Contains(tc.name, "after") && (!strings.Contains(refusals[0], "commands/launch.md") || !strings.Contains(refusals[0], "every page")) {
			t.Errorf("%s: the refusal does not name the step that refreshes it: %q", tc.name, refusals[0])
		}
	}
}

func TestARateTableThatCannotBeReadOrIsEmptyRefusesTheCut(t *testing.T) {
	gate, refusals := runRateTableGate(t, &RateTablePreflight{Unreadable: "made-up fault"})
	if gate.Status != "ran" || !strings.Contains(gate.Detail, "made-up fault") || len(refusals) != 1 || !strings.Contains(refusals[0], "made-up fault") {
		t.Errorf("unreadable: row = %+v, refusals = %q", gate, refusals)
	}
	if _, refusals := runRateTableGate(t, &RateTablePreflight{Day: cutDay}); len(refusals) != 1 {
		t.Errorf("empty: refusals = %q, want one", refusals)
	}
}

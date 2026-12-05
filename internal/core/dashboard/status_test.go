package dashboard

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/figures"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/rules"
)

var updateGoldens = flag.Bool("update", false, "rewrite the status tiles' golden files")

// goldenInputs is a status row's sources with every field a gap step adds.
func goldenInputs() statusInputs {
	at := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	return statusInputs{
		now:      at,
		checkout: checkoutState{read: true, repo: "project", branch: "main", changes: 3},
		session: &rules.FillRecord{UsedPercentage: ptr(84), At: at.Format(time.RFC3339), Model: "Opus 4.8", Effort: "high",
			FiveHour:   &rules.UsageWindow{UsedPercentage: ptr(41), ResetsAt: at.Add(3 * time.Hour).Format(time.RFC3339)},
			SevenDay:   &rules.UsageWindow{UsedPercentage: ptr(92), ResetsAt: at.Add(72 * time.Hour).Format(time.RFC3339)},
			RootCommit: "0123456789abcdef0123456789abcdef01234567"},
		spend: spendState{read: true, launches: 4, keySpend: 2.5, keySpendKnown: true, keys: 1, estimate: 7.25, estimateKnown: true},
		preview: &launch.PreviewSummary{At: at.Add(-time.Hour), Version: "0.19.0", Verdict: launch.VerdictClear, Warnings: 2,
			Cut: &launch.ReleaseCut{NextTag: "v0.19.0", BaseTag: "v0.18.1", Findings: []launch.CutFinding{
				{ID: "iss-2612010000000001", Severity: "critical", Status: launch.CutFindingUnfixed},
				{ID: "iss-2612010000000002", Severity: "major", Status: launch.CutFindingWaived},
			}}},
	}
}

// TestStatusTilesReadTheirSources: each tile drawn from its source matches
// its golden file, one per tile; a record without a gap step's field reads
// as not recorded yet, never as zero; Spend keeps the keys' spend and the
// estimate apart and never adds them; and each tile names its registry
// entries with the entry's own words.
func TestStatusTilesReadTheirSources(t *testing.T) {
	tiles := statusTiles(goldenInputs())
	want := []string{"checkout", "model", "context", "usage", "spend", "release"}
	if len(tiles) != len(want) {
		t.Fatalf("%d tiles, want %d", len(tiles), len(want))
	}
	for i, tl := range tiles {
		if tl.Key != want[i] {
			t.Errorf("tile %d is %q, want %q", i, tl.Key, want[i])
		}
		got, err := json.MarshalIndent(tl, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, '\n')
		path := filepath.Join("testdata", "status", tl.Key+".golden.json")
		if *updateGoldens {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		golden, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run with -update to write it)", tl.Key, err)
		}
		if !bytes.Equal(got, golden) {
			t.Errorf("the %s tile differs from %s:\n%s", tl.Key, path, got)
		}
		for _, f := range tl.Figures {
			entry, ok := figures.Lookup(f.ID)
			if !ok || f.Name != entry.Name || f.Definition != entry.Definition || f.Basis != entry.Basis ||
				f.Source != entry.Source || f.Reader != entry.Reader || f.Kind != string(entry.Kind) {
				t.Errorf("the %s tile's figure %q does not carry its registry entry's words", tl.Key, f.ID)
			}
		}
	}

	t.Run("a record without a gap step's fields", func(t *testing.T) {
		in := goldenInputs()
		in.session = &rules.FillRecord{UsedPercentage: ptr(12), At: "2026-12-05T08:00:00Z"}
		in.preview = &launch.PreviewSummary{At: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), Version: "0.18.1", Verdict: launch.VerdictClear}
		b := Board{Status: StatusSection{Tiles: statusTiles(in)}}
		for _, key := range []string{"model", "usage"} {
			tl := tile(t, b, key)
			if tl.State != StateNotRecorded || tl.Words.TF.Value != figures.NotRecorded {
				t.Errorf("%s with no gap field: state %q, value %q; want not recorded yet", key, tl.State, tl.Words.TF.Value)
			}
			for _, f := range tl.Figures {
				if f.Recorded || f.Value != "" {
					t.Errorf("%s's figure %s reads %q as recorded", key, f.ID, f.Value)
				}
			}
		}
		if got := tile(t, b, "context").Words.TF.Value; got != "12 %" {
			t.Errorf("context with the share alone reads %q, want 12 %%", got)
		}
		rel := tile(t, b, "release")
		if f := figureOf(t, rel, figures.ReleaseNext); f.Value != "0.18.1" {
			t.Errorf("an older report's next release reads %q, want its version", f.Value)
		}
		if f := figureOf(t, rel, figures.ReleaseBlockingFor); f.Recorded || f.Value == "0" {
			t.Errorf("an older report with no cut reads its findings as %q, recorded=%v; want not recorded yet, never zero", f.Value, f.Recorded)
		}
	})

	t.Run("nothing recorded at all", func(t *testing.T) {
		b := Board{Status: StatusSection{Tiles: statusTiles(statusInputs{})}}
		for _, tl := range b.Status.Tiles {
			if tl.State != StateNotRecorded {
				t.Errorf("%s with no source: state %q, want not recorded", tl.Key, tl.State)
			}
			for _, f := range tl.Figures {
				if f.Recorded || f.Value != "" {
					t.Errorf("%s's figure %s reads %q with no source", tl.Key, f.ID, f.Value)
				}
			}
		}
	})

	t.Run("spend and the estimate apart", func(t *testing.T) {
		in := goldenInputs()
		in.spend = spendState{read: true, launches: 2, estimate: 4, estimateKnown: true}
		tl := tile(t, Board{Status: StatusSection{Tiles: statusTiles(in)}}, "spend")
		if f := figureOf(t, tl, figures.LaunchesKeySpend); f.Recorded || f.Value != "" {
			t.Errorf("with no key launch, the keys' spend reads %q; want not recorded yet", f.Value)
		}
		if f := figureOf(t, tl, figures.LaunchesEstimate); f.Value != "$4.00" || f.Kind != string(figures.Derived) {
			t.Errorf("the estimate reads %+v", f)
		}
		if tl.Words.PT.Value != figures.NotRecorded || tl.Words.TF.Value != figures.NotRecorded {
			t.Errorf("the spend face reads %q / %q; the estimate must never be shown as spend", tl.Words.PT.Value, tl.Words.TF.Value)
		}
	})
}

// TestUsageCountsAWindowPastItsResetAsStartedAgain: a window whose reset
// time the snapshot's clock has passed has started again, so the share the
// last session recorded for it is neither shown nor counted toward amber;
// one whose reset time is still ahead is amber past the threshold and says
// when it starts again.
func TestUsageCountsAWindowPastItsResetAsStartedAgain(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	usage := func(resets time.Time) Tile {
		in := statusInputs{now: now, session: &rules.FillRecord{UsedPercentage: ptr(30), At: now.Add(-2 * time.Hour).Format(time.RFC3339),
			FiveHour: &rules.UsageWindow{UsedPercentage: ptr(95), ResetsAt: resets.Format(time.RFC3339)}}}
		return tile(t, Board{Status: StatusSection{Tiles: statusTiles(in)}}, "usage")
	}

	past := usage(now.Add(-time.Minute))
	if past.State == StateAmber {
		t.Errorf("a window whose reset passed a minute ago is amber: %+v", past.Words)
	}
	if f := figureOf(t, past, figures.AccountUsageFive); f.Recorded {
		t.Errorf("a window that started again still shows the share before it: %q", f.Value)
	}
	if !strings.Contains(past.Words.PT.Value+past.Words.PT.Line, "started again") {
		t.Errorf("the product thinker's words do not say the window started again: %+v", past.Words.PT)
	}

	ahead := now.Add(time.Hour)
	future := usage(ahead)
	if future.State != StateAmber {
		t.Errorf("a window at 95 %% that resets in an hour is %q, want amber", future.State)
	}
	if want := ahead.Format("2 Jan 15:04 UTC"); !strings.Contains(future.Words.PT.Line, want) || !strings.Contains(future.Words.TF.Line, want) {
		t.Errorf("the window's words do not show when it starts again (%s): %+v", want, future.Words)
	}
}

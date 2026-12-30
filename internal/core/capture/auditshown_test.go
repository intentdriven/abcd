package capture

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/intent"
)

// An audit ingest's ledger moves stand on dry runs abcd draws itself
// (iss-2611281623098395): the verdict that decides them is not known until it
// is ingested, so no preview a person could have run names them.

// onAuditMovesShown runs act once, when the moves' dry runs are drawn and
// before the first is made.
func onAuditMovesShown(t *testing.T, act func()) {
	t.Helper()
	was := afterAuditMovesShown
	t.Cleanup(func() { afterAuditMovesShown = was })
	done := false
	afterAuditMovesShown = func() {
		if !done {
			done = true
			act()
		}
	}
}

func TestAnAuditsLedgerMoveWhoseRecordChangedAfterItsDryRunMovesNothing(t *testing.T) {
	for _, tc := range []struct {
		name, verdict string
		setup         func(t *testing.T, root, rcp string)
	}{
		// A passing re-audit resolves the carrier.
		{name: "resolve", verdict: "MET", setup: func(*testing.T, string, string) {}},
		// A failed re-audit of an undecided one declines the carriers it replaces.
		{name: "wontfix", verdict: "NOT_MET", setup: func(*testing.T, string, string) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, rcp, _ := owedCarrierRepo(t)
			tc.setup(t, root, rcp)
			linking, err := filepath.Glob(filepath.Join(root, ".abcd/work/issues/open/iss-7-*.md"))
			if err != nil || len(linking) != 1 {
				t.Fatalf("fixture: want the linking record, got %v %v", linking, err)
			}
			raw := auditVerdict(t, root, rcp, tc.verdict)
			before := treeHashes(t, root)
			onAuditMovesShown(t, func() {
				if err := os.WriteFile(linking[0], []byte(before[linking[0]]+"\nChanged after the dry run.\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			})

			_, err = intent.IngestVerdictBytes(context.Background(), root, raw)
			var changed *receipt.ChangedSinceShown
			if !errors.As(err, &changed) || !strings.Contains(err.Error(), filepath.Base(linking[0])) {
				t.Fatalf("the ingest refuses, naming the file that changed since the dry run: %v", err)
			}
			// Only the change made after the dry run stands.
			before[linking[0]] += "\nChanged after the dry run.\n"
			assertSameTree(t, before, treeHashes(t, root))

			// The next ingest draws afresh and makes the moves.
			ingestAs(t, root, rcp, tc.verdict)
		})
	}
}

// TestAnIngestsOwnEarlierMoveIsNotAChange: two carriers that one record links
// to are both resolved, though the first move rewrites the file the second's
// dry run also read.
func TestAnIngestsOwnEarlierMoveIsNotAChange(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	orphanCarriers(t, root, rcp, "iss-9912312359590001", "iss-9912312359590002")
	var links []string
	for _, iss := range openIssues(t, root) {
		links = append(links, "["+iss.ID+"]("+filepath.Base(iss.Path)+")")
	}
	if _, err := Capture(CaptureRequest{
		RepoRoot: root, ForceID: "iss-7",
		Text:     "A note that names both checks\n\nSee " + strings.Join(links, " and ") + ".\n",
		Severity: SeverityNitpick, Category: "bug", Source: "agent-finding",
		FoundDuring: "a test", Remedy: "read it",
	}); err != nil {
		t.Fatal(err)
	}
	ingestAs(t, root, rcp, "MET")
	if open := openIssues(t, root); len(open) != 1 || open[0].ID != "iss-7" {
		t.Fatalf("both carriers are resolved: open %+v", open)
	}
}

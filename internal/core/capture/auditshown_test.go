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
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// An audit ingest's ledger moves stand on dry runs abcd draws itself
// (iss-2611281623098395).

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
	// A passing re-audit resolves the carrier; a failed re-audit of an
	// undecided one declines the carriers it replaces.
	for name, verdict := range map[string]string{"resolve": "MET", "wontfix": "NOT_MET"} {
		t.Run(name, func(t *testing.T) {
			root, rcp, _ := owedCarrierRepo(t)
			linking, err := filepath.Glob(filepath.Join(root, ".abcd/work/issues/open/iss-7-*.md"))
			if err != nil || len(linking) != 1 {
				t.Fatalf("fixture: want the linking record, got %v %v", linking, err)
			}
			raw := auditVerdict(t, root, rcp, verdict)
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
			ingestAs(t, root, rcp, verdict)
		})
	}
}

// TestAnAuditsDryRunThatCouldNotBeReadWholeMovesNothing: a folder the link
// walk cannot read leaves the dry run unable to say what the move would
// rewrite, so nothing moves.
func TestAnAuditsDryRunThatCouldNotBeReadWholeMovesNothing(t *testing.T) {
	root, rcp, _ := owedCarrierRepo(t)
	raw := auditVerdict(t, root, rcp, "MET")
	before := treeHashes(t, root)
	locked := filepath.Join(root, "docs", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	_, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	if err == nil || refusal.CodeOf(err) != refusal.DryRunRequired {
		t.Fatalf("the ingest is refused under the preview gate's code: %v", err)
	}
	if err := os.Chmod(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	assertSameTree(t, before, treeHashes(t, root))
}

// twoLinkedCarriers is two open carriers of rcp's owed check and iss-7, a
// record that links to both; it returns the carriers' ids.
func twoLinkedCarriers(t *testing.T, root, rcp string) []string {
	t.Helper()
	ids := []string{"iss-9912312359590001", "iss-9912312359590002"}
	orphanCarriers(t, root, rcp, ids...)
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
	return ids
}

// TestAnIngestsOwnEarlierMoveIsNotAChange: two carriers that one record links
// to are both resolved, though the first move rewrites the file the second's
// dry run also read.
func TestAnIngestsOwnEarlierMoveIsNotAChange(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	twoLinkedCarriers(t, root, rcp)
	ingestAs(t, root, rcp, "MET")
	if open := openIssues(t, root); len(open) != 1 || open[0].ID != "iss-7" {
		t.Fatalf("both carriers are resolved: open %+v", open)
	}
}

// TestAMoveAnotherRunMadeIsNotTheIngestsOwn: another run resolves the first
// carrier once the dry runs are drawn. What it wrote is not the ingest's, so
// the second carrier, whose dry run read the same linking record, is not
// moved.
func TestAMoveAnotherRunMadeIsNotTheIngestsOwn(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	ids := twoLinkedCarriers(t, root, rcp)
	raw := auditVerdict(t, root, rcp, "MET")
	onAuditMovesShown(t, func() {
		if _, err := Resolve(ResolveRequest{RepoRoot: root, ID: ids[0], Resolution: "another run settled it",
			Impact: "fix", Grounds: "pursued: settled elsewhere; shown wrong if the check is still owed"}); err != nil {
			t.Fatal(err)
		}
	})

	_, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	var changed *receipt.ChangedSinceShown
	if !errors.As(err, &changed) || !strings.Contains(err.Error(), "iss-7-") {
		t.Fatalf("the ingest refuses, naming the record the other run rewrote: %v", err)
	}
	open := map[string]bool{}
	for _, iss := range openIssues(t, root) {
		open[iss.ID] = true
	}
	if !open[ids[1]] || open[ids[0]] {
		t.Fatalf("the other run's move stands and the second carrier stays open: %v", open)
	}
}

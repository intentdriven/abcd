package capture

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/intent"
)

// auditrefused_test.go: an audit ingest that does not record its verdict has
// moved nothing. The ledger is asked only once the whole block has been
// composed and checked, and a write that fails after the ledger has moved puts
// it back.

// owedCarrierRepo is a shipped itd-10 whose undecided audit left one open
// carrier, and another open record linking to it, so a move repoints a link.
func owedCarrierRepo(t *testing.T) (root, rcp, carrier string) {
	t.Helper()
	root, rcp = auditOwedRepo(t)
	carrier = ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
	open := openIssues(t, root)
	if len(open) != 1 {
		t.Fatalf("fixture: want one open carrier, found %+v", open)
	}
	if _, err := Capture(CaptureRequest{
		RepoRoot: root, ForceID: "iss-7",
		Text:     "A note that names the owed check\n\nSee [the owed check](" + path.Base(filepath.ToSlash(open[0].Path)) + ").\n",
		Severity: SeverityNitpick, Category: "bug", Source: "agent-finding",
		FoundDuring: "a test", Remedy: "read it",
	}); err != nil {
		t.Fatal(err)
	}
	return root, rcp, carrier
}

// assertIngestMovedNothing ingests raw, which must be refused with words
// naming want, and compares the whole tree byte for byte.
func assertIngestMovedNothing(t *testing.T, root string, raw []byte, want string) {
	t.Helper()
	before := treeHashes(t, root)
	_, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want a refusal naming %q", err, want)
	}
	assertSameTree(t, before, treeHashes(t, root))
}

func assertSameTree(t *testing.T, before, after map[string]string) {
	t.Helper()
	if maps.Equal(before, after) {
		return
	}
	var changed []string
	for p, b := range before {
		if a, ok := after[p]; !ok {
			changed = append(changed, "gone "+p)
		} else if a != b {
			changed = append(changed, "changed "+p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			changed = append(changed, "new "+p)
		}
	}
	slices.Sort(changed)
	t.Fatalf("the refused ingest moved the tree:\n%s", strings.Join(changed, "\n"))
}

// passingVerdictSaying is a passing verdict whose rationale is text.
func passingVerdictSaying(t *testing.T, root, rcp, text string) []byte {
	t.Helper()
	return bytes.Replace(auditVerdict(t, root, rcp, "MET"), []byte("judged against the delivered code"), []byte(text), 1)
}

func TestAPassingVerdictRefusedForACitationMovesNothing(t *testing.T) {
	root, rcp, _ := owedCarrierRepo(t)
	writeTree(t, root, ".abcd/record-lint.json", `{
  "roots": [".abcd/development"],
  "rules": {
    "prose_citation_resolves": {
      "enabled": true,
      "severity": "blocker",
      "record_stores": {"itd": ".abcd/development/intents", "spc": ".abcd/development/specs", "iss": ".abcd/work/issues"}
    }
  }
}
`)
	const dangling = "spc-2609999999999999"
	assertIngestMovedNothing(t, root, passingVerdictSaying(t, root, rcp, "as "+dangling+" says"), dangling)
}

func TestAPassingVerdictRefusedForSizeMovesNothing(t *testing.T) {
	root, rcp, _ := owedCarrierRepo(t)
	body, err := os.ReadFile(filepath.Join(root, aoShipped))
	if err != nil {
		t.Fatal(err)
	}
	const limit = 256 * 1024 // the intent store's record cap
	head := "## Notes\n\n"
	pad := head + strings.Repeat("x", limit-8-len(body)-len(head)-2) + "\n\n"
	writeTree(t, root, aoShipped, strings.Replace(string(body), "## Audit Notes", pad+"## Audit Notes", 1))
	assertIngestMovedNothing(t, root, passingVerdictSaying(t, root, rcp, strings.Repeat("long ", 300)), "byte cap")
}

func TestAPassingVerdictRefusedForADegradedRedactorMovesNothing(t *testing.T) {
	root, rcp, _ := owedCarrierRepo(t)
	raw := auditVerdict(t, root, rcp, "MET")
	augmenttest.Install(t, &augmenttest.Func{F: func(string, string) ([]scanner.Finding, error) {
		return nil, errors.New("augmenter run failed")
	}})
	assertIngestMovedNothing(t, root, raw, "augmenter run failed")
}

// TestAFailedWriteAfterTheLedgerMovedPutsItBack: the intent's directory is made
// unwritable, so the ledger answers and the write then fails.
func TestAFailedWriteAfterTheLedgerMovedPutsItBack(t *testing.T) {
	for _, tc := range []struct {
		name, verdict string
		carried       bool
	}{
		{"a pass had resolved the carrier", "MET", true},
		{"a failure had filed a major and declined the minor", "NOT_MET", true},
		{"a failure had filed the first carrier", "NOT_MET", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if os.Geteuid() == 0 {
				t.Skip("root writes into an unwritable directory")
			}
			var root, rcp string
			if tc.carried {
				root, rcp, _ = owedCarrierRepo(t)
			} else {
				root, rcp = auditOwedRepo(t)
			}
			raw := auditVerdict(t, root, rcp, tc.verdict)
			dir := filepath.Dir(filepath.Join(root, aoShipped))
			before := treeHashes(t, root)
			if err := os.Chmod(dir, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			_, err := intent.IngestVerdictBytes(context.Background(), root, raw)
			if cerr := os.Chmod(dir, 0o700); cerr != nil {
				t.Fatal(cerr)
			}
			if err == nil {
				t.Fatal("the write must fail")
			}
			after := treeHashes(t, root)
			// A first filing creates the ledger's lock file.
			for p := range after {
				if _, ok := before[p]; !ok && strings.HasSuffix(p, ".lock") {
					delete(after, p)
				}
			}
			assertSameTree(t, before, after)

			res, err := intent.IngestVerdictBytes(context.Background(), root, raw)
			if err != nil || res.Status != "ingested" {
				t.Fatalf("the same verdict must ingest once the write can land: %+v (%v)", res, err)
			}
		})
	}
}

func TestAPassingAuditResolvesTheCarrierAndClearsTheFlagTogether(t *testing.T) {
	root, rcp, carrier := owedCarrierRepo(t)
	res, err := intent.IngestVerdictBytes(context.Background(), root, passingVerdictSaying(t, root, rcp, "as itd-10 asks"))
	if err != nil || res.FlagCleared != carrier {
		t.Fatalf("ingest = %+v (%v)", res, err)
	}
	resolved, err := List(ListRequest{RepoRoot: root, State: StateResolved})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(root, aoShipped))
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Issues) != 1 || resolved.Issues[0].ID != carrier ||
		strings.Contains(string(body), "Audit owed (receipt") || !strings.Contains(string(body), "Audit owed flag cleared ") {
		t.Fatalf("resolved %+v and flag cleared together, body:\n%s", resolved.Issues, body)
	}
}

// TestThePlanOfAPassingReAuditShowsTheMove: the practice run names each move
// from open/ to resolved/ the real run makes, and writes nothing.
func TestThePlanOfAPassingReAuditShowsTheMove(t *testing.T) {
	root, rcp, _ := owedCarrierRepo(t)
	raw := auditVerdict(t, root, rcp, "MET")
	before := treeHashes(t, root)
	plan, err := intent.PlanVerdictIngest(context.Background(), root, raw)
	if err != nil {
		t.Fatal(err)
	}
	assertSameTree(t, before, treeHashes(t, root))
	var moves []dryrun.Write
	for _, w := range plan.Plan.Writes {
		if w.Action == dryrun.Move {
			moves = append(moves, w)
		}
	}
	if len(moves) != 1 || !strings.Contains(moves[0].From, "/issues/open/") || !strings.Contains(moves[0].Path, "/issues/resolved/") {
		t.Fatalf("the plan must show the carrier's move: %+v", plan.Plan)
	}
	if _, err := intent.IngestVerdictBytes(context.Background(), root, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(moves[0].Path))); err != nil {
		t.Fatalf("the real run must make the planned move: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(moves[0].From))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the moved record must be gone from open/: %v", err)
	}
}

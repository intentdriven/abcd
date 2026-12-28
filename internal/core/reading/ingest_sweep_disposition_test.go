package reading

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// TestASweepLeavesNoAnswerPointingAtNothing (iss-2609012043443066): an ingest
// that dies after its ledger write leaves reading records the next sweep
// removes. An answer written to one of them in between would outlive it, so the
// disposition writer refuses, and after the sweep every disposition still names
// an item the ledger holds.
func TestASweepLeavesNoAnswerPointingAtNothing(t *testing.T) {
	f := newIngestFixture(t, "detection")
	withFault(t, faultAfterLedger)
	if _, err := f.ingest(f.payload(1)); err == nil {
		t.Fatal("the injected fault did not stop the ingest")
	}
	ingestFault = nil
	records := f.ledgerRecords(f.runID)
	if len(records) != 1 {
		t.Fatalf("the interrupted ingest left %v, want one record", records)
	}
	item := strings.TrimSuffix(records[0], ".md")

	if _, err := capture.Disposition(capture.DispositionRequest{
		RepoRoot: f.root, Item: item, State: issueschema.DispositionAccepted,
		Grounds: "the tension is one the record makes and the next reading will show again",
	}); err == nil {
		t.Error("an item of a run that never committed was answered")
	}

	const later = "rdg-2608310000000009"
	f.parkRun(later, "detection", AssemblerVersion())
	next := f.payload(1)
	next["run_id"] = later
	next["manifest_sha256"] = f.manifestHashOf(later)
	f.mustIngest(next)
	if got := f.ledgerRecords(f.runID); len(got) != 0 {
		t.Fatalf("the sweep left %v", got)
	}

	answered, err := os.ReadDir(filepath.Join(f.root, ".abcd", "work", "issues", issueschema.DispositionsDir))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, d := range answered {
		if d.Name() == item {
			t.Errorf("the disposition of %s is left pointing at a record the sweep removed", item)
		}
	}
}

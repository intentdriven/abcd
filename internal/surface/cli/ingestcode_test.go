package cli

import (
	"errors"
	"fmt"
	"testing"

	"github.com/intentdriven/abcd/internal/core/refusal"
)

// TestAnIngestRefusedOverAChangedDryRunIsNotBlamedOnTheVerdict: a ledger move
// whose dry run changed carries dry-run/required through the ingest's wrapping,
// and every other refusal stays the verdict's.
func TestAnIngestRefusedOverAChangedDryRunIsNotBlamedOnTheVerdict(t *testing.T) {
	changed := fmt.Errorf("intent: the ledger could not file it: %w",
		refusal.Wrap(refusal.DryRunRequired, errors.New("changed since it was drawn")))
	if got := ingestRefusalCode(changed); got != refusal.DryRunRequired {
		t.Errorf("a changed dry run: %q, want %q", got, refusal.DryRunRequired)
	}
	if got := ingestRefusalCode(errors.New("intent: verdict _type is wrong")); got != refusal.IntentInvalidVerdict {
		t.Errorf("a bad verdict: %q, want %q", got, refusal.IntentInvalidVerdict)
	}
}

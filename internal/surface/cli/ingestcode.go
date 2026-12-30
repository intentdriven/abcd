package cli

import "github.com/intentdriven/abcd/internal/core/refusal"

// ingestRefusal is a refused verdict ingest: the verdict's own code, except
// where a ledger move's dry run did not hold (iss-2611281623098395). That is no
// fault of the verdict, and the step that helps is the ingest again, which
// draws afresh, so it stands in place of the code's general next step.
func ingestRefusal(err error) *exitError {
	msg := "abcd intent audit ingest: " + err.Error()
	if refusal.CodeOf(err) != refusal.DryRunRequired {
		return refused(2, refusal.IntentInvalidVerdict, msg)
	}
	e := refused(2, refusal.DryRunRequired, msg)
	e.next = "abcd intent audit ingest <same-arguments>"
	return e
}

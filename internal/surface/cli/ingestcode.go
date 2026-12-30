package cli

import "github.com/intentdriven/abcd/internal/core/refusal"

// ingestRefusalCode is the code a refused verdict ingest carries: the
// verdict's own, except where a ledger move's dry run changed under the ingest
// (iss-2611281623098395), which is no fault of the verdict.
func ingestRefusalCode(err error) refusal.Code {
	if refusal.CodeOf(err) == refusal.DryRunRequired {
		return refusal.DryRunRequired
	}
	return refusal.IntentInvalidVerdict
}

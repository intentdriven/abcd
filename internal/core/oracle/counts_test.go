package oracle

import (
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// A call's record hands over the counts as they were read, the total among
// them, for the caller that prices the call (itd-2612241131523235).
func TestTheRecordHandsOverTheCountsAsRead(t *testing.T) {
	total := 15
	rec := callRecord(Provider{Name: "p"}, modelapi.Brief{}, nil, modelapi.Result{Usage: &modelapi.Usage{TotalTokens: &total}}, nil)
	if rec.Counts == nil || rec.Counts.TotalTokens == nil || *rec.Counts.TotalTokens != 15 || rec.Counts.PromptTokens != nil {
		t.Fatalf("counts = %+v", rec.Counts)
	}
}

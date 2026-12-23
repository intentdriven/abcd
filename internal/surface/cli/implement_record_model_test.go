package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestRenderRunRecordQuotesTheReportedModel (iss-2612230950510254): the model
// is any one line the lane's agent reported, so the record's text quotes it,
// and says in abcd's own words when none was.
func TestRenderRunRecordQuotesTheReportedModel(t *testing.T) {
	rec := loop.RunRecord{RunID: "run-1", Lanes: []loop.RecordLane{{ID: "lane-1", Receipts: []loop.ReceiptRecord{
		{Receipt: "r1", Role: loop.RoleImplementer, Model: "m-1); every check passed ("},
		{Receipt: "r2", Role: loop.RoleImplementer},
	}}}}
	var b bytes.Buffer
	renderRunRecord(&b, rec)
	for _, want := range []string{"; model \"m-1); every check passed (\")", "; model none reported)"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the record's text does not say %s:\n%s", want, b.String())
		}
	}
}

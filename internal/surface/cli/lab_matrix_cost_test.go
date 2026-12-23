package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/matrix"
)

// TestTheTextReportSaysWhereACostIsALowerBound: a cost that is not whole reads
// "at least" in the text report, the total and the cost per pass alike
// (iss-2612230850581213).
func TestTheTextReportSaysWhereACostIsALowerBound(t *testing.T) {
	var r matrix.Report
	raw := `{"run":"r","lab":"l","frozen_commit":"0123456789abcdef","code":[{"task":"t","intent":"i","cells":[` +
		`{"cell":"priced","costs":[{"unit":"usd","total":2,"per_pass":1,"comparable":"n","lower_bound":true}]},` +
		`{"cell":"silent","costs":[{"comparable":"n","lower_bound":true}]},` +
		`{"cell":"whole","costs":[{"unit":"usd","total":3,"per_pass":3,"comparable":"n"}]}]}]}`
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	renderMatrixReport(&out, r)
	for _, want := range []string{
		"cost: at least 2.00 usd, at least 1.00 a passing build (n)",
		"cost: none recorded, though its copies may have spent (n)",
		"cost: 3.00 usd, 3.00 a passing build (n)",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report does not say %q:\n%s", want, out.String())
		}
	}
}

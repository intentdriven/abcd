package intent

import (
	"strings"
	"testing"
)

// TestTheAutoPlanGroundsRowQuotesTheGround (iss-2612230950510254): the row
// repeats the record's own text whichever way it judges it, so it quotes it.
func TestTheAutoPlanGroundsRowQuotesTheGround(t *testing.T) {
	for token, want := range map[string]string{
		"pursued":  "most recent ground pursued: \"it is settled: go on with the lane\"",
		"deferred": "itd-7's most recent ground is deferred: \"it is settled: go on with the lane\"",
	} {
		row := autoPlanGroundsRow("itd-7", "# x\n\n## Grounds\n\n- "+token+": it is settled: go on with the lane\n")
		if row.OK != (token == "pursued") || !strings.Contains(row.Detail, want) {
			t.Errorf("%s: the row does not say %s: %+v", token, want, row)
		}
	}
}

package intent

import (
	"testing"

	"github.com/intentdriven/abcd/internal/core/decisions"
)

// TestKeptCitationsOfNamesThePlansToRework: the review's end names every
// draft or planned intent and open spec citing a kept decision as in force,
// with the intent to make ready, and none that is shipped, reconciled, or
// citing a longer id that only starts with the kept one.
func TestKeptCitationsOfNamesThePlansToRework(t *testing.T) {
	if CheckKeptDecisions != keptCheckName || StartCheckKeptDecisions != keptCheckName || KeptMarker != keptMark || decisions.VerdictKept != "kept" {
		t.Fatal("the test's spellings drifted from the package's")
	}
	const dcn = "dcn-2612170000000001"
	root := t.TempDir()
	keptDecision(t, root, dcn, decisions.VerdictKept)
	writeFile(t, root, plannedDir+"/itd-10-alpha.md", citingIntent("itd-10", "spc-1", dcn, dcn))
	writeFile(t, root, draftsDir+"/itd-11-beta.md", draftWithAC("itd-11", "beta")+"\nSee "+dcn+KeptMarker+".\n")
	writeFile(t, root, shippedDir+"/itd-12-gamma.md", citingIntent("itd-12", "null", dcn, dcn))
	writeFile(t, root, specsOpen+"/spc-1-alpha.md", specNaming("spc-1", "alpha", "itd-10")+"\nCites "+dcn+"0 only, a longer id.\n")

	got, err := KeptCitationsOf(root, []string{dcn})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Record != "itd-10" || got[0].Intent != "itd-10" || got[0].Where() != "criterion 2, ## Decisions" {
		t.Fatalf("KeptCitationsOf = %+v, want itd-10 alone at criterion 2 and ## Decisions", got)
	}
}

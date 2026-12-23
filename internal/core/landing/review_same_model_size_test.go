package landing

import "testing"

// A size-less local model id is the same reviewer as any sized id of its
// family; two sizes stay two.
func TestSizeLessIDMatchesAnySizeOfItsFamily(t *testing.T) {
	retHead := func(m string) ReviewReturn {
		return ReviewReturn{Name: m, Text: "Reviewed head: abc\n\n" + ReviewerLabel + "x\n" + ModelAskedLabel + m + "\n\nbody\n"}
	}
	for _, row := range [][2]string{
		{"llama3.1", "llama3.1:8b"}, {"llama3.1:latest", "llama3.1:8b"}, {"llama3.1:70b", "llama3.1"},
	} {
		if err := refuseOneReviewer([]ReviewReturn{retHead(row[0]), retHead(row[1])}); err == nil {
			t.Errorf("%q and %q count as two reviewers", row[0], row[1])
		}
	}
	if err := refuseOneReviewer([]ReviewReturn{retHead("llama3.1:8b"), retHead("llama3.1:70b")}); err != nil {
		t.Errorf("two sizes refused: %v", err)
	}
}

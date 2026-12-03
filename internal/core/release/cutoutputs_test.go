package release

import (
	"slices"
	"testing"
)

// The receipt carry compares two commits, so the cut's outputs it holds the
// cross-check to are the ones the commit judged declares: an uncommitted
// edit to .abcd/config.json moves nothing.
func TestCutOutputsAtReadsTheDigestTheCommitDeclares(t *testing.T) {
	r := digestRepo(t, existingDigest)
	head := r.Git("rev-parse", "HEAD")
	const other = "internal/other/digest.json"
	r.Write(".abcd/config.json", `{"release":{"digest":"`+other+`"}}`+"\n")

	got, err := CutOutputsAt(r.Root(), head)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got, digestRel) || slices.Contains(got, other) {
		t.Errorf("the cut's outputs at %s name the digest that commit declares (%s), never the working tree's (%s); got %v",
			head, digestRel, other, got)
	}
}

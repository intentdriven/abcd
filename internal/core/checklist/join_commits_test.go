package checklist_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// join_commits_test.go — two files' commits for one branch
// (iss-2612241040232726, iss-2612241552008275).

// TestTwoCommitsForOneBranchNameTheFileNotTaken: both lists drop one piece of
// work, each at its own commit, and only one commit can stand.
func TestTwoCommitsForOneBranchNameTheFileNotTaken(t *testing.T) {
	theirs := listAt("10", named("x", "Ours", checklist.Dropped, tipB))
	root := unmoved(t, theirs)
	plant(t, abs(root, liveRel), marshal(t, listAt("20", named("x", "Ours", checklist.Dropped, tipA))))
	var beside checklist.Beside
	if _, err := checklist.UpdateKept(root, keepAsItIs, &beside); err != nil {
		t.Fatal(err)
	}
	held := false
	for _, f := range beside.Files {
		held = held || strings.Contains(string(readFile(t, abs(root, f))), tipB)
	}
	if !slices.Contains(beside.IDs, "x") || !held {
		t.Errorf("the other commit left the files unsaid: %+v", beside)
	}
}

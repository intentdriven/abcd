package checklist_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// differed_count_test.go — two files that lose on the same entries are counted
// once, past the record's bound of ids (iss-2612241040232726).

func TestEntriesTwoFilesLostAreCountedOnce(t *testing.T) {
	list := func(minute, title string, state checklist.State) checklist.Checklist {
		var items []checklist.Item
		for i := range 300 {
			items = append(items, entry(fmt.Sprintf("s-%03d", i), fmt.Sprintf("%s %d", title, i), state))
		}
		return listAt(minute, items...)
	}
	root := removedBlock(t, list("30", "Entry", checklist.Working), list("10", "Entry", checklist.Done))
	plant(t, abs(root, mirrorRel), marshal(t, list("05", "Another", checklist.Working)))
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	res := checklist.Read(root)
	if len(res.Untold.Files) != 2 {
		t.Fatalf("kept %v, want two files", res.Untold.Files)
	}
	if !strings.Contains(res.Reason, "and 295 more") {
		t.Errorf("the read counts otherwise: %s", res.Reason)
	}
}

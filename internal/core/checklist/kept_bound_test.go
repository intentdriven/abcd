package checklist_test

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_bound_test.go — reading and clearing the record costs no more than a
// fixed bound (iss-2612241040232726).

func TestARecordPastItsBoundIsNotTaken(t *testing.T) {
	const file = checklist.TierRelPath + "/checklist.taken-20261226T000000Z.json"
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, file), marshal(t, sample()))
	entries := make([]keptEntry, 8000)
	for i := range entries {
		entries[i] = keptEntry{kind: "saved", file: file}
	}
	record := recordOf(t, entries...)
	plant(t, abs(root, checklist.UntoldRelPath), record)
	if res := checklist.Read(root); strings.Contains(res.Reason, "20261226T000000Z") || len(res.Reason) > 1000 {
		t.Errorf("a record of %d bytes was taken: %.200q", len(record), res.Reason)
	}
	checklist.Told(root, checklist.Beside{Held: []string{file}})
	if got := readFile(t, abs(root, checklist.UntoldRelPath)); len(got) != len(record) {
		t.Error("the record was changed or removed by telling")
	}
}

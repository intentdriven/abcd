package checklist_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_checkout_test.go — a file git tracks in the tier came with the checkout,
// so it is left where it is and is not said (iss-2612241040232726).

func TestAFileThatCameWithTheCheckoutIsLeftAloneAndUnsaid(t *testing.T) {
	theirs := marshal(t, listAt("00", entry("from-the-clone", "From the clone", checklist.Working)))
	for name, tc := range map[string]struct {
		rel    string
		record bool
	}{
		"at the name a move once held a file under": {checklist.TierRelPath + "/.abcd-tmp-held-checklist", false},
		"at a kept name the record gives":           {checklist.TierRelPath + "/checklist.taken-20261226T000000Z.json", true},
	} {
		t.Run(name, func(t *testing.T) {
			repo, root := gitCheckout(t, "")
			if err := checklist.WriteForTest(root, sample()); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, tc.rel), theirs)
			long := time.Now().Add(-time.Hour)
			if err := os.Chtimes(abs(root, tc.rel), long, long); err != nil {
				t.Fatal(err)
			}
			indexOnly(t, repo, tc.rel)
			if tc.record {
				plant(t, abs(root, checklist.UntoldRelPath), recordOf(t, keptEntry{kind: "saved", file: tc.rel}))
			}
			if res := checklist.Read(root); strings.Contains(res.Reason, "kept") {
				t.Errorf("a read says it: %q", res.Reason)
			}
			var beside checklist.Beside
			if err := addEntry(root, "next", &beside); err != nil {
				t.Fatal(err)
			}
			if said := beside.Differed(); said != "" {
				t.Errorf("a write says %q", said)
			}
			if data, err := os.ReadFile(abs(root, tc.rel)); err != nil || string(data) != string(theirs) {
				t.Errorf("the file was moved or changed: %v", err)
			}
		})
	}
}

// TestAWriteThatCannotAskGitKeepsTheRecord: git answers about the list's own
// files and then fails over the files the record names.
func TestAWriteThatCannotAskGitKeepsTheRecord(t *testing.T) {
	const rel = checklist.TierRelPath + "/checklist.taken-20261226T000000Z.json"
	_, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, rel), marshal(t, sample()))
	record := recordOf(t, keptEntry{kind: "saved", file: rel})
	plant(t, abs(root, checklist.UntoldRelPath), record)
	calls := 0
	restore := checklist.SwapGitForTest(func(string, ...string) (string, error) {
		if calls++; calls > 1 {
			return "", errors.New("git could not say")
		}
		return "", nil
	})
	defer restore()
	if err := checklist.WriteForTest(root, sample()); err == nil {
		t.Error("the write went through")
	}
	if data, err := os.ReadFile(abs(root, checklist.UntoldRelPath)); err != nil || string(data) != string(record) {
		t.Errorf("the record was changed or removed: %v", err)
	}
}

package checklist_test

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_names_test.go — from the record, only a whole name abcd gives a file
// that is there is said (iss-2612241040232726).

func TestOnlyAWholeNameOfAFileThatIsThereIsSaid(t *testing.T) {
	const file = "checklist.taken-20261226T000000Z.json"
	for name, crafted := range map[string]string{
		"a path through a file and back":    checklist.LiveRelPathForTest + "/INJECTED\ntext/../../" + file,
		"a path through a folder and back":  checklist.TierRelPath + "/INJECTED\ntext/../" + file,
		"the name by another path":          "./" + checklist.TierRelPath + "/INJECTED/../" + file,
		"a name under no file":              checklist.TierRelPath + "/checklist.taken-20261226T000009Z.json",
		"a name with a line break after it": checklist.TierRelPath + "/" + file + "\nINJECTED",
	} {
		for _, kind := range []string{"saved", "aside"} {
			t.Run(name+"/"+kind, func(t *testing.T) {
				root := newRepo(t)
				if err := checklist.WriteForTest(root, sample()); err != nil {
					t.Fatal(err)
				}
				spoken := crafted
				if kind == "aside" {
					spoken = strings.ReplaceAll(crafted, "checklist.taken-", "checklist.unreadable-")
				}
				plant(t, abs(root, checklist.TierRelPath+"/"+file), marshal(t, sample()))
				plant(t, abs(root, checklist.TierRelPath+"/"+strings.Replace(file, "taken", "unreadable", 1)), marshal(t, sample()))
				plant(t, abs(root, checklist.UntoldRelPath), recordOf(t, keptEntry{kind: kind, file: spoken}))
				res := checklist.Read(root)
				for _, never := range []string{"INJECTED", "000009Z"} {
					if strings.Contains(res.Reason, never) {
						t.Errorf("the reason says what the record supplied: %q", res.Reason)
					}
				}
			})
		}
	}
}

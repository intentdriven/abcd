package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// checklist_unreadable_test.go — a write never replaces a checklist it cannot
// read (iss-2612210147010741): when the checklist files exist and neither
// decodes, as when an older abcd meets a key a newer one wrote, add and set
// refuse and change nothing.

func checklistPath(root, rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }

// unreadableChecklist writes two items, then adds a key this build does not
// know to checklist.json (and to last-good when both is true), and returns
// the bytes of each file.
func unreadableChecklist(t *testing.T, root string, both bool) (file, lastGood []byte) {
	t.Helper()
	mustChecklist(t, "add", "Build the verbs")
	mustChecklist(t, "add", "Regenerate the reference")
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		if rel == checklist.LastGoodRelPath && !both {
			continue
		}
		p := checklistPath(root, rel)
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		bad := strings.Replace(string(raw), "{", `{"from_a_newer_abcd": true,`, 1)
		if err := os.WriteFile(p, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	file, _ = os.ReadFile(checklistPath(root, checklist.FileRelPath))
	lastGood, _ = os.ReadFile(checklistPath(root, checklist.LastGoodRelPath))
	return file, lastGood
}

func TestChecklistWriteRefusesWhenBothFilesExistAndNeitherReads(t *testing.T) {
	for _, args := range [][]string{
		{"add", "A third item"},
		{"set", "build-the-verbs", "--state", "done"},
	} {
		t.Run(args[0], func(t *testing.T) {
			root := checklistCheckout(t)
			file, lastGood := unreadableChecklist(t, root, true)
			out, errOut, code := runChecklist(t, args...)
			if code != 2 {
				t.Fatalf("%v: exit %d, want 2\n%s%s", args, code, out, errOut)
			}
			text := out + errOut
			for _, want := range []string{"checklist.json", "checklist.last-good.json", "newer abcd", "nothing was changed", "update abcd"} {
				if !strings.Contains(text, want) {
					t.Errorf("the refusal does not say %q:\n%s", want, text)
				}
			}
			if after, _ := os.ReadFile(checklistPath(root, checklist.FileRelPath)); string(after) != string(file) {
				t.Errorf("checklist.json changed:\n%s", after)
			}
			if after, _ := os.ReadFile(checklistPath(root, checklist.LastGoodRelPath)); string(after) != string(lastGood) {
				t.Errorf("checklist.last-good.json changed:\n%s", after)
			}
		})
	}
}

func TestChecklistWriteRefusesWhenOnlyOneFileExistsAndItDoesNotRead(t *testing.T) {
	root := checklistCheckout(t)
	unreadableChecklist(t, root, true)
	if err := os.Remove(checklistPath(root, checklist.LastGoodRelPath)); err != nil {
		t.Fatal(err)
	}
	file, _ := os.ReadFile(checklistPath(root, checklist.FileRelPath))
	if out, errOut, code := runChecklist(t, "add", "Another"); code != 2 {
		t.Fatalf("add: exit %d, want 2\n%s%s", code, out, errOut)
	}
	if after, _ := os.ReadFile(checklistPath(root, checklist.FileRelPath)); string(after) != string(file) {
		t.Errorf("checklist.json changed:\n%s", after)
	}
	if _, err := os.Stat(checklistPath(root, checklist.LastGoodRelPath)); !os.IsNotExist(err) {
		t.Errorf("the refused add wrote last-good: %v", err)
	}
}

func TestChecklistWriteStartsANewListWhereNoFileExists(t *testing.T) {
	root := checklistCheckout(t)
	mustChecklist(t, "add", "First of a new list")
	if c := onDisk(t, root); len(c.Items) != 1 {
		t.Errorf("items = %+v, want one", c.Items)
	}
}

func TestChecklistWriteBuildsOnLastGoodWhenOnlyTheFileIsBad(t *testing.T) {
	root := checklistCheckout(t)
	unreadableChecklist(t, root, false)
	mustChecklist(t, "add", "A third item")
	c := onDisk(t, root)
	if len(c.Items) != 3 {
		t.Errorf("items = %+v, want the two kept and the new one", c.Items)
	}
}
